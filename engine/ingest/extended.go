package ingest

import (
	"math"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
	st "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/sendtables"
)

func isChicken(otherType string) bool {
	return otherType == "chicken" || otherType == "CChicken"
}

func observeKill(f *fact.Kill, e events.Kill) {
	if pawn := observedPawn(e.Killer); pawn != nil {
		f.KillerPos = observedPosition(pawn, &f.Killer.Pos)
		f.KillerEquip = intProp(pawn, "m_unCurrentEquipmentValue")
		f.KillerHP = intProp(pawn, "m_iHealth")
		f.KillerAirborne = airborne(pawn)
		if scoped, ok := prop(pawn, "m_bIsScoped").(bool); ok {
			f.KillerScoped = &scoped
		}
		if flags, ok := prop(pawn, "m_fFlags").(uint64); ok {
			ducking := common.PlayerFlags(flags).Ducking()
			f.KillerDucking = &ducking
		}
	}
	if pawn := observedPawn(e.Victim); pawn != nil {
		f.VictimPos = observedPosition(pawn, &f.Victim.Pos)
		f.VictimEquip = intProp(pawn, "m_unCurrentEquipmentValue")
		f.VictimAirborne = airborne(pawn)
		remaining := e.Victim.FlashDurationTimeRemaining().Seconds()
		f.VictimBlindRemaining = &remaining
		planting, defusing := e.Victim.IsPlanting(), e.Victim.IsDefusing()
		f.VictimPlanting, f.VictimDefusing = &planting, &defusing
	}
}

func observedPawn(p *common.Player) *st.Entity {
	if p != nil {
		if pawn := p.PlayerPawnEntity(); pawn != nil && pawn.InPVS() {
			return pawn
		}
	}
	return nil
}

func observedPosition(pawn *st.Entity, pos *[3]float64) *[3]float64 {
	if *pos == [3]float64{} {
		// Demoinfocs returns the zero vector for a missing coordinate in a POV demo.
		for _, field := range []string{"m_cellX", "m_cellY", "m_cellZ", "m_vecX", "m_vecY", "m_vecZ"} {
			if prop(pawn, "CBodyComponent."+field) == nil {
				return nil
			}
		}
	}
	for _, v := range pos {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil
		}
	}
	return pos
}

// invalidEntityHandle is demoinfocs' internal InvalidEntityHandleSource2 (24 handle bits, all set).
const invalidEntityHandle = 1<<24 - 1

func airborne(pawn *st.Entity) *bool {
	if ground, ok := prop(pawn, "m_hGroundEntity").(uint64); ok {
		inAir := ground == invalidEntityHandle
		return &inAir
	}
	return nil
}

func intProp(pawn *st.Entity, name string) *int {
	switch value := prop(pawn, name).(type) {
	case uint64:
		n := int(value)
		return &n
	case int32:
		n := int(value)
		return &n
	default:
		return nil
	}
}

func prop(entity *st.Entity, name string) any {
	if entity == nil {
		return nil
	}
	value, _ := entity.PropertyValue(name)
	return value.Any
}
