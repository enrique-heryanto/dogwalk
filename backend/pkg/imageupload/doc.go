// Package imageupload validates an uploaded image by sniffing its bytes and
// picks a random, server-controlled storage path for it.
//
// Allowed types: JPEG, PNG, WebP. The client's Content-Type and filename are
// never trusted. It knows nothing about storage — callers hand the returned
// reader to whatever store they use.
//
// ResolveFormFileError and ResolveError turn upload failures into
// *apperr.Error with codes prefixed by the form field name ("avatar" ->
// avatar_required, avatar_too_large, avatar_empty, avatar_unsupported_type,
// ...), so every image endpoint reports failures identically without each
// domain re-declaring the mapping. Imports nothing from internal/.
package imageupload
