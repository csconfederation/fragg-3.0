package swing

import (
	"maps"
	"slices"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	ratingswing "github.com/csconfederation/fragg-3.0/rating/swing"
)

func (s *state) creditClockDrift(tick int, alive map[uint64]bool) {
	if !s.clockActive {
		return
	}
	s.t.advanceClock(tick)
	current := s.t.roundState
	// Hold the read's state fixed except for the clock.
	rewound := *current
	rewound.TimeRemaining = s.previousClock
	s.previousClock = current.TimeRemaining
	delta := s.t.engine.GetWinProbability(current, fact.SideT) -
		s.t.engine.GetWinProbability(&rewound, fact.SideT)
	if delta == 0 {
		return
	}

	var ts, cts []uint64
	for _, id := range slices.Sorted(maps.Keys(alive)) {
		if m := s.rows[id]; m != nil {
			switch m.side {
			case fact.SideT:
				ts = append(ts, id)
			case fact.SideCT:
				cts = append(cts, id)
			}
		}
	}
	if len(ts) == 0 && s.planter != 0 {
		ts = append(ts, s.planter)
	}
	if len(ts) == 0 || len(cts) == 0 {
		return
	}

	event := ratingswing.SwingLedgerEvent{
		RawDelta:      delta,
		NegativePool:  max(delta, -delta),
		PositiveAlloc: splitClockDrift(ts, fact.SideT, delta),
		NegativeAlloc: splitClockDrift(cts, fact.SideCT, -delta),
	}
	if delta < 0 {
		event.PositiveAlloc, event.NegativeAlloc = event.NegativeAlloc, event.PositiveAlloc
	}
	s.t.ledger.RecordEvent(event)
	s.applyLedger(event.PositiveAlloc)
	s.applyLedger(event.NegativeAlloc)
}

func splitClockDrift(ids []uint64, side fact.Side, delta float64) []ratingswing.PlayerSwingAllocation {
	allocs := make([]ratingswing.PlayerSwingAllocation, 0, len(ids))
	for _, id := range ids {
		allocs = append(allocs, ratingswing.PlayerSwingAllocation{
			SteamID: id, Side: side, Amount: delta / float64(len(ids)), Reason: ratingswing.SwingReasonPostPlantClock,
		})
	}
	return allocs
}
