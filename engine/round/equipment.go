package round

import "github.com/csconfederation/fragg-3.0/engine/fact"

// AliveTotals counts the given alive players and sums their equipment by side.
func AliveTotals(players []fact.Player) (t, ct, tEquip, ctEquip int) {
	for _, p := range players {
		switch p.Side {
		case fact.SideT:
			t, tEquip = t+1, tEquip+p.EquipValue
		case fact.SideCT:
			ct, ctEquip = ct+1, ctEquip+p.EquipValue
		}
	}
	return t, ct, tEquip, ctEquip
}

// AliveEquipment gives the equipment totals of the context's alive players.
func (c Context) AliveEquipment() (t, ct int) {
	_, _, t, ct = AliveTotals(c.Alive)
	return t, ct
}

// KillEquipment gives the totals before and after a counted death.
// The context's alive players are from after the death, so the victim's equipment goes back on.
func (c Context) KillEquipment(victim fact.Player) (beforeT, beforeCT, afterT, afterCT int) {
	afterT, afterCT = c.AliveEquipment()
	beforeT, beforeCT = afterT, afterCT
	if victim.Side == fact.SideT {
		beforeT += victim.EquipValue
	} else {
		beforeCT += victim.EquipValue
	}
	return
}
