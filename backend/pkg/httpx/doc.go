// Package httpx holds shared HTTP response and binding helpers.
//
// Envelope: success {"data": ...}, error {"error": {"code", "message", "details"?}}.
// Provides OK/Created/Error writers. Imports nothing from internal/.
package httpx
