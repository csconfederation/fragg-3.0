package main

import (
	"reflect"
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/rating/probability"
)

func secs(s float64) *float64 { return &s }

// Ts 1, 2 against CTs 3, 4.
//   - Round 1: a 4 s Frame sample, then CT 3 kills T 2, T 1 plants, CT 4 kills T 1, CT 3 defuses.
//   - Round 2: T 1 plants, T 2 kills CT 4, the blast kills CT 3.
//   - Round 3: T 1 plants and the blast kills CT 3; CT 4 survives it, so swing's residual reads the
//     planted table. A Frame after the Win (decided) is no row.
//
// CT 3 picks up gear after the open (4000 to 4700), which the reads see from the events' Alive.
func TestReads(t *testing.T) {
	ak, bomb := fact.EqAWP, fact.EqBomb
	roster := match.Roster{T: []int{0, 1}, CT: []int{2, 3}}
	members := map[uint64]match.Member{1: {Steam64: 1, Side: fact.SideT}, 2: {Steam64: 2, Side: fact.SideT},
		3: {Steam64: 3, Side: fact.SideCT}, 4: {Steam64: 4, Side: fact.SideCT}}
	p := func(id uint64, side fact.Side, equip int, alive bool) fact.Player {
		return fact.Player{Steam64: id, Side: side, EquipValue: equip, Alive: alive}
	}
	snap := func(tick int, alive ...bool) fact.Snapshot {
		return fact.Snapshot{Tick: tick, Players: []fact.Player{p(1, fact.SideT, 3000, alive[0]),
			p(2, fact.SideT, 2000, alive[1]), p(3, fact.SideCT, 4700, alive[2]), p(4, fact.SideCT, 5000, alive[3])}}
	}
	t1, t2 := p(1, fact.SideT, 3000, true), p(2, fact.SideT, 2000, true)
	c3, c4 := p(3, fact.SideCT, 4700, true), p(4, fact.SideCT, 5000, true)
	st := func(ta, cta int, ph round.Phase) round.State { return round.State{TAlive: ta, CTAlive: cta, Phase: ph} }
	ev := func(f fact.Fact, before, after round.State, alive ...fact.Player) round.Event {
		return round.Event{Event: match.Event{Fact: f, Live: true, Roster: roster},
			Context: round.Context{Before: before, After: after, Alive: alive}}
	}
	kill := func(tick int, k, v *fact.Player, w *int, before, after round.State, alive ...fact.Player) round.Event {
		e := ev(fact.Kill{Snapshot: fact.Snapshot{Tick: tick}, Killer: k, Victim: v, Weapon: w}, before, after, alive...)
		e.Expected, e.Victim, e.Killer, e.Enemy = true, true, k != nil, k != nil
		return e
	}
	frame := func(tick int, before round.State, alive ...fact.Player) round.Event {
		e := ev(fact.Frame{Tick: tick}, before, before, alive...)
		e.Sample = &fact.Snapshot{Tick: tick}
		return e
	}
	end := func(tick int, winner fact.Side, reason int, s fact.Snapshot) round.Event {
		s.Tick = tick
		e := ev(fact.RoundEnd{Snapshot: s, Winner: winner, Reason: reason}, round.State{}, round.State{})
		e.Win, e.Winner = true, "x"
		return e
	}
	open := func(tick int) fact.Snapshot {
		s := snap(tick, true, true, true, true)
		s.Players[2].EquipValue = 4000
		return s
	}

	r1 := &round.Round{Num: 1, InitT: 2, InitCT: 2, FreezeEnd: true, Open: open(1000), Roster: roster, OpenMembers: members,
		Events: []round.Event{
			frame(1320, st(2, 2, round.PrePlant), t1, t2, c3, c4),
			kill(1640, &c3, &t2, &ak, st(2, 2, round.PrePlant), st(1, 2, round.PrePlant), t1, c3, c4),
			ev(fact.BombPlanted{Snapshot: fact.Snapshot{Tick: 2280}, Player: &t1}, st(1, 2, round.PrePlant), st(1, 2, round.PostPlant), t1, c3, c4),
			kill(2920, &c4, &t1, &ak, st(1, 2, round.PostPlant), st(0, 2, round.PostPlant), c3, c4),
			ev(fact.BombDefused{Snapshot: fact.Snapshot{Tick: 3560}, Player: &c3}, st(0, 2, round.PostPlant), st(0, 2, round.Decided), c3, c4),
			end(3560, fact.SideCT, 7, snap(0, false, false, true, true)),
		}, Wins: []int{6}, Commit: 6}
	r2 := &round.Round{Num: 2, InitT: 2, InitCT: 2, FreezeEnd: true, Open: open(10000), Roster: roster, OpenMembers: members,
		Events: []round.Event{
			ev(fact.BombPlanted{Snapshot: fact.Snapshot{Tick: 11280}, Player: &t1}, st(2, 2, round.PrePlant), st(2, 2, round.PostPlant), t1, t2, c3, c4),
			kill(11920, &t2, &c4, &ak, st(2, 2, round.PostPlant), st(2, 1, round.PostPlant), t1, t2, c3),
			kill(13840, nil, &c3, &bomb, st(2, 1, round.PostPlant), st(2, 0, round.PostPlant), t1, t2),
			ev(fact.BombExplode{Snapshot: fact.Snapshot{Tick: 13840}}, st(2, 0, round.PostPlant), st(2, 0, round.Decided)),
			end(13840, fact.SideT, fact.ReasonTargetBombed, snap(0, true, true, false, false)),
		}, Wins: []int{5}, Commit: 5}

	// The wave's bomb kill can follow the RoundEnd; the Win takes effect after it.
	r3 := &round.Round{Num: 3, InitT: 2, InitCT: 2, FreezeEnd: true, Open: open(20000), Roster: roster, OpenMembers: members,
		Events: []round.Event{
			ev(fact.BombPlanted{Snapshot: fact.Snapshot{Tick: 21280}, Player: &t1}, st(2, 2, round.PrePlant), st(2, 2, round.PostPlant), t1, t2, c3, c4),
			ev(fact.BombExplode{Snapshot: fact.Snapshot{Tick: 23840}}, st(2, 2, round.PostPlant), st(2, 2, round.Decided)),
			end(23840, fact.SideT, fact.ReasonTargetBombed, snap(0, true, true, false, true)),
			kill(23840, nil, &c3, &bomb, st(2, 2, round.Decided), st(2, 1, round.Decided), t1, t2, c4),
			frame(24100, st(2, 1, round.Decided), t1, t2, c4),
		}, Wins: []int{4}, Commit: 5}

	c := &collector{data: probability.NewDataCollector(), committed: map[*match.Round]commit{}}
	for i, r := range []*round.Round{r1, r2, r3} {
		r.Key = &match.Round{Num: i + 1}
		if err := c.Round(r); err != nil {
			t.Fatal(err)
		}
	}
	row := func(n int, kind string, tick int, sec float64, plant *float64, ta, cta, te, cte, winner, reason, winTick int) read {
		return read{Round: n, FreezeEnd: true, Kind: kind, Tick: tick, Sec: sec, SecPlant: plant, TAlive: ta, CTAlive: cta,
			TEquip: te, CTEquip: cte, Winner: winner, Reason: reason, WinTick: winTick}
	}
	want1 := func(kind string, tick int, sec float64, plant *float64, ta, cta, te, cte int) read {
		return row(1, kind, tick, sec, plant, ta, cta, te, cte, 3, 7, 3560)
	}
	defused := func(r read) read { r.Defused = true; return r }
	want3 := func(kind string, tick int, sec float64, plant *float64, ta, cta, te, cte int) read {
		return row(3, kind, tick, sec, plant, ta, cta, te, cte, 2, fact.ReasonTargetBombed, 23840)
	}
	want2 := func(kind string, tick int, sec float64, plant *float64, ta, cta, te, cte int) read {
		return row(2, kind, tick, sec, plant, ta, cta, te, cte, 2, fact.ReasonTargetBombed, 13840)
	}
	for _, tc := range []struct {
		r    *round.Round
		want []read
	}{
		{r1, []read{
			want1(readOpen, 1000, 0, nil, 2, 2, 5000, 9000),
			want1(readSample, 1320, 5, nil, 2, 2, 5000, 9700),
			want1(readKillBefore, 1640, 10, nil, 2, 2, 5000, 9700),
			want1(readKillAfter, 1640, 10, nil, 1, 2, 3000, 9700),
			want1(readPlantBefore, 2280, 20, nil, 1, 2, 3000, 9700),
			want1(readPlantAfter, 2280, 20, secs(0), 1, 2, 3000, 9700),
			want1(readKillBefore, 2920, 30, secs(10), 1, 2, 3000, 9700),
			want1(readKillAfter, 2920, 30, secs(10), 0, 2, 0, 9700),
			want1(readDefuseBefore, 3560, 40, secs(20), 0, 2, 0, 9700),
			defused(want1(readWin, 3560, 40, secs(20), 0, 2, 0, 9700)),
		}},
		{r2, []read{
			want2(readOpen, 10000, 0, nil, 2, 2, 5000, 9000),
			want2(readPlantBefore, 11280, 20, nil, 2, 2, 5000, 9700),
			want2(readPlantAfter, 11280, 20, secs(0), 2, 2, 5000, 9700),
			want2(readKillBefore, 11920, 30, secs(10), 2, 2, 5000, 9700),
			want2(readKillAfter, 11920, 30, secs(10), 2, 1, 5000, 4700),
			want2(readExplode, 13840, 60, secs(40), 2, 1, 5000, 4700),
			want2(readWin, 13840, 60, secs(40), 2, 0, 5000, 0),
		}},
		{r3, []read{
			want3(readOpen, 20000, 0, nil, 2, 2, 5000, 9000),
			want3(readPlantBefore, 21280, 20, nil, 2, 2, 5000, 9700),
			want3(readPlantAfter, 21280, 20, secs(0), 2, 2, 5000, 9700),
			want3(readExplode, 23840, 60, secs(40), 2, 2, 5000, 9700),
			want3(readWin, 23840, 60, secs(40), 2, 1, 5000, 5000),
		}},
	} {
		// PT depends on the table (the grader checks it against its own fit): 1 or 0 once decided
		// (a side eliminated, or a defuse), else strictly between.
		got := c.committed[tc.r.Key].reads
		for i, g := range got {
			want := -1.0
			switch {
			case g.Defused, g.TAlive == 0 && g.SecPlant == nil:
				want = 0
			case g.CTAlive == 0:
				want = 1
			}
			if (want >= 0 && g.PT != want) || (want < 0 && (g.PT <= 0 || g.PT >= 1)) {
				t.Errorf("round %d read %d (%s): pT %v", tc.r.Num, i, g.Kind, g.PT)
			}
			got[i].PT = 0
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("round %d reads:", tc.r.Num)
			for i := range max(len(got), len(tc.want)) {
				var g, w read
				if i < len(got) {
					g = got[i]
				}
				if i < len(tc.want) {
					w = tc.want[i]
				}
				if !reflect.DeepEqual(g, w) {
					t.Errorf("  %d: got %+v plant %v, want %+v plant %v", i, g, deref(g.SecPlant), w, deref(w.SecPlant))
				}
			}
		}
	}
}

func deref(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}
