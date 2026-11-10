package rupiah

import "testing"

func TestFormat(t *testing.T) {
	for amount, want := range map[int64]string{
		0:         "Rp 0",
		900:       "Rp 900",
		9_000:     "Rp 9.000",
		1_250_000: "Rp 1.250.000",
		-9_000:    "-Rp 9.000",
	} {
		if got := Format(amount); got != want {
			t.Errorf("Format(%d) = %q, want %q", amount, got, want)
		}
	}
}
