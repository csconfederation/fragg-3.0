package ingest

import (
	"maps"
	"testing"

	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
)

func TestBuysNet(t *testing.T) {
	awp, ak, kevlar := common.EqAWP, common.EqAK47, common.EqKevlar
	tab := func(kv ...any) map[common.EquipmentType]int {
		m := map[common.EquipmentType]int{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(common.EquipmentType)] = kv[i+1].(int)
		}
		return m
	}
	for _, test := range []struct {
		name         string
		base, freeze *buySnap
		firstSeq     int
		end          buySnap
		want         map[int]int
	}{
		{name: "delta, refund clamped", base: &buySnap{1, tab(awp, 2, ak, 1)}, end: buySnap{1, tab(awp, 3, ak, 0, kevlar, 1)},
			want: map[int]int{int(awp): 1, int(kevlar): 1}},
		{name: "reconnect: old pawn to freeze end plus new pawn", base: &buySnap{1, tab(awp, 2)},
			freeze: &buySnap{1, tab(awp, 3)}, end: buySnap{7, tab(ak, 1)}, want: map[int]int{int(awp): 1, int(ak): 1}},
		{name: "reconnect without freeze read", base: &buySnap{1, tab(awp, 2)}, end: buySnap{7, tab(ak, 1)},
			want: map[int]int{int(ak): 1}},
		{name: "late join, new pawn", firstSeq: 4, end: buySnap{7, tab(ak, 1)}, want: map[int]int{int(ak): 1}},
		{name: "late join, old pawn", firstSeq: 3, end: buySnap{7, tab(ak, 9)}, want: map[int]int{}},
	} {
		b := &buys{seq: 4, base: map[uint64]buySnap{}, freeze: map[uint64]buySnap{}, pawnFirst: map[pawnKey]int{}}
		if test.base != nil {
			b.base[5] = *test.base
		}
		if test.freeze != nil {
			b.freeze[5] = *test.freeze
		}
		b.pawnFirst[pawnKey{5, test.end.pawn}] = test.firstSeq
		if got := b.net(5, test.end); !maps.Equal(got, test.want) {
			t.Errorf("%s: %v, want %v", test.name, got, test.want)
		}
	}
}

// A player gone by round end counts their buys to freeze end, whether they had a baseline or reconnected after it.
func TestBuysDisconnectedBeforeRoundEnd(t *testing.T) {
	awp, ak := common.EqAWP, common.EqAK47
	b := &buys{seq: 4, base: map[uint64]buySnap{5: {1, map[common.EquipmentType]int{awp: 2}}},
		freeze:    map[uint64]buySnap{5: {1, map[common.EquipmentType]int{awp: 3}}, 6: {7, map[common.EquipmentType]int{ak: 1}}},
		pawnFirst: map[pawnKey]int{{6, 7}: 4}}
	got := map[uint64]map[int]int{}
	for steam, fr := range b.freeze {
		got[steam] = b.net(steam, fr)
	}
	if !maps.Equal(got[5], map[int]int{int(awp): 1}) || !maps.Equal(got[6], map[int]int{int(ak): 1}) {
		t.Fatalf("%v", got)
	}
}
