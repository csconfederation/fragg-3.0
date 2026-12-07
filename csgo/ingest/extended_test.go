package ingest

import (
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/constants"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
	st "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/sendtables"
)

type props struct {
	st.Entity
	values map[string]int
}

func (p props) PropertyValue(name string) (st.PropertyValue, bool) {
	value, ok := p.values[name]
	return st.PropertyValue{IntVal: value}, ok
}

func TestObserveKill(t *testing.T) {
	ent := props{values: map[string]int{
		"m_iHealth": 0, "m_hGroundEntity": constants.InvalidEntityHandle, "m_bIsScoped": 0, "m_fFlags": 1 << 1,
	}}
	f := fact.Kill{Killer: &fact.Player{}, Victim: &fact.Player{}}
	observeKill(&f, events.Kill{Killer: &common.Player{Entity: ent}, Victim: &common.Player{Entity: props{}}})

	if f.KillerHP == nil || *f.KillerHP != 0 || f.KillerAirborne == nil || !*f.KillerAirborne ||
		f.KillerScoped == nil || *f.KillerScoped || f.KillerDucking == nil || !*f.KillerDucking {
		t.Errorf("wrong observed killer properties: %+v", f)
	}
	if f.KillerEquip != nil || f.KillerPos != nil || f.VictimEquip != nil || f.VictimPos != nil ||
		f.VictimAirborne != nil || f.VictimBlindRemaining != nil || f.VictimDefusing != nil {
		t.Errorf("filled missing properties: %+v", f)
	}
}
