package probability

import (
	"fmt"
)

// ProbabilityTables holds all empirically-derived probability data.
type ProbabilityTables struct {
	// Situations is P(T wins) for every non-decided Situation (situation_data.go).
	Situations map[Situation]float64

	// MapOffsets is each map's logit offset on Situations; a map without one reads the table as is.
	MapOffsets map[string]float64

	// DuelWinRates maps economy matchup keys to attacker win probability.
	// Key format: "attacker_vs_defender" (e.g., "awp_vs_pistol", "rifle_vs_smg")
	DuelWinRates map[string]float64
}

// NewProbabilityTables creates a new ProbabilityTables with empty maps.
func NewProbabilityTables() *ProbabilityTables {
	return &ProbabilityTables{
		Situations:   make(map[Situation]float64),
		MapOffsets:   make(map[string]float64),
		DuelWinRates: make(map[string]float64),
	}
}

// GetDuelWinRate returns the probability that the attacker wins a duel.
func (t *ProbabilityTables) GetDuelWinRate(attackerEcon, defenderEcon EconomyCategory) float64 {
	key := fmt.Sprintf("%s_vs_%s", attackerEcon.String(), defenderEcon.String())

	if rate, ok := t.DuelWinRates[key]; ok {
		return rate
	}

	// Fallback: calculate based on economy difference
	return t.calculateFallbackDuelRate(attackerEcon, defenderEcon)
}

// calculateFallbackDuelRate provides a reasonable estimate for duel outcomes.
func (t *ProbabilityTables) calculateFallbackDuelRate(attackerEcon, defenderEcon EconomyCategory) float64 {
	diff := int(attackerEcon) - int(defenderEcon)

	// Each economy tier is worth ~7-8% advantage
	adjustment := float64(diff) * 0.07

	return clamp(0.50+adjustment, 0.20, 0.80)
}

// clamp restricts a value to the range [min, max].
func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
