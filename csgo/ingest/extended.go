package ingest

import (
	"math"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/constants"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
	st "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/sendtables"
)

func isChicken(otherType string) bool {
	return otherType == "chicken" || otherType == "CChicken"
}

func observeKill(f *fact.Kill, e events.Kill) {
	if e.Killer != nil && e.Killer.Entity != nil {
		ent := e.Killer.Entity
		f.KillerPos = observedPosition(ent, &f.Killer.Pos)
		f.KillerEquip = intProp(ent, "m_unCurrentEquipmentValue")
		f.KillerHP = intProp(ent, "m_iHealth")
		f.KillerAirborne = airborne(ent)
		if value, ok := ent.PropertyValue("m_bIsScoped"); ok {
			scoped := value.BoolVal()
			f.KillerScoped = &scoped
		}
		if value, ok := ent.PropertyValue("m_fFlags"); ok {
			ducking := common.PlayerFlags(value.Int()).Ducking()
			f.KillerDucking = &ducking
		}
	}
	if e.Victim != nil && e.Victim.Entity != nil {
		ent := e.Victim.Entity
		f.VictimPos = observedPosition(ent, &f.Victim.Pos)
		f.VictimEquip = intProp(ent, "m_unCurrentEquipmentValue")
		f.VictimAirborne = airborne(ent)
		if _, ok := ent.PropertyValue("m_flFlashDuration"); ok {
			remaining := e.Victim.FlashDurationTimeRemaining().Seconds()
			f.VictimBlindRemaining = &remaining
		}
		planting := e.Victim.IsPlanting
		f.VictimPlanting = &planting
		if value, ok := ent.PropertyValue("m_bIsDefusing"); ok {
			defusing := value.BoolVal()
			f.VictimDefusing = &defusing
		}
	}
}

func observedPosition(ent st.Entity, pos *[3]float64) *[3]float64 {
	if *pos == [3]float64{} {
		// v4 selects the local or nonlocal coordinate pair based on the recorder's slot.
		known := false
		for _, prefix := range []string{"cslocaldata.", "csnonlocaldata."} {
			_, xy := ent.PropertyValue(prefix + "m_vecOrigin")
			_, z := ent.PropertyValue(prefix + "m_vecOrigin[2]")
			known = known || xy && z
		}
		if !known {
			return nil
		}
	}
	for _, v := range pos {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil
		}
	}
	return pos
}

func airborne(ent st.Entity) *bool {
	if ground, ok := ent.PropertyValue("m_hGroundEntity"); ok {
		inAir := ground.Int() == constants.InvalidEntityHandle
		return &inAir
	}
	return nil
}

func intProp(ent st.Entity, name string) *int {
	if value, ok := ent.PropertyValue(name); ok {
		n := value.Int()
		return &n
	}
	return nil
}
