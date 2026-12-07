package swing

import (
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/engine/row"
	ratingswing "github.com/csconfederation/fragg-3.0/rating/swing"
)

// Two Ts (1, 2) against two CTs (3, 4): T 1 hurts CT 3 for 100 at tick 640 and kills 3 at tick 768
// (2 s later); a bot kills CT 4, and T 1 wins.
func TestCalc(t *testing.T) {
	weapon := fact.EqAWP
	t1 := &fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}
	c3 := &fact.Player{Steam64: 3, Side: fact.SideCT, EquipValue: 4000}
	c4 := &fact.Player{Steam64: 4, Side: fact.SideCT, EquipValue: 4000}
	bot := &fact.Player{Steam64: 0, IsBot: true, Side: fact.SideT, EquipValue: 4000}
	open := fact.Snapshot{Players: []fact.Player{{Steam64: 1, Side: fact.SideT, Alive: true}, {Steam64: 2, Side: fact.SideT, Alive: true},
		{Steam64: 3, Side: fact.SideCT, Alive: true}, {Steam64: 4, Side: fact.SideCT, Alive: true}}}
	hurt := round.Event{Event: match.Event{Fact: fact.Hurt{Snapshot: fact.Snapshot{Tick: 640}, Attacker: t1, Player: c3, HealthDamageTaken: 100}, Live: true},
		Context: round.Context{Dealt: true, Enemy: true, After: round.State{TAlive: 2, CTAlive: 2}}}
	kill := func(k, v *fact.Player, tick int, before, after round.State, alive ...fact.Player) round.Event {
		return round.Event{Event: match.Event{Fact: fact.Kill{Snapshot: fact.Snapshot{Tick: tick}, Killer: k, Victim: v, Weapon: &weapon}, Live: true},
			Context: round.Context{Expected: true, Victim: true, Killer: true, Enemy: true, Before: before, After: after, Alive: alive}}
	}
	end := round.Event{Event: match.Event{Fact: fact.RoundEnd{Snapshot: fact.Snapshot{Tick: 1000, Players: []fact.Player{
		{Steam64: 1, Side: fact.SideT, Alive: true}, {Steam64: 2, Side: fact.SideT, Alive: true}}}, Winner: fact.SideT},
		Live: true, Win: true, Winner: "a", Roster: match.Roster{T: []int{0, 1}}}}
	r := &round.Round{Rules: fact.CS2, Num: 2, Map: "de_dust2", InitT: 2, InitCT: 2, TClan: "a", CTClan: "b", Open: open,
		Roster: match.Roster{T: []int{0, 1}, CT: []int{2, 3}},
		OpenMembers: map[uint64]match.Member{1: {Steam64: 1, Side: fact.SideT}, 2: {Steam64: 2, Side: fact.SideT},
			3: {Steam64: 3, Side: fact.SideCT}, 4: {Steam64: 4, Side: fact.SideCT}},
		Events: []round.Event{hurt,
			kill(t1, c3, 768, round.State{TAlive: 2, CTAlive: 2}, round.State{TAlive: 2, CTAlive: 1}, fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}, fact.Player{Steam64: 2, Side: fact.SideT, EquipValue: 4000}, fact.Player{Steam64: 4, Side: fact.SideCT, EquipValue: 4000}),
			kill(bot, c4, 900, round.State{TAlive: 2, CTAlive: 1}, round.State{TAlive: 2, CTAlive: 0}, fact.Player{Steam64: 1, Side: fact.SideT, EquipValue: 4000}, fact.Player{Steam64: 2, Side: fact.SideT, EquipValue: 4000}),
			end},
		Wins: []int{4}, Commit: 4}
	out := &row.Round{Players: map[uint64]*row.Player{}}
	for id := range r.OpenMembers {
		out.Players[id] = &row.Player{}
	}
	out.Players[0] = &row.Player{}
	Calc(r, out)

	k, v := out.Players[1].Swing, out.Players[3].Swing
	if k.TimeToKillSum != 2 || k.KillsWithTTK != 1 {
		t.Errorf("time to kill %+v", k)
	}
	if k.EcoProbabilitySwing <= 0 || v.EcoProbabilitySwing >= 0 || k.EcoAdjustedKills <= 0 {
		t.Errorf("killer %+v, victim %+v", k, v)
	}
	if b := out.Players[0].Swing; b.EcoProbabilitySwing != 0 || b.KillsWithTTK != 0 {
		t.Errorf("the bot's row: %+v", b)
	}
}

func TestExitFragTrade(t *testing.T) {
	for _, tc := range []struct {
		name  string
		phase round.Phase
		want  float64
	}{
		{name: "live", phase: round.PrePlant, want: 0.06},
		{name: "exit frag", phase: round.Decided},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &state{
				r: &round.Round{Rules: fact.CS2},
				t: NewSwingTrackerWithConfig(ratingswing.DefaultConfig(), fact.CS2.TickRate),
				rows: map[uint64]*member{
					1: {side: fact.SideT},
					2: {side: fact.SideT, lastDeathSwing: -0.2},
					3: {side: fact.SideCT},
				},
			}
			s.t.ResetRound(1, 1, "de_dust2", 0)
			killer := fact.Player{Steam64: 1, Side: fact.SideT}
			victim := fact.Player{Steam64: 3, Side: fact.SideCT}
			s.kill(fact.Kill{Killer: &killer, Victim: &victim}, &round.Event{Context: round.Context{
				Enemy: true, Victim: true, Avenged: []round.Death{{Steam: 2}},
				Before: round.State{Phase: tc.phase, TAlive: 1, CTAlive: 1}, Alive: []fact.Player{killer},
			}})
			if got := s.rows[2].swing; got != tc.want {
				t.Errorf("avenged player's swing = %g, want %g", got, tc.want)
			}
			if tc.phase == round.Decided && s.rows[1].swing != 0 {
				t.Errorf("trader's swing = %g, want 0", s.rows[1].swing)
			}
		})
	}
}
