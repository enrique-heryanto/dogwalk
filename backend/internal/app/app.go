package app

import (
	"context"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jmoiron/sqlx"
	goredis "github.com/redis/go-redis/v9"

	"dogwalk/internal/auth"
	"dogwalk/internal/booking"
	"dogwalk/internal/chat"
	"dogwalk/internal/config"
	"dogwalk/internal/dog"
	"dogwalk/internal/earning"
	"dogwalk/internal/matchmaking"
	"dogwalk/internal/middleware"
	"dogwalk/internal/notification"
	"dogwalk/internal/payment"
	"dogwalk/internal/platform/postgres"
	"dogwalk/internal/platform/storage"
	"dogwalk/internal/realtime"
	"dogwalk/internal/review"
	"dogwalk/internal/server"
	"dogwalk/internal/user"
	"dogwalk/internal/worker"
	"dogwalk/pkg/clock"
)

// Services are the domain services, built once and shared by the API
// (Wire) and the worker process (Jobs).
type Services struct {
	Auth         *auth.Service
	User         *user.Service
	Dog          *dog.Service
	Payment      *payment.Service
	Booking      *booking.Service
	Earning      *earning.Service
	Review       *review.Service
	Matchmaking  *matchmaking.Service
	Notification *notification.Service
	// Realtime publishes from any process; only Wire (the API) starts it to
	// deliver to open streams.
	Realtime *realtime.RedisBroker
}

// WireServices builds every domain service and satisfies the interfaces they
// declare on each other. It registers nothing, so cmd/worker can use it
// without an HTTP server. rdb carries the push notification queue (asynq
// shares its pool and never closes it).
func WireServices(cfg config.Config, db *sqlx.DB, rdb *goredis.Client) Services {
	fileStore := storage.NewLocalStore(cfg.UploadDir)

	authService := auth.NewService(auth.NewRepository(db), cfg.JWTSecret, cfg.JWTTTL)
	userService := user.NewService(user.NewRepository(db), fileStore)
	dogService := dog.NewService(dog.NewRepository(db), fileStore, clock.Real{})

	stripeProvider := payment.NewStripeProvider(payment.StripeOptions{
		SecretKey:       cfg.Stripe.SecretKey,
		WebhookSecret:   cfg.Stripe.WebhookSecret,
		APIBase:         cfg.Stripe.APIBase,
		ProductID:       cfg.Stripe.ProductID,
		Currency:        cfg.Stripe.Currency,
		SimulateRefunds: cfg.Stripe.SimulateRefunds,
	})
	paymentService := payment.NewService(payment.NewRepository(db), cfg.FrontendURL, stripeProvider)
	reviewService := review.NewService(review.NewRepository(db), postgres.NewTxManager(db))
	earningService := earning.NewService(earning.NewRepository(db))
	notificationService := notification.NewService(
		notification.NewRepository(db),
		asynq.NewClientFromRedisClient(rdb),
		notification.NewWebPushSender(notification.VAPIDKeys{
			PublicKey:  cfg.VAPID.PublicKey,
			PrivateKey: cfg.VAPID.PrivateKey,
			Subject:    cfg.VAPID.Subject,
		}),
	)

	broker := realtime.NewRedisBroker(rdb)

	bookingService := booking.NewService(booking.Deps{
		Repo:      booking.NewRepository(db),
		Tx:        postgres.NewTxManager(db),
		Payments:  paymentService,
		Reviews:   reviewService,
		Notifier:  notificationService,
		Publisher: broker,
		Photos:    fileStore,
		Earnings:  earningService,
		Clock:     clock.Real{},
	})

	matchmakingService := matchmaking.NewService(matchmaking.NewRepository(db), bookingService, clock.Real{})

	return Services{
		Auth:         authService,
		User:         userService,
		Dog:          dogService,
		Payment:      paymentService,
		Booking:      bookingService,
		Earning:      earningService,
		Review:       reviewService,
		Matchmaking:  matchmakingService,
		Notification: notificationService,
		Realtime:     broker,
	}
}

// Wire builds the services, starts the realtime broker (until ctx ends) and
// registers every HTTP route on srv.
func Wire(ctx context.Context, cfg config.Config, db *sqlx.DB, rdb *goredis.Client, srv *server.Server) error {
	s := WireServices(cfg, db, rdb)

	broker := s.Realtime
	if err := broker.Start(ctx); err != nil {
		return err
	}

	// Uploaded files are served straight off disk for now; swapping in a CDN
	// later only changes the URL prefix the owning domain builds.
	srv.Engine.Static("/uploads", cfg.UploadDir)

	auth.NewHandler(s.Auth, cfg.JWTTTL, cfg.CookieSecure).RegisterRoutes(srv.V1)
	// Provider webhooks authenticate by signature, not by user session.
	payment.NewHandler(s.Payment, s.Booking).RegisterRoutes(srv.V1)

	authed := srv.V1.Group("", middleware.Auth(cfg.JWTSecret))
	user.NewHandler(s.User).RegisterRoutes(authed)
	dog.NewHandler(s.Dog).RegisterRoutes(authed)
	booking.NewHandler(s.Booking).RegisterRoutes(authed)
	earning.NewHandler(s.Earning).RegisterRoutes(authed)
	review.NewHandler(s.Review).RegisterRoutes(authed)
	matchmaking.NewHandler(s.Matchmaking).RegisterRoutes(authed)
	notification.NewHandler(s.Notification, cfg.VAPID.PublicKey).RegisterRoutes(authed)
	realtime.NewHandler(broker).RegisterRoutes(authed)
	// Chat is API-only: nothing in the worker sends messages.
	chatService := chat.NewService(chat.NewRepository(db), storage.NewLocalStore(cfg.UploadDir), broker, s.Notification, clock.Real{})
	chat.NewHandler(chatService).RegisterRoutes(authed)
	return nil
}

// Jobs are the scheduled jobs cmd/worker runs.
func Jobs(s Services) []worker.Job {
	return []worker.Job{
		{Name: "expire_unpaid_bookings", Every: time.Minute, Timeout: 50 * time.Second, Run: s.Booking.ExpireUnpaid},
		{Name: "expire_pending_bookings", Every: time.Minute, Timeout: 50 * time.Second, Run: s.Booking.ExpirePending},
		{Name: "detect_late_walks", Every: time.Minute, Timeout: 50 * time.Second, Run: s.Booking.MarkLate},
		{Name: "cancel_no_show_walks", Every: time.Minute, Timeout: 50 * time.Second, Run: s.Booking.CancelNoShows},
		{Name: "remind_unended_walks", Every: time.Minute, Timeout: 50 * time.Second, Run: s.Booking.RemindUnended},
		{Name: "auto_end_walks", Every: time.Minute, Timeout: 50 * time.Second, Run: s.Booking.AutoEnd},
		// Refunds and checkout closings the jobs and requests above queued.
		{Name: "send_payment_tasks", Every: 5 * time.Second, Timeout: 50 * time.Second, Run: s.Payment.RunTasks},
	}
}

// TaskHandlers are the asynq task handlers cmd/worker runs.
func TaskHandlers(s Services) *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.HandleFunc(notification.TaskPushSend, s.Notification.ProcessPush)
	return mux
}
