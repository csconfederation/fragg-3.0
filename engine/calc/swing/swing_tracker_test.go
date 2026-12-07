package swing

import (
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	ratingswing "github.com/csconfederation/fragg-3.0/rating/swing"
)

// The residual reads the round's end: the bomb clock at the win tick (a bomb planted at 10 s that
// blows 36 s later has 4 s left, not the 40 s at the plant), and the survivors with their equipment.
func TestResidualReadsTheRoundEnd(t *testing.T) {
	t1 := &fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}
	alive := []fact.Player{{Steam64: 1, Side: fact.SideT, Alive: true, EquipValue: 4000}, {Steam64: 2, Side: fact.SideT, Alive: true, EquipValue: 4000},
		{Steam64: 3, Side: fact.SideCT, Alive: true, EquipValue: 4000}, {Steam64: 4, Side: fact.SideCT, Alive: true, EquipValue: 4000}}
	plantTick := 64 + 10*fact.CS2.TickRate
	plant := round.Event{Event: match.Event{Fact: fact.BombPlanted{Snapshot: fact.Snapshot{Tick: plantTick}, Player: t1}, Live: true},
		Context: round.Context{Before: round.State{TAlive: 2, CTAlive: 2}, After: round.State{TAlive: 2, CTAlive: 2}, Alive: alive}}
	// The blast kills CT 4; the round end's snapshot has the other three.
	end := round.Event{Event: match.Event{Fact: fact.RoundEnd{Snapshot: fact.Snapshot{Tick: plantTick + 36*fact.CS2.TickRate,
		Players: alive[:3]}, Winner: fact.SideT}, Live: true, Win: true, Winner: "a", Roster: match.Roster{T: []int{0, 1}, CT: []int{2}}}}
	r := &round.Round{Rules: fact.CS2, Num: 2, Map: "de_dust2", InitT: 2, InitCT: 2, TClan: "a", CTClan: "b",
		Open: fact.Snapshot{Tick: 64, Players: alive}, Roster: match.Roster{T: []int{0, 1}, CT: []int{2, 3}},
		OpenMembers: map[uint64]match.Member{1: {Steam64: 1, Side: fact.SideT}, 2: {Steam64: 2, Side: fact.SideT},
			3: {Steam64: 3, Side: fact.SideCT}, 4: {Steam64: 4, Side: fact.SideCT}},
		Events: []round.Event{plant, end}, Wins: []int{1}, Commit: 1}
	s := &state{r: r, t: NewSwingTrackerWithConfig(ratingswing.DefaultConfig(), fact.CS2.TickRate), rows: map[uint64]*member{}}
	s.open()
	s.event(&r.Events[0])
	s.win(r.WinList()[0])
	st := s.t.roundState
	if st.TimeRemaining != 4 || st.TAlive != 2 || st.CTAlive != 1 || st.TEquip != 8000 || st.CTEquip != 4000 {
		t.Fatalf("residual state %+v, want 4 s left, 2v1, 8000/4000", st)
	}
}

// After a kill the state keeps the players alive and their equipment: killing the 5,500 CT of two
// (9,000, high) leaves one at 3,500 (mid).
func TestKillRetainsTheAliveEquipment(t *testing.T) {
	weapon := fact.EqAWP
	t1 := &fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}
	c3 := &fact.Player{Steam64: 3, Side: fact.SideCT, EquipValue: 5500}
	open := []fact.Player{{Steam64: 1, Side: fact.SideT, Alive: true, EquipValue: 4000}, {Steam64: 2, Side: fact.SideT, Alive: true, EquipValue: 4000},
		{Steam64: 3, Side: fact.SideCT, Alive: true, EquipValue: 5500}, {Steam64: 4, Side: fact.SideCT, Alive: true, EquipValue: 3500}}
	kill := round.Event{Event: match.Event{Fact: fact.Kill{Snapshot: fact.Snapshot{Tick: 640}, Killer: t1, Victim: c3, Weapon: &weapon}, Live: true},
		Context: round.Context{Expected: true, Victim: true, Killer: true, Enemy: true, Before: round.State{TAlive: 2, CTAlive: 2},
			After: round.State{TAlive: 2, CTAlive: 1}, Alive: []fact.Player{open[0], open[1], open[3]}}}
	r := &round.Round{Rules: fact.CS2, Num: 2, Map: "de_dust2", InitT: 2, InitCT: 2, Open: fact.Snapshot{Tick: 64, Players: open},
		Roster: match.Roster{T: []int{0, 1}, CT: []int{2, 3}}, Events: []round.Event{kill}, Commit: 1}
	s := &state{r: r, t: NewSwingTrackerWithConfig(ratingswing.DefaultConfig(), fact.CS2.TickRate), rows: map[uint64]*member{}}
	s.open()
	if st := s.t.roundState; st.CTEquip != 9000 || st.Situation().CTEcon != 2 {
		t.Fatalf("open %+v, want CT 9000 (high)", st)
	}
	s.event(&r.Events[0])
	if st := s.t.roundState; st.CTAlive != 1 || st.CTEquip != 3500 || st.TEquip != 8000 || st.Situation().CTEcon != 1 {
		t.Fatalf("after the kill %+v, want 2v1, 8000/3500 (CT mid)", st)
	}
}

// A plant after the round is decided (a time win's RoundEnd lands first) swings nothing.
func TestPlantAfterTheRoundIsDecided(t *testing.T) {
	t1 := &fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}
	alive := []fact.Player{{Steam64: 1, Side: fact.SideT, Alive: true, EquipValue: 4000}, {Steam64: 2, Side: fact.SideT, Alive: true, EquipValue: 4000},
		{Steam64: 3, Side: fact.SideCT, Alive: true, EquipValue: 4000}, {Steam64: 4, Side: fact.SideCT, Alive: true, EquipValue: 4000}}
	plant := round.Event{Event: match.Event{Fact: fact.BombPlanted{Snapshot: fact.Snapshot{Tick: 640}, Player: t1}, Live: true},
		Context: round.Context{Before: round.State{Phase: round.Decided, TAlive: 2, CTAlive: 2},
			After: round.State{Phase: round.Decided, TAlive: 2, CTAlive: 2}, Alive: alive}}
	r := &round.Round{Rules: fact.CS2, Num: 2, Map: "de_anubis", InitT: 2, InitCT: 2, Open: fact.Snapshot{Tick: 64, Players: alive},
		Roster: match.Roster{T: []int{0, 1}, CT: []int{2, 3}}, Events: []round.Event{plant}, Commit: 1}
	s := &state{r: r, t: NewSwingTrackerWithConfig(ratingswing.DefaultConfig(), fact.CS2.TickRate), rows: map[uint64]*member{}}
	s.open()
	s.event(&r.Events[0])
	for id, m := range s.rows {
		if m.swing != 0 {
			t.Fatalf("player %d swing %v after a decided-round plant, want 0", id, m.swing)
		}
	}
	if !s.rows[1].planted {
		t.Fatal("the plant still counts as a plant")
	}
}

// A sixth player after a join stays counted: their side's death leaves five, as the collector reads it.
func TestSixthPlayerDeathLeavesFive(t *testing.T) {
	st := NewSwingTrackerWithConfig(ratingswing.DefaultConfig(), fact.CS2.TickRate)
	st.ResetRound(5, 6, "de_dust2", 64)
	st.SetAlive(5, 6)
	st.SetEquip(20000, 30000)
	after := st.roundState.Clone()
	after.RecordDeath(fact.SideCT, 5000)
	if s := after.Situation(); s.CTAlive != 5 || s.CTEcon != 2 {
		t.Fatalf("after %+v, want 5 CTs alive, high economy (25,000 / 5)", s)
	}
}
