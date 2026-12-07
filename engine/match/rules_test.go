package match

import "testing"

// The clinch rule under MR15 (CS:GO: 16 to win, 6-round overtime blocks); MR12 is covered by the lifecycle tests.
func TestMatchIsDecidedMR15(t *testing.T) {
	for _, tt := range []struct {
		w, l int
		want bool
	}{
		{16, 14, true}, {16, 0, true}, {15, 15, false}, {16, 15, false}, {17, 15, false}, {18, 16, false},
		{19, 15, true}, {19, 16, true}, {18, 17, false}, {22, 18, true}, {28, 25, true},
	} {
		if got := matchIsDecided(15, tt.w, tt.l); got != tt.want {
			t.Errorf("matchIsDecided(15, %d, %d) = %v, want %v", tt.w, tt.l, got, tt.want)
		}
	}
}
