// Package config loads environment variables into a typed Config.
//
// Keys (see .env.example): PORT, DATABASE_URL, JWT_SECRET, JWT_TTL,
// CORS_ORIGINS, UPLOAD_DIR. Load fails fast on missing required values.
// Nothing outside cmd/ and internal/app should read os.Getenv directly.
package config
