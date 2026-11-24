package retry

import (
	"testing"
	"time"
)

const (
	testBase = 5 * time.Second
	testMax  = time.Minute
	samples  = 1000
)

func TestCalculateBackoff_Attempt1(t *testing.T) {
	for i := 0; i < samples; i++ {
		d := CalculateBackoff(1, testBase, testMax)
		if d < 0 || d > 5*time.Second {
			t.Fatalf("attempt 1: delay %v outside [0, 5s]", d)
		}
	}
}

func TestCalculateBackoff_Attempt2(t *testing.T) {
	for i := 0; i < samples; i++ {
		d := CalculateBackoff(2, testBase, testMax)
		if d < 0 || d > 10*time.Second {
			t.Fatalf("attempt 2: delay %v outside [0, 10s]", d)
		}
	}
}

func TestCalculateBackoff_Attempt10CappedAtMax(t *testing.T) {
	for i := 0; i < samples; i++ {
		d := CalculateBackoff(10, testBase, testMax)
		if d < 0 || d > testMax {
			t.Fatalf("attempt 10: delay %v outside [0, %v]", d, testMax)
		}
	}
}

func TestCalculateBackoff_HugeAttemptDoesNotExceedMax(t *testing.T) {
	for i := 0; i < samples; i++ {
		d := CalculateBackoff(10000, testBase, testMax)
		if d < 0 || d > testMax {
			t.Fatalf("huge attempt: delay %v outside [0, %v]", d, testMax)
		}
	}
}

func TestCalculateBackoff_InvalidInputsReturnZero(t *testing.T) {
	tests := []struct {
		name    string
		attempt int
		base    time.Duration
		max     time.Duration
	}{
		{"zero attempt", 0, testBase, testMax},
		{"negative attempt", -1, testBase, testMax},
		{"zero base delay", 1, 0, testMax},
		{"negative base delay", 1, -time.Second, testMax},
		{"zero max delay", 1, testBase, 0},
		{"negative max delay", 1, testBase, -time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if d := CalculateBackoff(tt.attempt, tt.base, tt.max); d != 0 {
				t.Fatalf("expected 0, got %v", d)
			}
		})
	}
}

// Jitter is random, so identical values are possible; we only require that
// repeated calls are not all the same.
func TestCalculateBackoff_ProducesVariedDelays(t *testing.T) {
	seen := make(map[time.Duration]struct{})
	for i := 0; i < samples; i++ {
		seen[CalculateBackoff(3, testBase, testMax)] = struct{}{}
	}
	if len(seen) < 2 {
		t.Fatalf("expected varied delays across %d calls, got %d distinct value(s)", samples, len(seen))
	}
}
