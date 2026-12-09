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

func aimRound(t *testing.T, events ...round.Event) Weapon {
	t.Helper()
	rows := &row.Round{Players: map[uint64]*row.Player{1: {ID: row.ID{SteamID: "1", Side: 2}}}}
	s := New()
	s.Round(&round.Round{Rules: fact.CS2, Events: events, Commit: len(events)}, rows)
	if len(s.Weapons()) != 1 {
		t.Fatalf("weapon rows %+v", s.Weapons())
	}
	return s.Weapons()[0]
}

func shotAt(tick, weapon int, a *fact.Aim) round.Event {
	if a != nil {
		a.Sampled = true
	}
	return round.Event{Event: match.Event{Fact: fact.WeaponFire{Tick: tick, Shooter: &fact.Player{Steam64: 1}, Weapon: weapon, Aim: a}}}
}

func hitAt(tick, weapon, group int) round.Event {
	e := hurtEvent(&fact.Player{Steam64: 1}, tick, weapon)
	h := e.Fact.(fact.Hurt)
	h.HitGroup = group
	e.Fact = h
	return e
}

func decided(e round.Event) round.Event {
	e.Before.Phase = round.Decided
	return e
}

func TestShotHitsAndZones(t *testing.T) {
	const ak = 303
	zero := hitAt(100, ak, 1)
	h := zero.Fact.(fact.Hurt)
	h.HealthDamageTaken = 0
	zero.Fact = h
	for _, test := range []struct {
		name                   string
		events                 []round.Event
		hitShots, head, others int
	}{
		{"hurt before shot", []round.Event{hitAt(100, ak, 1), shotAt(100, ak, nil)}, 1, 1, 0},
		{"one shot, two victims", []round.Event{shotAt(100, ak, nil), hitAt(100, ak, 1), hitAt(100, ak, 10)}, 1, 1, 1},
		{"ambiguous", []round.Event{shotAt(100, ak, nil), shotAt(100, ak, nil), hitAt(100, ak, 2)}, 0, 0, 0},
		{"other tick", []round.Event{shotAt(100, ak, nil), hitAt(101, ak, 8)}, 0, 0, 0},
		{"zero HP", []round.Event{shotAt(100, ak, nil), zero}, 0, 0, 0},
		{"post-round still counts", []round.Event{decided(shotAt(100, ak, nil)), decided(hitAt(100, ak, 1))}, 1, 1, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := aimRound(t, test.events...)
			zones := w.HeadHits + w.NeckHits + w.ChestHits + w.StomachHits + w.LeftArmHits + w.RightArmHits + w.LeftLegHits +
				w.RightLegHits + w.OtherHits
			if w.HitShots != test.hitShots || w.HeadHits != test.head || w.OtherHits != test.others || zones > w.DamageEvents {
				t.Fatalf("%+v", w)
			}
		})
	}
}

func TestFirstShots(t *testing.T) {
	const ak, awp = 303, fact.EqAWP
	crouched := &fact.Aim{Ducking: true}
	// AK recovery: 0.368 s standing = 23.552 ticks, 0.305257 s crouched = 19.536 ticks.
	for _, test := range []struct {
		name         string
		events       []round.Event
		firsts, hits int
	}{
		{"first of round", []round.Event{shotAt(100, ak, nil), hitAt(100, ak, 1)}, 1, 1},
		{"23 ticks is too soon", []round.Event{shotAt(100, ak, nil), shotAt(123, ak, nil)}, 1, 0},
		{"24 ticks starts a burst", []round.Event{shotAt(100, ak, nil), shotAt(124, ak, nil)}, 2, 0},
		{"crouched recovers sooner", []round.Event{shotAt(100, ak, nil), shotAt(120, ak, crouched)}, 2, 0},
		{"AWP has none", []round.Event{shotAt(100, awp, nil), shotAt(300, awp, nil)}, 0, 0},
		{"decided round", []round.Event{decided(shotAt(100, ak, nil))}, 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if w := aimRound(t, test.events...); w.FirstShots != test.firsts || w.FirstShotHits != test.hits {
				t.Fatalf("%+v", w)
			}
		})
	}
}

func TestSprays(t *testing.T) {
	const ak, deagle = 303, 4
	// AK cycle 0.1 s = 6.4 ticks; a run allows 9.6.
	run := func(weapon int, ticks ...int) []round.Event {
		var out []round.Event
		for _, tick := range ticks {
			out = append(out, shotAt(tick, weapon, nil))
		}
		return out
	}
	for _, test := range []struct {
		name        string
		events      []round.Event
		shots, hits int
	}{
		{"three in a row", append(run(ak, 100, 106, 113), hitAt(113, ak, 2)), 3, 1},
		{"two is a burst", run(ak, 100, 106), 0, 0},
		{"a gap ends the run", run(ak, 100, 106, 116, 122, 128), 3, 0},
		{"not full-auto", run(deagle, 100, 115, 130), 0, 0},
		{"XM1014 doesn't spray", run(204, 100, 123, 146), 0, 0},
		{"decided shots don't extend a run", append(run(ak, 100, 106), decided(shotAt(112, ak, nil))), 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if w := aimRound(t, test.events...); w.SprayShots != test.shots || w.SprayHitShots != test.hits {
				t.Fatalf("%+v", w)
			}
		})
	}
}

func TestCounterStrafe(t *testing.T) {
	const ak, awp = 303, fact.EqAWP
	// AK limit 0.34 × 215 = 73.1 u/s; scoped AWP 0.34 × 100 = 34.
	for _, test := range []struct {
		name        string
		weapon      int
		aim         *fact.Aim
		shots, good int
	}{
		{"stopped", ak, &fact.Aim{Speed: 73, SpeedOK: true}, 1, 1},
		{"moving", ak, &fact.Aim{Speed: 74, SpeedOK: true}, 1, 0},
		{"scoped AWP", awp, &fact.Aim{Speed: 40, SpeedOK: true, Scoped: true}, 1, 0},
		{"unscoped AWP", awp, &fact.Aim{Speed: 40, SpeedOK: true}, 1, 1},
		{"no speed sample", ak, &fact.Aim{}, 0, 0},
		{"airborne", ak, &fact.Aim{SpeedOK: true, Airborne: true}, 0, 0},
		{"ducking", ak, &fact.Aim{SpeedOK: true, Ducking: true}, 0, 0},
		{"no pawn", ak, nil, 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if w := aimRound(t, shotAt(100, test.weapon, test.aim)); w.CSShots != test.shots || w.CSGoodShots != test.good {
				t.Fatalf("%+v", w)
			}
		})
	}
}

func TestShotTimingIsPerPlayer(t *testing.T) {
	const ak, deagle = 303, 4
	events := []round.Event{shotAt(100, ak, nil), shotAt(106, ak, nil), shotAt(150, deagle, nil), shotAt(156, ak, nil),
		shotAt(162, ak, nil)}
	rows := &row.Round{Players: map[uint64]*row.Player{1: {ID: row.ID{SteamID: "1", Side: 2}}}}
	s := New()
	s.Round(&round.Round{Rules: fact.CS2, Events: events, Commit: len(events)}, rows)
	byName := map[string]Weapon{}
	for _, w := range s.Weapons() {
		byName[w.Weapon] = w
	}
	// The Deagle shot 44 ticks after the AK's is not a burst start (Deagle recovery 0.8112 s = 51.9 ticks); the AK's
	// runs on either side of it are two shots each, so neither is a spray, and only the AK's first shot starts a burst.
	if byName["deagle"].FirstShots != 0 || byName["ak47"].FirstShots != 1 || byName["ak47"].SprayShots != 0 {
		t.Fatalf("%+v", s.Weapons())
	}
}

func TestPurchases(t *testing.T) {
	end := func(win bool, buys map[uint64]map[int]int) round.Event {
		return round.Event{Event: match.Event{Fact: fact.RoundEnd{Purchases: buys}, Win: win}}
	}
	events := []round.Event{
		end(false, map[uint64]map[int]int{1: {fact.EqAWP: 9}}), // not a win: ignored
		end(true, map[uint64]map[int]int{1: {fact.EqAWP: 1, fact.EqMolotov: 1, 402: 1}, 3: {fact.EqAWP: 1}}),
		end(true, map[uint64]map[int]int{1: {fact.EqAWP: 1, fact.EqMolotov: 1, 403: 1}}), // cumulative: the last win counts
		end(true, map[uint64]map[int]int{1: {fact.EqAWP: 5}}),                            // post-commit
	}
	// Player 3 has no round row.
	rows := &row.Round{Players: map[uint64]*row.Player{1: {ID: row.ID{SteamID: "1", Side: 2}}}}
	s := New()
	s.Round(&round.Round{Events: events, Commit: 3}, rows)
	got := map[string]int{}
	for _, w := range s.Weapons() {
		if w.SteamID != "1" || w.Side != 2 || w.Shots != 0 {
			t.Fatalf("weapon row %+v", w)
		}
		got[w.Weapon] = w.Purchased
	}
	if want := map[string]int{"awp": 1, "fire": 1, "assaultsuit": 1}; len(got) != len(want) ||
		got["awp"] != 1 || got["fire"] != 1 || got["assaultsuit"] != 1 {
		t.Fatalf("purchased %v, want %v", got, want)
	}
}
