// Package storage stores uploaded images (ST10).
//
//	type Store interface { Save(ctx, name string, r io.Reader) (url string, err error) }
//
// The initial implementation writes under UPLOAD_DIR and serves files from
// /uploads/. An S3/MinIO implementation can replace it without touching chat.
package storage
