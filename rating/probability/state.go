package probability

import "github.com/csconfederation/fragg-3.0/engine/fact"

// EconomyCategory represents equipment value tiers for probability calculations.
type EconomyCategory int

const (
	EcoStarterPistol  EconomyCategory = iota // $0-1000 (Glock, USP, no armor)
	EcoUpgradedPistol                        // $1000-2000 (Deagle, P250 + armor)
	EcoSMG                                   // $2000-3500 (SMGs, shotguns)
	EcoRifle                                 // $3500-4750 (AK, M4, etc.)
	EcoAWP                                   // $4750+ (AWP loadout)
)

// String returns the string representation of an EconomyCategory.
func (e EconomyCategory) String() string {
	switch e {
	case EcoStarterPistol:
		return "starter_pistol"
	case EcoUpgradedPistol:
		return "upgraded_pistol"
	case EcoSMG:
		return "smg"
	case EcoRifle:
		return "rifle"
	case EcoAWP:
		return "awp"
	default:
		return "unknown"
	}
}

// CategorizeEquipment converts an equipment value to an EconomyCategory.
func CategorizeEquipment(equipValue float64) EconomyCategory {
	switch {
	case equipValue >= 4750:
		return EcoAWP
	case equipValue >= 3500:
		return EcoRifle
	case equipValue >= 2000:
		return EcoSMG
	case equipValue >= 1000:
		return EcoUpgradedPistol
	default:
		return EcoStarterPistol
	}
}

// RoundState represents the current state of a round for probability calculations.
type RoundState struct {
	TAlive        int     // Number of terrorists alive (Situation() clamps to 0-5)
	CTAlive       int     // Number of CTs alive (Situation() clamps to 0-5)
	BombPlanted   bool    // Whether the bomb has been planted
	BombDefused   bool    // Whether the bomb has been defused
	TimeRemaining float64 // Seconds left on the round clock, or on the bomb clock once planted
	TEquip        int     // Equipment value of the Ts alive, summed
	CTEquip       int     // Equipment value of the CTs alive, summed
	Map           string  // Map name (de_dust2, de_inferno, etc.)
}

// NewRoundState creates a new RoundState with initial values.
func NewRoundState(tAlive, ctAlive int, mapName string) *RoundState {
	return &RoundState{
		TAlive:        tAlive,
		CTAlive:       ctAlive,
		BombPlanted:   false,
		BombDefused:   false,
		TimeRemaining: RoundTimeSeconds,
		Map:           mapName,
	}
}

// Clone creates a deep copy of the RoundState.
func (s *RoundState) Clone() *RoundState {
	return &RoundState{
		TAlive:        s.TAlive,
		CTAlive:       s.CTAlive,
		BombPlanted:   s.BombPlanted,
		BombDefused:   s.BombDefused,
		TimeRemaining: s.TimeRemaining,
		TEquip:        s.TEquip,
		CTEquip:       s.CTEquip,
		Map:           s.Map,
	}
}

// RecordDeath removes a player of side, and their equipment value, from the state.
func (s *RoundState) RecordDeath(side fact.Side, equip int) {
	if side == fact.SideT {
		s.TAlive = max(s.TAlive-1, 0)
		s.TEquip = max(s.TEquip-equip, 0)
	} else if side == fact.SideCT {
		s.CTAlive = max(s.CTAlive-1, 0)
		s.CTEquip = max(s.CTEquip-equip, 0)
	}
}

// The round clock from the open, and the C4 fuse: from the plant, TimeRemaining is the bomb clock.
const (
	RoundTimeSeconds = 115.0
	BombTimerSeconds = 40.0
)

// SetBombPlanted marks the bomb as planted and starts the bomb clock. Keeping the round clock
// valued a late plant as if the bomb had seconds left (Core-planning#760).
func (s *RoundState) SetBombPlanted() {
	s.BombPlanted = true
	s.TimeRemaining = BombTimerSeconds
}

// SetBombDefused marks the bomb as defused.
func (s *RoundState) SetBombDefused() {
	s.BombDefused = true
}

// SetTimeRemaining sets seconds remaining on the round/bomb clock.
func (s *RoundState) SetTimeRemaining(seconds float64) {
	if seconds < 0 {
		seconds = 0
	}
	s.TimeRemaining = seconds
}
