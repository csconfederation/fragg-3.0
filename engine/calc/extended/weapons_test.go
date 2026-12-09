package extended

import (
	"testing"

	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
)

func TestWeaponKeysMatchDemoinfocs(t *testing.T) {
	for eq, want := range map[common.EquipmentType]string{
		common.EqP2000:        "hkp2000",
		common.EqGlock:        "glock",
		common.EqP250:         "p250",
		common.EqDeagle:       "deagle",
		common.EqFiveSeven:    "fiveseven",
		common.EqDualBerettas: "elite",
		common.EqTec9:         "tec9",
		common.EqCZ:           "cz75a",
		common.EqUSP:          "usp_silencer",
		common.EqRevolver:     "revolver",
		common.EqMP7:          "mp7",
		common.EqMP9:          "mp9",
		common.EqBizon:        "bizon",
		common.EqMac10:        "mac10",
		common.EqUMP:          "ump45",
		common.EqP90:          "p90",
		common.EqMP5:          "mp5sd",
		common.EqSawedOff:     "sawedoff",
		common.EqNova:         "nova",
		common.EqSwag7:        "mag7",
		common.EqXM1014:       "xm1014",
		common.EqM249:         "m249",
		common.EqNegev:        "negev",
		common.EqGalil:        "galilar",
		common.EqFamas:        "famas",
		common.EqAK47:         "ak47",
		common.EqM4A4:         "m4a4",
		common.EqM4A1:         "m4a1_silencer",
		common.EqSSG08:        "ssg08",
		common.EqSG553:        "sg556",
		common.EqAUG:          "aug",
		common.EqAWP:          "awp",
		common.EqScar20:       "scar20",
		common.EqG3SG1:        "g3sg1",
		common.EqZeus:         "taser",
		common.EqKevlar:       "kevlar",
		common.EqHelmet:       "assaultsuit",
		common.EqDefuseKit:    "defuser",
		common.EqBomb:         "bomb",
		common.EqKnife:        "knife",
		common.EqWorld:        "world",
		common.EqFists:        "fists",
		common.EqBreachCharge: "breachcharge",
		common.EqDecoy:        "decoy",
		common.EqMolotov:      "fire",
		common.EqIncendiary:   "fire",
		common.EqFlash:        "flashbang",
		common.EqSmoke:        "smokegrenade",
		common.EqHE:           "hegrenade",
	} {
		if name, ok := weapons[int(eq)]; !ok || name != want {
			t.Errorf("%v (%d) maps to %q, want %q", eq, int(eq), name, want)
		}
	}
}

// Every firearm (pistols, SMGs, heavy, rifles: equipment classes 1–3) has timings, and only firearms do.
func TestGunsAreTheFirearms(t *testing.T) {
	firearms := map[string]bool{}
	for eq, name := range weapons {
		if eq < 400 {
			firearms[name] = true
		}
	}
	for name := range guns {
		if !firearms[name] {
			t.Errorf("guns has %q, not a firearm", name)
		}
	}
	for name := range firearms {
		if _, ok := guns[name]; !ok {
			t.Errorf("firearm %q has no timings", name)
		}
	}
}
