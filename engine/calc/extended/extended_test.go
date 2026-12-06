package extended

import (
	"encoding/json"
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/engine/row"
)

func TestWeaponResolution(t *testing.T) {
	for _, test := range []struct {
		equipment int
		raw, want string
	}{
		{fact.EqMolotov, "", "fire"},
		{fact.EqIncendiary, "molotov", "fire"},
		{0, "inferno", "fire"},
		{0, "incgrenade", "fire"},
		{0, "incendiarygrenade", "fire"},
		{0, "hegrenade", "hegrenade"},
		{0, "trigger_hurt", "world"},
		{fact.EqAWP, "not_a_weapon", "awp"},
		{0, "not_a_weapon", "unknown"},
	} {
		if actual := resolve(&test.equipment, test.raw); actual != test.want {
			t.Errorf("resolve(%d, %q) = %q, want %q", test.equipment, test.raw, actual, test.want)
		}
	}
}

func fireEvent(p *fact.Player, tick, weapon int) round.Event {
	return round.Event{Event: match.Event{Fact: fact.WeaponFire{Tick: tick, Shooter: p, Weapon: weapon}}}
}

func hurtEvent(p *fact.Player, tick, weapon int) round.Event {
	return round.Event{Event: match.Event{Fact: fact.Hurt{Snapshot: fact.Snapshot{Tick: tick}, Attacker: p,
		Weapon: &weapon, HealthDamageTaken: 30}}, Context: round.Context{Enemy: true, Dealt: true}}
}

func TestRoundSideCredit(t *testing.T) {
	switched := &fact.Player{Steam64: 1, Side: fact.SideCT}
	victim := &fact.Player{Steam64: 2, Side: fact.SideT}
	w := 303
	events := []round.Event{
		fireEvent(switched, 100, w),
		hurtEvent(switched, 100, w),
		{Event: match.Event{Fact: fact.Kill{Killer: switched, Victim: victim, Weapon: &w, Headshot: true}},
			Context: round.Context{Enemy: true}},
	}
	// The event's side changed after the round row was assigned.
	rows := &row.Round{Players: map[uint64]*row.Player{1: {ID: row.ID{SteamID: "1", Side: 2}}, 2: {ID: row.ID{SteamID: "2", Side: 3}}}}
	s := New()
	s.Round(&round.Round{Events: events, Commit: len(events)}, rows)
	if w := s.Weapons()[0]; w.Side != 2 || w.Shots != 1 || w.Damage != 30 || w.Kills != 1 ||
		w.HeadshotKills != 1 || w.DamageEvents != 1 {
		t.Fatalf("weapon row %+v", w)
	}
	if k := s.Kills[0]; *k.KillerSide != 2 || *k.VictimSide != 3 {
		t.Fatalf("kill sides %d, %d", *k.KillerSide, *k.VictimSide)
	}
}

func TestOrdinalsAndObservations(t *testing.T) {
	bot := &fact.Player{IsBot: true, UserID: 47}
	wing := fact.Kill{Victim: bot, Snapshot: fact.Snapshot{Tick: 24}, WeaponRaw: "unmapped"}
	events := []round.Event{
		{Event: match.Event{Fact: fact.Frame{}}},
		{Event: match.Event{Fact: wing, Dropped: true}},
		{Event: match.Event{Fact: wing}},
		{Event: match.Event{Fact: fact.ChickenDeath{Tick: 24}}},
		{Event: match.Event{Fact: wing}}, // post-commit
	}
	s := New()
	s.Round(&round.Round{Num: 5, Events: events, Commit: 4}, &row.Round{})
	if len(s.Kills) != 1 || len(s.OtherKills) != 1 {
		t.Fatalf("%d kills, %d other kills", len(s.Kills), len(s.OtherKills))
	}
	k, c := s.Kills[0], s.OtherKills[0]
	if k.RoundNum != 5 || k.Ordinal != 2 || c.RoundNum != 5 || c.Ordinal != 3 || c.Type != "chicken" {
		t.Fatalf("kill %+v, other kill %+v", k, c)
	}
	if !k.VictimIsBot || *k.Victim != "0" || *k.VictimUserID != 47 ||
		k.Weapon != "unknown" || k.WeaponRaw != "unmapped" || c.Killer != nil || c.Weapon != nil {
		t.Fatalf("kill %+v, other kill %+v", k, c)
	}
	body, err := json.Marshal(k)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"killer", "killerAirborne", "victimAirborne", "killerHP", "killerPos", "victimPos",
		"victimEquip", "victimBlindRemaining", "victimPlanting"} {
		if string(fields[key]) != "null" {
			t.Errorf("%s = %s, want null", key, fields[key])
		}
	}
}

// The avenged death's row is traded and the avenging kill is a trade kill, joined by ordinal.
func TestTradedJoin(t *testing.T) {
	a, b, c := &fact.Player{Steam64: 1, Side: fact.SideT}, &fact.Player{Steam64: 11, Side: fact.SideCT},
		&fact.Player{Steam64: 12, Side: fact.SideCT}
	w := 7
	events := []round.Event{
		{Event: match.Event{Fact: fact.Frame{}}},
		{Event: match.Event{Fact: fact.Kill{Killer: a, Victim: b, Weapon: &w}}, Context: round.Context{Enemy: true}},
		{Event: match.Event{Fact: fact.Kill{Killer: c, Victim: a, Weapon: &w}},
			Context: round.Context{Enemy: true, Avenged: []round.Death{{Steam: 11, Ordinal: 1}}}},
	}
	rows := &row.Round{Players: map[uint64]*row.Player{1: {ID: row.ID{SteamID: "1", Side: 2}},
		11: {ID: row.ID{SteamID: "11", Side: 3}}, 12: {ID: row.ID{SteamID: "12", Side: 3}}}}
	s := New()
	s.Round(&round.Round{Events: events, Commit: len(events)}, rows)
	first, second := s.Kills[0], s.Kills[1]
	if !first.Traded || first.IsTradeKill || second.Traded || !second.IsTradeKill {
		t.Fatalf("first %+v, second %+v", first, second)
	}
}
