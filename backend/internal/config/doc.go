// Package config loads environment variables into a typed Config.
//
// Keys (see .env.example): PORT, DATABASE_URL, REDIS_URL, JWT_SECRET, JWT_TTL,
// CORS_ORIGINS, UPLOAD_DIR, FRONTEND_URL, and the STRIPE_* payment settings
// (SECRET_KEY, WEBHOOK_SECRET, API_BASE, PRODUCT_ID, CURRENCY,
// SIMULATE_REFUNDS), and the VAPID_* Web Push keys (PUBLIC_KEY, PRIVATE_KEY,
// SUBJECT). Load fails fast on missing required values.
// Nothing outside cmd/ and internal/app should read os.Getenv directly.
package config
