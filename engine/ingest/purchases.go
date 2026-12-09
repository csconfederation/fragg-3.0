package ingest

import (
	dem "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
)

// buys derives each player's net purchases per round from the pawn's cumulative match table (Core-planning#788, rule
// B′, validated against money spent on the corpus): the end table minus a baseline taken at the first frame after
// RoundStart, re-taken after a restart or restore signal (a MatchZy restore reloads the cumulative counts) until the
// round ends.
type buys struct {
	gs        *dem.GameState
	seq       int // RoundStarts seen
	ended     bool
	rebase    bool
	base      map[uint64]buySnap
	freeze    map[uint64]buySnap
	pawnFirst map[pawnKey]int // the round a player's pawn was first sampled in
}

type buySnap struct {
	pawn  int // entity ID, -1 without a pawn
	table map[common.EquipmentType]int
}

type pawnKey struct {
	steam uint64
	pawn  int
}

func newBuys(gs *dem.GameState) *buys {
	return &buys{gs: gs, base: map[uint64]buySnap{}, freeze: map[uint64]buySnap{}, pawnFirst: map[pawnKey]int{}}
}

// rebaseOn are the game events after which the baseline is re-taken.
var rebaseOn = map[string]bool{"begin_new_match": true, "cs_pre_restart": true, "announce_phase_end": true,
	"round_announce_warmup": true}

func (b *buys) roundStart() {
	b.seq++
	b.ended, b.rebase = false, true
	clear(b.base)
	clear(b.freeze)
	b.sample(true)
}

func (b *buys) gameEvent(name string) {
	if rebaseOn[name] {
		b.rebase = true
	}
}

func (b *buys) frameDone() {
	if !b.rebase || b.seq == 0 || b.ended {
		return
	}
	b.rebase = false
	for steam, s := range b.sample(false) { // as validated: the baseline doesn't mark pawns seen
		b.base[steam] = s
	}
}

func (b *buys) freezeEnd() {
	if b.seq == 0 {
		return
	}
	for steam, s := range b.sample(true) {
		b.freeze[steam] = s
	}
}

// roundEnd returns each player's net purchases this round by equipment type, nil before the first RoundStart.
func (b *buys) roundEnd() map[uint64]map[int]int {
	if b.seq == 0 {
		return nil
	}
	b.ended = true
	ends := b.sample(true)
	for steam := range b.base {
		if _, ok := ends[steam]; !ok {
			ends[steam] = buySnap{pawn: -1} // disconnected: its buys up to freeze end still count
		}
	}
	out := map[uint64]map[int]int{}
	for steam, end := range ends {
		if net := b.net(steam, end); len(net) > 0 {
			out[steam] = net
		}
	}
	return out
}

func (b *buys) net(steam uint64, end buySnap) map[int]int {
	net := map[int]int{}
	add := func(from, to map[common.EquipmentType]int) {
		for eq, n := range to {
			if d := n - from[eq]; d > 0 {
				net[int(eq)] += d
			}
		}
	}
	base, ok := b.base[steam]
	switch {
	case !ok:
		// Joined after the baseline: the end table counts from empty only if its pawn is new this round; an older pawn
		// carries its whole match history.
		if b.pawnFirst[pawnKey{steam, end.pawn}] == b.seq {
			add(nil, end.table)
		}
	case base.pawn != end.pawn:
		// A reconnect: the new pawn's table starts empty. The old pawn is gone at the disconnect, so its last read is
		// freeze end (buys after freeze end, before the disconnect, are lost).
		if fr, ok := b.freeze[steam]; ok && fr.pawn == base.pawn {
			add(base.table, fr.table)
		}
		add(nil, end.table)
	default:
		add(base.table, end.table)
	}
	return net
}

// sample reads every human T and CT player's table; mark records when each pawn was first seen.
func (b *buys) sample(mark bool) map[uint64]buySnap {
	out := map[uint64]buySnap{}
	for _, pl := range b.gs.Participants().All() {
		if pl == nil || pl.Entity() == nil || pl.IsUnknown() || pl.IsBot() || pl.SteamID64() == 0 {
			continue
		}
		if t := pl.Team(); t != common.TeamTerrorists && t != common.TeamCounterTerrorists {
			continue
		}
		s := buySnap{pawn: -1}
		if pawn := pl.PlayerPawnEntity(); pawn != nil {
			s = buySnap{pawn: pawn.ID(), table: pl.Purchases()}
		}
		k := pawnKey{pl.SteamID64(), s.pawn}
		if _, ok := b.pawnFirst[k]; mark && !ok {
			b.pawnFirst[k] = b.seq
		}
		out[pl.SteamID64()] = s
	}
	return out
}
