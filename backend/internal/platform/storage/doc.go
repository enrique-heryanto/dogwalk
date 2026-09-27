// Package storage stores uploaded files on disk (avatars today, ST10 walk
// photos later).
//
// LocalStore deals purely in paths relative to UPLOAD_DIR
// ("avatars/9f3c.jpg"); it knows nothing about URLs. Turning a stored path
// into something a client can fetch is the job of whichever domain owns the
// column, so the same file can be served from /uploads/ today and a CDN later
// without touching this package.
//
// The interface is declared by the consumer (e.g. user.AvatarStore), not here
// — an S3/MinIO store is simply a second type that satisfies it structurally.
package storage
