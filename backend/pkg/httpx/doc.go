// Package httpx holds shared HTTP response and binding helpers.
//
// Envelope: {"data": ..., "error": {"code", "message", "fields"?}, "meta": {"page", "per_page", "total"}?}.
// Provides OK/Created/Error writers, pagination query parsing, and a Bind
// helper that maps validation failures to apperr.Validation. Imports nothing
// from internal/.
package httpx
