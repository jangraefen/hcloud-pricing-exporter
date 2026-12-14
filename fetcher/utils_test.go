package fetcher

import "testing"

func TestTrafficPrice(t *testing.T) {
	const pricePerTB = 1.0
	tests := []struct {
		name               string
		outgoing, included uint64
		want               float64
	}{
		{"under included", 5, 10, 0},
		{"exactly included", 10, 10, 0},
		{"one byte over is one block", sizeTB + 1, sizeTB, 0.0001},
		{"just under one block", sizeTB / 10000, 0, 0.0001},
		{"just over one block", sizeTB/10000 + 1, 0, 0.0002},
		{"one TB over", 21 * sizeTB, 20 * sizeTB, 1},
	}
	for _, tt := range tests {
		if got := trafficPrice(tt.outgoing, tt.included, pricePerTB); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
