package swing

import (
	"math"
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/rating/probability"
	ratingswing "github.com/csconfederation/fragg-3.0/rating/swing"
)

const plantTick = 64

func TestPostPlantClockAllocation(t *testing.T) {
	for _, tc := range []struct {
		name       string
		planter    fact.Player
		livingTs   []uint64
		delta      float64
		wantChange [4]float64
	}{
		{"living Ts", fact.Player{Steam64: 1}, []uint64{1, 2}, 0.25, [4]float64{0.125, 0.125, -0.125, -0.125}},
		{"dead human planter", fact.Player{Steam64: 1}, nil, 0.25, [4]float64{0.25, 0, -0.125, -0.125}},
		{"no human planter", fact.Player{IsBot: true}, nil, 0.25, [4]float64{}},
		{"negative drift", fact.Player{Steam64: 1}, []uint64{1, 2}, -0.25, [4]float64{-0.125, -0.125, 0.125, 0.125}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newClockTestRound()
			plantClockTestBomb(s, tc.planter)
			counts := round.State{TAlive: len(tc.livingTs), CTAlive: 2}
			setClockTestProbabilities(s, counts, 0, 8000, tc.delta)
			s.t.SetAlive(counts.TAlive, counts.CTAlive)
			s.t.SetEquip(0, 8000)
			alive := map[uint64]bool{3: true, 4: true}
			for _, id := range tc.livingTs {
				alive[id] = true
			}
			before := clockTestSwing(s)
			s.creditClockDrift(plantTick+20*fact.CS2.TickRate, alive)
			assertClockTestChange(t, before, clockTestSwing(s), tc.wantChange)
			if s.previousClock != 20 {
				t.Errorf("prior read clock = %g, want 20", s.previousClock)
			}
		})
	}
}

func TestPostPlantClockKillRead(t *testing.T) {
	for _, tc := range []struct {
		name       string
		phase      round.Phase
		wantChange [4]float64
	}{
		{name: "before plant", phase: round.PrePlant},
		{name: "post plant includes victim", phase: round.PostPlant, wantChange: [4]float64{0.125, 0.125, -0.125, -0.125}},
		{name: "exit frag", phase: round.Decided},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kill := func(enableClock bool) [4]float64 {
				s := newClockTestRound()
				if tc.phase != round.PrePlant {
					plantClockTestBomb(s, fact.Player{Steam64: 1})
				}
				if !enableClock {
					s.clockActive = false
				}
				before := round.State{Phase: tc.phase, TAlive: 2, CTAlive: 2}
				setClockTestProbabilities(s, before, 8000, 8000, 0.25)
				t1 := fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}
				t2 := fact.Player{Steam64: 2, Side: fact.SideT, EquipValue: 4000}
				ct := fact.Player{Steam64: 3, Side: fact.SideCT, EquipValue: 4000}
				s.kill(fact.Kill{Snapshot: fact.Snapshot{Tick: plantTick + 20*fact.CS2.TickRate}, Killer: &ct, Victim: &t2},
					&round.Event{Context: round.Context{Victim: true, Enemy: true, Before: before,
						Alive: []fact.Player{t1, ct, {Steam64: 4, Side: fact.SideCT, EquipValue: 4000}},
					}})
				return clockTestSwing(s)
			}
			assertClockTestChange(t, kill(false), kill(true), tc.wantChange)
		})
	}
}

func newClockTestRound() *state {
	s := &state{
		r: &round.Round{Rules: fact.CS2},
		t: NewSwingTrackerWithConfig(ratingswing.DefaultConfig(), fact.CS2.TickRate),
		rows: map[uint64]*member{
			1: {side: fact.SideT}, 2: {side: fact.SideT},
			3: {side: fact.SideCT}, 4: {side: fact.SideCT},
		},
	}
	s.t.ResetRound(2, 2, "de_dust2", 1)
	return s
}

func plantClockTestBomb(s *state, planter fact.Player) {
	planter.Side = fact.SideT
	s.event(&round.Event{
		Event: match.Event{Fact: fact.BombPlanted{Snapshot: fact.Snapshot{Tick: plantTick}, Player: &planter}},
		Context: round.Context{
			Before: round.State{TAlive: 2, CTAlive: 2, Phase: round.PrePlant},
			After:  round.State{TAlive: 2, CTAlive: 2, Phase: round.PostPlant},
		},
	})
}

func setClockTestProbabilities(s *state, counts round.State, tEquip, ctEquip int, delta float64) {
	tables := probability.NewProbabilityTables()
	p := probability.RoundState{TAlive: counts.TAlive, CTAlive: counts.CTAlive, TEquip: tEquip, CTEquip: ctEquip,
		BombPlanted: true, TimeRemaining: 40}
	tables.Situations[p.Situation()] = 0.5
	p.TimeRemaining = 20
	tables.Situations[p.Situation()] = 0.5 + delta
	s.t.engine = probability.NewEngine(tables)
}

func clockTestSwing(s *state) [4]float64 {
	return [4]float64{s.rows[1].swing, s.rows[2].swing, s.rows[3].swing, s.rows[4].swing}
}

func assertClockTestChange(t *testing.T, before, after, want [4]float64) {
	t.Helper()
	for i, w := range want {
		if got := after[i] - before[i]; math.Abs(got-w) > 1e-12 {
			t.Errorf("player %d swing changed by %g, want %g", i+1, got, w)
		}
	}
}
