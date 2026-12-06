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
	404: "bomb",          // EqBomb
	405: "knife",         // EqKnife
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
