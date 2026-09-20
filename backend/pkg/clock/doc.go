// Package clock is an injectable time source.
//
//	type Clock interface { Now() time.Time }
//
// Services take a Clock so deadline logic (payment window, 20-minute
// acceptance window, late detection) is testable with a fixed time.
package clock
