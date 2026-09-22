// Package apperr defines typed application errors and their HTTP mapping.
//
// Kinds: Malformed (400), NotFound (404), Conflict (409), Forbidden (403),
// Unauthorized (401), Validation (422), Internal (500). Domains wrap
// sentinel errors with these kinds; pkg/httpx turns them into the JSON
// error envelope. Imports nothing from internal/.
package apperr
