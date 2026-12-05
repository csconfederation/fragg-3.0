package probability

// DefaultTables returns probability tables measured on CSC demos. The win-probability table is
// situation_data.go (Core-planning#760). The duel rates are from 6,388 S18-S21 league (BO1/BO3,
// playoffs) and Combine maps, 986,908 kills (engine/cmd/probtables; Core-planning#305).
func DefaultTables() *ProbabilityTables {
	tables := NewProbabilityTables()

	tables.Situations, tables.MapOffsets = situationTable, mapOffset

	// === DUEL WIN RATES ===
	// Format: "attacker_vs_defender" (e.g., "rifle_vs_pistol")
	// Values represent attacker win probability from empirical data

	// Starter Pistol attacking
	tables.DuelWinRates["starter_pistol_vs_starter_pistol"] = 0.500  // mirror
	tables.DuelWinRates["starter_pistol_vs_upgraded_pistol"] = 0.519 // 8985 / 17301
	tables.DuelWinRates["starter_pistol_vs_smg"] = 0.265             // 5580 / 21051
	tables.DuelWinRates["starter_pistol_vs_rifle"] = 0.245           // 9409 / 38344
	tables.DuelWinRates["starter_pistol_vs_awp"] = 0.262             // 14954 / 57185

	// Upgraded Pistol attacking
	tables.DuelWinRates["upgraded_pistol_vs_starter_pistol"] = 0.481  // 8316 / 17301
	tables.DuelWinRates["upgraded_pistol_vs_upgraded_pistol"] = 0.500 // mirror
	tables.DuelWinRates["upgraded_pistol_vs_smg"] = 0.365             // 1958 / 5368
	tables.DuelWinRates["upgraded_pistol_vs_rifle"] = 0.358           // 5720 / 15986
	tables.DuelWinRates["upgraded_pistol_vs_awp"] = 0.341             // 17909 / 52498

	// SMG attacking
	tables.DuelWinRates["smg_vs_starter_pistol"] = 0.735  // 15471 / 21051
	tables.DuelWinRates["smg_vs_upgraded_pistol"] = 0.635 // 3410 / 5368
	tables.DuelWinRates["smg_vs_smg"] = 0.500             // mirror
	tables.DuelWinRates["smg_vs_rifle"] = 0.431           // 18813 / 43653
	tables.DuelWinRates["smg_vs_awp"] = 0.398             // 34803 / 87518

	// Rifle attacking
	tables.DuelWinRates["rifle_vs_starter_pistol"] = 0.755  // 28935 / 38344
	tables.DuelWinRates["rifle_vs_upgraded_pistol"] = 0.642 // 10266 / 15986
	tables.DuelWinRates["rifle_vs_smg"] = 0.569             // 24840 / 43653
	tables.DuelWinRates["rifle_vs_rifle"] = 0.500           // mirror
	tables.DuelWinRates["rifle_vs_awp"] = 0.463             // 120685 / 260788

	// AWP/Full Buy attacking
	tables.DuelWinRates["awp_vs_starter_pistol"] = 0.738  // 42231 / 57185
	tables.DuelWinRates["awp_vs_upgraded_pistol"] = 0.659 // 34589 / 52498
	tables.DuelWinRates["awp_vs_smg"] = 0.602             // 52715 / 87518
	tables.DuelWinRates["awp_vs_rifle"] = 0.537           // 140103 / 260788
	tables.DuelWinRates["awp_vs_awp"] = 0.500             // mirror

	return tables
}
