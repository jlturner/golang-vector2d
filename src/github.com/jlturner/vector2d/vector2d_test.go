package vector2d

import (
	"math"
	"testing"
)

func TestDistance(t *testing.T) {
	for _, tc := range []struct {
		a, b Vector2D
		want float64
	}{
		{New(1, 2), New(4, 6), 5},
		{New(1, 0), New(0, 1), math.Sqrt2},
		{New(-3, 2), New(-3, 2), 0},
	} {
		if got := tc.a.Distance(tc.b); got != tc.want {
			t.Errorf("Distance(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestNormalize(t *testing.T) {
	if got := New(3, 4).Normalize(); got != New(0.6, 0.8) {
		t.Errorf("Normalize(3, 4) = %v, want (0.6, 0.8)", got)
	}
}
