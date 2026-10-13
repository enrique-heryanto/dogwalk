package clock

import "time"

type Clock interface {
	Now() time.Time
}

// Real is the wall clock. Tests substitute a fixed Clock instead.
type Real struct{}

func (Real) Now() time.Time {
	return time.Now()
}
