package probability

// Situation is the bucketed state the win-probability table is keyed on (Core-planning#760).
// Time is the third of the round clock before the plant, of the bomb clock after it; TEcon and
// CTEcon are low/mid/high (0-2) from the side's equipment per alive player, low with nobody alive.
type Situation struct {
	TAlive, CTAlive int
	Planted         bool
	Time            int
	TEcon, CTEcon   int
}

// Economy cut points on equipment per alive player: low below the first, high from the second.
var (
	tEconCuts  = [2]float64{2420, 3900}
	ctEconCuts = [2]float64{2837.5, 4200}
)

// Situation buckets the state as probt-tools/wpgrade.py does; the two must agree exactly.
func (s *RoundState) Situation() Situation {
	ta, cta := min(max(s.TAlive, 0), 5), min(max(s.CTAlive, 0), 5)
	t := third(RoundTimeSeconds-s.TimeRemaining, RoundTimeSeconds)
	if s.BombPlanted {
		t = third(BombTimerSeconds-s.TimeRemaining, BombTimerSeconds)
	}
	return Situation{TAlive: ta, CTAlive: cta, Planted: s.BombPlanted, Time: t,
		TEcon: econ(s.TEquip, ta, tEconCuts), CTEcon: econ(s.CTEquip, cta, ctEconCuts)}
}

func third(elapsed, total float64) int {
	switch {
	case elapsed < total/3:
		return 0
	case elapsed < 2*total/3:
		return 1
	}
	return 2
}

func econ(equip, alive int, cuts [2]float64) int {
	if alive <= 0 {
		return 0
	}
	switch v := float64(equip) / float64(alive); {
	case v < cuts[0]:
		return 0
	case v < cuts[1]:
		return 1
	}
	return 2
}
