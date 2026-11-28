package game

import "testing"

func TestStrideFrame(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		stride float64
		want   int
	}{
		{name: "standing", stride: 0, want: 0},
		{name: "first step", stride: pedStepLength, want: 1},
		{name: "second step", stride: 2 * pedStepLength, want: 0},
		{name: "mid step", stride: 1.5 * pedStepLength, want: 1},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := strideFrame(tt.stride); got != tt.want {
				t.Fatalf("strideFrame(%.1f) = %d, want %d", tt.stride, got, tt.want)
			}
		})
	}
}
