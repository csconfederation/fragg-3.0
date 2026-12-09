package extended

import (
	"cmp"
	"strings"
)

// weapons is keyed by demoinfocs equipment type values (as fact.Kill.Weapon carries them); weapons_test.go checks the
// keys against demoinfocs so the engine stays free of parser types.
var weapons = map[int]string{
	1:   "hkp2000",       // EqP2000
	2:   "glock",         // EqGlock
	3:   "p250",          // EqP250
	4:   "deagle",        // EqDeagle
	5:   "fiveseven",     // EqFiveSeven
	6:   "elite",         // EqDualBerettas
	7:   "tec9",          // EqTec9
	8:   "cz75a",         // EqCZ
	9:   "usp_silencer",  // EqUSP
	10:  "revolver",      // EqRevolver
	101: "mp7",           // EqMP7
	102: "mp9",           // EqMP9
	103: "bizon",         // EqBizon
	104: "mac10",         // EqMac10
	105: "ump45",         // EqUMP
	106: "p90",           // EqP90
	107: "mp5sd",         // EqMP5
	201: "sawedoff",      // EqSawedOff
	202: "nova",          // EqNova
	203: "mag7",          // EqSwag7
	204: "xm1014",        // EqXM1014
	205: "m249",          // EqM249
	206: "negev",         // EqNegev
	301: "galilar",       // EqGalil
	302: "famas",         // EqFamas
	303: "ak47",          // EqAK47
	304: "m4a4",          // EqM4A4
	305: "m4a1_silencer", // EqM4A1
	306: "ssg08",         // EqSSG08
	307: "sg556",         // EqSG553
	308: "aug",           // EqAUG
	309: "awp",           // EqAWP
	310: "scar20",        // EqScar20
	311: "g3sg1",         // EqG3SG1
	401: "taser",         // EqZeus
	402: "kevlar",        // EqKevlar
	403: "assaultsuit",   // EqHelmet: kevlar + helmet, or the helmet upgrade
	404: "bomb",          // EqBomb
	405: "knife",         // EqKnife
	406: "defuser",       // EqDefuseKit
	407: "world",         // EqWorld
	414: "fists",         // EqFists
	415: "breachcharge",  // EqBreachCharge
	501: "decoy",         // EqDecoy
	502: "fire",          // EqMolotov
	503: "fire",          // EqIncendiary
	504: "flashbang",     // EqFlash
	505: "smokegrenade",  // EqSmoke
	506: "hegrenade",     // EqHE
}

var weaponTokens = func() map[string]string {
	tokens := make(map[string]string, len(weapons))
	for _, name := range weapons {
		tokens[name] = name
	}
	for token, name := range map[string]string{
		"inferno": "fire", "molotov": "fire", "incgrenade": "fire", "incendiarygrenade": "fire",
		"incendiary": "fire", "molotovgrenade": "fire",
		"trigger_hurt": "world", "worldspawn": "world",
		"c4": "bomb", "galil": "galilar", "m4a1": "m4a4",
		"m4a1_silencer_off": "m4a1_silencer", "usp": "usp_silencer", "usp_silencer_off": "usp_silencer",
		"knife_t": "knife", "bayonet": "knife",
	} {
		tokens[token] = tokens[name]
	}
	return tokens
}()

// resolve names a weapon: fire and map damage from the raw token (a fire grenade's equipment may be a guess or missing),
// else the equipment, else the token, else "unknown".
func resolve(equipment *int, raw string) string {
	token := weaponTokens[strings.TrimPrefix(raw, "weapon_")]
	if token == "fire" || token == "world" {
		return token
	}
	if equipment != nil {
		if name, ok := weapons[*equipment]; ok {
			return name
		}
	}
	return cmp.Or(token, "unknown")
}

// gun is a firearm's timing and movement values (seconds; game units per second). Source: CS2 scripts/weapons.vdata
// (m_flCycleTime, m_flRecoveryTimeStand/Crouch, m_flMaxSpeed, m_bIsFullAuto), equal in every build SteamDB tracked from
// 2023-12-14 to 2026-10-22 and in CS:GO's final items_game.txt, so one table serves both engines (Core-planning#776).
// auto (spray) is m_bIsFullAuto except the R8 Revolver and XM1014, which the game marks full-auto but nobody sprays.
type gun struct {
	cycle, recoverStand, recoverCrouch float64
	maxSpeed, maxSpeedScoped           float64
	auto                               bool
}

var guns = map[string]gun{
	"ak47":          {0.1, 0.368, 0.305257, 215, 215, true},
	"aug":           {0.1, 0.429727, 0.30552, 220, 150, true},
	"awp":           {1.455, 0.34539, 0.24671, 200, 100, false},
	"bizon":         {0.08, 0.331572, 0.236837, 240, 240, true},
	"cz75a":         {0.1, 0.2425, 0.2275, 240, 240, true},
	"deagle":        {0.225, 0.8112, 0.449927, 230, 230, false},
	"elite":         {0.12, 0.524989, 0.437491, 240, 240, false},
	"famas":         {0.09, 0.25, 0.12, 220, 220, true},
	"fiveseven":     {0.15, 0.2, 0.2, 240, 240, false},
	"g3sg1":         {0.25, 0.544331, 0.388808, 215, 120, true},
	"galilar":       {0.09, 0.3, 0.15, 215, 215, true},
	"glock":         {0.15, 0.2, 0.2, 240, 240, false},
	"hkp2000":       {0.17, 0.349532, 0.291277, 240, 240, false},
	"m249":          {0.08, 0.828931, 0.592093, 195, 195, true},
	"m4a1_silencer": {0.1, 0.338941, 0.2421, 225, 225, true},
	"m4a4":          {0.09, 0.338941, 0.2421, 225, 225, true},
	"mac10":         {0.075, 0.399729, 0.285521, 240, 240, true},
	"mag7":          {0.85, 0.399729, 0.285521, 225, 225, false},
	"mp5sd":         {0.08, 0.437491, 0.312494, 235, 220, true},
	"mp7":           {0.08, 0.437491, 0.312494, 220, 220, true},
	"mp9":           {0.07, 0.25789, 0.184207, 240, 240, true},
	"negev":         {0.075, 0.3, 0.25, 150, 150, true},
	"nova":          {0.88, 0.460517, 0.328941, 220, 220, false},
	"p250":          {0.15, 0.345388, 0.287823, 240, 240, false},
	"p90":           {0.07, 0.372098, 0.265784, 230, 230, true},
	"revolver":      {0.5, 0.9, 0.7, 180, 220, false},
	"sawedoff":      {0.85, 0.460517, 0.328941, 210, 210, false},
	"scar20":        {0.25, 0.544331, 0.388808, 215, 120, true},
	"sg556":         {0.11, 0.452886, 0.379204, 210, 150, true},
	"ssg08":         {1.25, 0.142096, 0.055783, 230, 230, false},
	"tec9":          {0.12, 0.391, 0.315, 240, 240, false},
	"ump45":         {0.09, 0.349993, 0.249995, 230, 230, true},
	"usp_silencer":  {0.17, 0.349532, 0.291277, 240, 240, false},
	"xm1014":        {0.35, 0.506569, 0.361835, 215, 215, false},
}
