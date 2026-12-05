package probability

import (
	"math"
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
)

// Bucketing matches probt-tools/wpgrade.py at every boundary. Clocks are whole ticks (1/64 s), so
// 115 - TimeRemaining is exact.
func TestSituationBuckets(t *testing.T) {
	for _, tc := range []struct {
		name string
		s    RoundState
		want Situation
	}{
		{"open", RoundState{TAlive: 5, CTAlive: 5, TimeRemaining: 115}, Situation{5, 5, false, 0, 0, 0}},
		{"T low/mid at 2420 per player", RoundState{TAlive: 2, CTAlive: 1, TimeRemaining: 115, TEquip: 4839}, Situation{2, 1, false, 0, 0, 0}},
		{"T mid from 2420", RoundState{TAlive: 2, CTAlive: 1, TimeRemaining: 115, TEquip: 4840}, Situation{2, 1, false, 0, 1, 0}},
		{"T high from 3900", RoundState{TAlive: 1, CTAlive: 1, TimeRemaining: 115, TEquip: 3900}, Situation{1, 1, false, 0, 2, 0}},
		{"CT mid from 2837.5", RoundState{TAlive: 1, CTAlive: 2, TimeRemaining: 115, CTEquip: 5675}, Situation{1, 2, false, 0, 0, 1}},
		{"CT below 2837.5", RoundState{TAlive: 1, CTAlive: 2, TimeRemaining: 115, CTEquip: 5674}, Situation{1, 2, false, 0, 0, 0}},
		{"CT high from 4200", RoundState{TAlive: 1, CTAlive: 1, TimeRemaining: 115, CTEquip: 4200}, Situation{1, 1, false, 0, 0, 2}},
		{"round clock mid past 115/3 s", RoundState{TAlive: 1, CTAlive: 1, TimeRemaining: 115 - 38.34375}, Situation{1, 1, false, 1, 0, 0}},
		{"round clock early just before", RoundState{TAlive: 1, CTAlive: 1, TimeRemaining: 115 - 38.328125}, Situation{1, 1, false, 0, 0, 0}},
		{"round clock mid just before 2*115/3 s", RoundState{TAlive: 1, CTAlive: 1, TimeRemaining: 115 - 76.65625}, Situation{1, 1, false, 1, 0, 0}},
		{"round clock late past 2*115/3 s", RoundState{TAlive: 1, CTAlive: 1, TimeRemaining: 115 - 76.671875}, Situation{1, 1, false, 2, 0, 0}},
		{"past the round clock", RoundState{TAlive: 1, CTAlive: 1, TimeRemaining: 0}, Situation{1, 1, false, 2, 0, 0}},
		{"bomb clock early at the plant", RoundState{TAlive: 1, CTAlive: 1, BombPlanted: true, TimeRemaining: 40}, Situation{1, 1, true, 0, 0, 0}},
		{"bomb clock early just before 40/3 s", RoundState{TAlive: 1, CTAlive: 1, BombPlanted: true, TimeRemaining: 40 - 13.328125}, Situation{1, 1, true, 0, 0, 0}},
		{"bomb clock mid past 40/3 s", RoundState{TAlive: 1, CTAlive: 1, BombPlanted: true, TimeRemaining: 40 - 13.34375}, Situation{1, 1, true, 1, 0, 0}},
		{"bomb clock late", RoundState{TAlive: 1, CTAlive: 1, BombPlanted: true, TimeRemaining: 5}, Situation{1, 1, true, 2, 0, 0}},
		{"nobody alive is low", RoundState{TAlive: 0, CTAlive: 3, BombPlanted: true, TimeRemaining: 40, TEquip: 9000, CTEquip: 15000}, Situation{0, 3, true, 0, 0, 2}},
		{"a sixth player counts as five", RoundState{TAlive: 6, CTAlive: 5, TimeRemaining: 115, TEquip: 6 * 2500}, Situation{5, 5, false, 0, 1, 0}},
	} {
		if got := tc.s.Situation(); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// Every non-decided situation has a cell strictly between 0 and 1.
func TestEverySituationHasACell(t *testing.T) {
	cells := DefaultTables().Situations
	n := 0
	for ta := 0; ta <= 5; ta++ {
		for cta := 1; cta <= 5; cta++ {
			for _, pl := range []bool{false, true} {
				if ta == 0 && !pl {
					continue
				}
				for tm := 0; tm < 3; tm++ {
					for te := 0; te < 3; te++ {
						if ta == 0 && te > 0 {
							continue
						}
						for cte := 0; cte < 3; cte++ {
							p, ok := cells[Situation{ta, cta, pl, tm, te, cte}]
							if !ok || p <= 0 || p >= 1 {
								t.Errorf("%v: %v (present %v)", Situation{ta, cta, pl, tm, te, cte}, p, ok)
							}
							n++
						}
					}
				}
			}
		}
	}
	if n != 1395 || len(cells) != n {
		t.Errorf("%d situations, %d cells; want 1395", n, len(cells))
	}
}

// Monotonicity per (time, economy) slice: a CT dying never lowers P(T), a T dying never raises it
// (down to 0 Ts planted), and a plant (bomb clock early) never lowers it at the same alive counts
// and economy, whatever third of the round clock it came in.
func TestTableMonotone(t *testing.T) {
	c := DefaultTables().Situations
	get := func(ta, cta int, pl bool, tm, te, cte int) (float64, bool) {
		if ta == 0 {
			te = 0
		}
		p, ok := c[Situation{ta, cta, pl, tm, te, cte}]
		return p, ok
	}
	for _, pl := range []bool{false, true} {
		lo := 1
		if pl {
			lo = 0
		}
		for tm := 0; tm < 3; tm++ {
			for te := 0; te < 3; te++ {
				for cte := 0; cte < 3; cte++ {
					for ta := lo; ta <= 5; ta++ {
						for cta := 2; cta <= 5; cta++ {
							a, _ := get(ta, cta, pl, tm, te, cte)
							b, _ := get(ta, cta-1, pl, tm, te, cte)
							if b < a {
								t.Errorf("CT death %dv%d→%dv%d pl=%v t=%d e=%d/%d: %.4f→%.4f", ta, cta, ta, cta-1, pl, tm, te, cte, a, b)
							}
						}
					}
					for cta := 1; cta <= 5; cta++ {
						for ta := 5; ta > lo; ta-- {
							a, _ := get(ta, cta, pl, tm, te, cte)
							b, ok := get(ta-1, cta, pl, tm, te, cte)
							if ok && b > a {
								t.Errorf("T death %dv%d→%dv%d pl=%v t=%d e=%d/%d: %.4f→%.4f", ta, cta, ta-1, cta, pl, tm, te, cte, a, b)
							}
						}
					}
				}
			}
		}
	}
	for ta := 1; ta <= 5; ta++ {
		for cta := 1; cta <= 5; cta++ {
			for te := 0; te < 3; te++ {
				for cte := 0; cte < 3; cte++ {
					planted, _ := get(ta, cta, true, 0, te, cte)
					for tm := 0; tm < 3; tm++ {
						if none, _ := get(ta, cta, false, tm, te, cte); planted < none {
							t.Errorf("plant %dv%d t=%d e=%d/%d: %.4f→%.4f", ta, cta, tm, te, cte, none, planted)
						}
					}
				}
			}
		}
	}
}

func TestDecidedRoundsAreTerminal(t *testing.T) {
	e := NewDefaultEngine()
	for _, tc := range []struct {
		name  string
		s     RoundState
		tWins float64
	}{
		{"last CT", RoundState{TAlive: 5, CTAlive: 0}, 1},
		{"last CT, planted", RoundState{TAlive: 2, CTAlive: 0, BombPlanted: true}, 1},
		{"last T", RoundState{TAlive: 0, CTAlive: 5}, 0},
		{"negative CT", RoundState{TAlive: 2, CTAlive: -1, BombPlanted: true}, 1},
		{"negative T", RoundState{TAlive: -1, CTAlive: 5}, 0},
		{"defused", RoundState{TAlive: 2, CTAlive: 3, BombPlanted: true, BombDefused: true}, 0},
	} {
		if got := e.GetWinProbability(&tc.s, fact.SideT); got != tc.tWins {
			t.Errorf("%s: P(T) %v, want %v", tc.name, got, tc.tWins)
		}
		if got := e.GetWinProbability(&tc.s, fact.SideCT); got != 1-tc.tWins {
			t.Errorf("%s: P(CT) %v, want %v", tc.name, got, 1-tc.tWins)
		}
	}
	// Ts all dead with the bomb planted is the defuse race, still a table read.
	if p := e.GetWinProbability(&RoundState{TAlive: 0, CTAlive: 1, BombPlanted: true, TimeRemaining: 30}, fact.SideT); p <= 0 || p >= 1 {
		t.Errorf("0v1 planted: %.4f", p)
	}
}

// A kill takes the victim's equipment off its side, floored at 0, and can cross an economy
// boundary: two CTs at 9,000 are high (4,500 each); losing the 5,500 one leaves 3,500, mid.
func TestRecordDeathTakesTheVictimsEquipment(t *testing.T) {
	before := RoundState{TAlive: 2, CTAlive: 2, TimeRemaining: 100, TEquip: 6000, CTEquip: 9000}
	after := before.Clone()
	after.RecordDeath(fact.SideCT, 5500)
	if after.CTAlive != 1 || after.CTEquip != 3500 || after.TEquip != 6000 {
		t.Fatalf("after %+v", after)
	}
	if b, a := before.Situation().CTEcon, after.Situation().CTEcon; b != 2 || a != 1 {
		t.Fatalf("CT economy %d → %d, want 2 → 1", b, a)
	}
	after.RecordDeath(fact.SideCT, 9999)
	if after.CTAlive != 0 || after.CTEquip != 0 {
		t.Fatalf("floored: %+v", after)
	}
}

// A plant at round clock 4 s is valued on the bomb clock's early third, not as a bomb about to blow.
func TestPlantSwingReadsTheBombClock(t *testing.T) {
	e := NewDefaultEngine()
	before := NewRoundState(3, 3, "de_dust2")
	before.SetTimeRemaining(4)
	after := before.Clone()
	after.SetBombPlanted()
	if s := after.Situation(); s.Time != 0 || !s.Planted {
		t.Fatalf("after the plant %+v, want planted, early", s)
	}
	want := e.GetWinProbability(after, fact.SideT) - e.GetWinProbability(before, fact.SideT)
	if got := e.CalculateBombPlantSwing(before); got != want {
		t.Fatalf("plant swing %v, want %v", got, want)
	}
}

func TestCalculateBombDefuseSwingNonZero(t *testing.T) {
	state := NewRoundState(2, 3, "de_dust2")
	state.SetBombPlanted()
	if delta := NewDefaultEngine().CalculateBombDefuseSwing(state); delta <= 0 {
		t.Fatalf("defuse swing = %f, want > 0", delta)
	}
}

// A map's offset moves P(T) in logit space after the table read; other maps read the table as is.
func TestMapOffset(t *testing.T) {
	tables := NewProbabilityTables()
	tables.Situations[Situation{TAlive: 5, CTAlive: 5}] = 0.5
	tables.MapOffsets["de_tsided"] = math.Log(3)
	e := NewEngine(tables)
	for m, want := range map[string]float64{"de_tsided": 0.75, "de_other": 0.5} {
		got := e.GetWinProbability(&RoundState{TAlive: 5, CTAlive: 5, TimeRemaining: 115, Map: m}, fact.SideT)
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("%s: %v, want %v", m, got, want)
		}
	}
}
