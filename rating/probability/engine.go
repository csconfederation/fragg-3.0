package probability

import (
	"math"

	"github.com/csconfederation/fragg-3.0/engine/fact"
)

// Engine calculates win probabilities based on game state.
type Engine struct {
	tables *ProbabilityTables
}

// NewEngine creates a new probability engine with the given tables.
func NewEngine(tables *ProbabilityTables) *Engine {
	return &Engine{tables: tables}
}

// NewDefaultEngine creates a probability engine with default tables.
func NewDefaultEngine() *Engine {
	return NewEngine(DefaultTables())
}

// GetWinProbability returns the probability that the specified side wins the round: 1 or 0 once
// decided, else the measured table's value for the state's Situation, moved by the map's logit offset.
func (e *Engine) GetWinProbability(state *RoundState, side fact.Side) float64 {
	// Decided rounds skip the table and adjustments, which could otherwise put the state after the
	// last kill below the state before it: a defuse or the last T dying without a plant is a CT win;
	// the last CT dying is a T win. Ts all dead with the bomb planted is the defuse race, not decided.
	decided, tWins := false, false
	switch {
	case state.BombDefused, state.TAlive == 0 && !state.BombPlanted:
		decided = true
	case state.CTAlive == 0:
		decided, tWins = true, true
	}
	if decided {
		if tWins == (side == fact.SideT) {
			return 1.0
		}
		return 0.0
	}

	tWinProb := e.tables.Situations[state.Situation()]
	if off, ok := e.tables.MapOffsets[state.Map]; ok {
		tWinProb = 1 / (1 + math.Exp(-(math.Log(tWinProb/(1-tWinProb)) + off)))
	}
	if side == fact.SideT {
		return tWinProb
	}
	return 1.0 - tWinProb
}

// GetDuelWinRate returns the probability that the attacker wins a duel.
func (e *Engine) GetDuelWinRate(attackerEquip, victimEquip float64) float64 {
	attackerCat := CategorizeEquipment(attackerEquip)
	victimCat := CategorizeEquipment(victimEquip)

	return e.tables.GetDuelWinRate(attackerCat, victimCat)
}

// CalculateBombPlantSwing calculates the probability swing from a bomb plant.
func (e *Engine) CalculateBombPlantSwing(stateBefore *RoundState) float64 {
	stateAfter := stateBefore.Clone()
	stateAfter.SetBombPlanted()

	probBefore := e.GetWinProbability(stateBefore, fact.SideT)
	probAfter := e.GetWinProbability(stateAfter, fact.SideT)

	return probAfter - probBefore
}

// CalculateBombDefuseSwing calculates the probability swing from a bomb defuse.
func (e *Engine) CalculateBombDefuseSwing(stateBefore *RoundState) float64 {
	stateAfter := stateBefore.Clone()
	stateAfter.SetBombDefused()

	probBefore := e.GetWinProbability(stateBefore, fact.SideCT)
	probAfter := e.GetWinProbability(stateAfter, fact.SideCT)

	return probAfter - probBefore
}
