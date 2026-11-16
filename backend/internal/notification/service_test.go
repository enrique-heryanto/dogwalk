package notification

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/hibiken/asynq"
)

func TestIsPushServiceEndpoint(t *testing.T) {
	tests := []struct {
		endpoint string
		want     bool
	}{
		{"https://fcm.googleapis.com/fcm/send/abc", true},
		{"https://updates.push.services.mozilla.com/wpush/v2/abc", true},
		{"https://web.push.apple.com/abc", true},
		{"https://wns2-par02p.notify.windows.com/w/?token=abc", true},
		{"http://fcm.googleapis.com/fcm/send/abc", false},
		{"https://fcm.googleapis.com:8443/fcm/send/abc", false},
		{"https://fcm.googleapis.com.evil.com/abc", false},
		{"https://evilnotify.windows.com/abc", false},
		{"https://169.254.169.254/latest/meta-data", false},
		{"https://localhost/abc", false},
		{"not a url", false},
	}
	for _, tt := range tests {
		if got := isPushServiceEndpoint(tt.endpoint); got != tt.want {
			t.Errorf("isPushServiceEndpoint(%q) = %v, want %v", tt.endpoint, got, tt.want)
		}
	}
}

type fakeRepo struct {
	Repository
	subs    map[int64]Subscription
	ids     []int64
	deleted []int64
}

func (f *fakeRepo) ListIDsByUser(context.Context, int64) ([]int64, error) { return f.ids, nil }

func (f *fakeRepo) GetByID(_ context.Context, id int64) (Subscription, bool, error) {
	sub, ok := f.subs[id]
	return sub, ok, nil
}

func (f *fakeRepo) DeleteByID(_ context.Context, id int64) error {
	f.deleted = append(f.deleted, id)
	return nil
}

type fakeSender struct {
	status int
	err    error
	sent   int
}

func (f *fakeSender) Send(context.Context, Subscription, Message) (int, error) {
	f.sent++
	return f.status, f.err
}

type fakeQueue struct{ tasks []*asynq.Task }

func (f *fakeQueue) EnqueueContext(_ context.Context, t *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo, error) {
	f.tasks = append(f.tasks, t)
	return &asynq.TaskInfo{}, nil
}

func TestProcessPush(t *testing.T) {
	const subID, userID = 7, 42
	tests := []struct {
		name      string
		owner     int64 // 0: subscription gone
		status    int
		sendErr   error
		wantSent  bool
		wantErr   bool
		wantRetry bool
		wantDel   bool
	}{
		{name: "gone", owner: 0},
		{name: "re-registered by another user", owner: 99},
		{name: "delivered", owner: userID, status: 201, wantSent: true},
		{name: "expired 410", owner: userID, status: 410, wantSent: true, wantDel: true},
		{name: "expired 404", owner: userID, status: 404, wantSent: true, wantDel: true},
		{name: "rate limited", owner: userID, status: 429, wantSent: true, wantErr: true, wantRetry: true},
		{name: "push service down", owner: userID, status: 503, wantSent: true, wantErr: true, wantRetry: true},
		{name: "network error", owner: userID, sendErr: errors.New("timeout"), wantSent: true, wantErr: true, wantRetry: true},
		{name: "bad request", owner: userID, status: 400, wantSent: true, wantErr: true},
		{name: "vapid mismatch", owner: userID, status: 403, wantSent: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{subs: map[int64]Subscription{}}
			if tt.owner != 0 {
				repo.subs[subID] = Subscription{ID: subID, UserID: tt.owner}
			}
			sender := &fakeSender{status: tt.status, err: tt.sendErr}
			s := NewService(repo, nil, sender)

			payload, _ := json.Marshal(pushTask{SubscriptionID: subID, UserID: userID})
			err := s.ProcessPush(context.Background(), asynq.NewTask(TaskPushSend, payload))

			if (sender.sent > 0) != tt.wantSent {
				t.Errorf("sent = %d, want sent %v", sender.sent, tt.wantSent)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && errors.Is(err, asynq.SkipRetry) == tt.wantRetry {
				t.Errorf("err = %v, want retry %v", err, tt.wantRetry)
			}
			if (len(repo.deleted) > 0) != tt.wantDel {
				t.Errorf("deleted = %v, want delete %v", repo.deleted, tt.wantDel)
			}
		})
	}
}

func TestNotifyEnqueuesOneTaskPerSubscription(t *testing.T) {
	queue := &fakeQueue{}
	s := NewService(&fakeRepo{ids: []int64{1, 2}}, queue, nil)

	s.Notify(context.Background(), 42, "chat_message", "hi", 12)

	if len(queue.tasks) != 2 {
		t.Fatalf("enqueued %d tasks, want 2", len(queue.tasks))
	}
	var got pushTask
	if err := json.Unmarshal(queue.tasks[1].Payload(), &got); err != nil {
		t.Fatal(err)
	}
	want := pushTask{SubscriptionID: 2, UserID: 42, Message: Message{Title: "New message", Body: "hi", URL: "/chat/12", Tag: "chat-12"}}
	if got != want {
		t.Errorf("task = %+v, want %+v", got, want)
	}
}

func TestNewMessageBookingLinksToBooking(t *testing.T) {
	got := newMessage("walk_late", "late", 5)
	want := Message{Title: "Walk running late", Body: "late", URL: "/bookings/5", Tag: "booking-5"}
	if got != want {
		t.Errorf("newMessage = %+v, want %+v", got, want)
	}
}
