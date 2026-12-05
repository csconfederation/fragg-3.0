package swing

import (
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/engine/row"
)

// The residual reads the bomb clock at the win: a bomb planted at 10 s that blows 36 s later is
// at 4 s (the lowest bomb-clock band), not the 40 s left at the plant, so the planter's residual
// shrinks as the win moves later.
func TestResidualReadsTheClockAtTheWin(t *testing.T) {
	planter := func(winAfter int) float64 {
		t1 := &fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}
		alive := []fact.Player{{Steam64: 1, Side: fact.SideT, Alive: true}, {Steam64: 2, Side: fact.SideT, Alive: true},
			{Steam64: 3, Side: fact.SideCT, Alive: true}, {Steam64: 4, Side: fact.SideCT, Alive: true}}
		plantTick := 64 + 10*fact.TickRate
		plant := round.Event{Event: match.Event{Fact: fact.BombPlanted{Snapshot: fact.Snapshot{Tick: plantTick}, Player: t1}, Live: true},
			Context: round.Context{After: round.State{TAlive: 2, CTAlive: 2}, Alive: alive}}
		end := round.Event{Event: match.Event{Fact: fact.RoundEnd{Snapshot: fact.Snapshot{Tick: plantTick + winAfter*fact.TickRate,
			Players: alive}, Winner: fact.SideT}, Live: true, Win: true, Winner: "a", Roster: match.Roster{T: []int{0, 1}}}}
		r := &round.Round{Num: 2, Map: "de_dust2", InitT: 2, InitCT: 2, TClan: "a", CTClan: "b",
			Open: fact.Snapshot{Tick: 64, Players: alive}, Roster: match.Roster{T: []int{0, 1}, CT: []int{2, 3}},
			OpenMembers: map[uint64]match.Member{1: {Steam64: 1, Side: fact.SideT}, 2: {Steam64: 2, Side: fact.SideT},
				3: {Steam64: 3, Side: fact.SideCT}, 4: {Steam64: 4, Side: fact.SideCT}},
			Events: []round.Event{plant, end}, Wins: []int{1}, Commit: 1}
		out := &row.Round{Players: map[uint64]*row.Player{}}
		for id := range r.OpenMembers {
			out.Players[id] = &row.Player{}
		}
		Calc(r, out)
		return out.Players[1].Swing.EcoProbabilitySwing
	}
	early, late := planter(1), planter(36)
	if late >= early {
		t.Fatalf("planter swing with the win 36 s after the plant %v, 1 s after %v: the residual kept the plant's clock", late, early)
	}
}
