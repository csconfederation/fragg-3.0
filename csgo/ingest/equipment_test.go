package ingest

import (
	"testing"

	v4 "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	v6 "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/common"
)

func TestEquipmentTypesAgree(t *testing.T) {
	for _, tt := range []struct {
		name string
		v4   v4.EquipmentType
		v6   v6.EquipmentType
	}{
		{"EqUnknown", v4.EqUnknown, v6.EqUnknown},
		{"EqP2000", v4.EqP2000, v6.EqP2000},
		{"EqGlock", v4.EqGlock, v6.EqGlock},
		{"EqP250", v4.EqP250, v6.EqP250},
		{"EqDeagle", v4.EqDeagle, v6.EqDeagle},
		{"EqFiveSeven", v4.EqFiveSeven, v6.EqFiveSeven},
		{"EqDualBerettas", v4.EqDualBerettas, v6.EqDualBerettas},
		{"EqTec9", v4.EqTec9, v6.EqTec9},
		{"EqCZ", v4.EqCZ, v6.EqCZ},
		{"EqUSP", v4.EqUSP, v6.EqUSP},
		{"EqRevolver", v4.EqRevolver, v6.EqRevolver},
		{"EqMP7", v4.EqMP7, v6.EqMP7},
		{"EqMP9", v4.EqMP9, v6.EqMP9},
		{"EqBizon", v4.EqBizon, v6.EqBizon},
		{"EqMac10", v4.EqMac10, v6.EqMac10},
		{"EqUMP", v4.EqUMP, v6.EqUMP},
		{"EqP90", v4.EqP90, v6.EqP90},
		{"EqMP5", v4.EqMP5, v6.EqMP5},
		{"EqSawedOff", v4.EqSawedOff, v6.EqSawedOff},
		{"EqNova", v4.EqNova, v6.EqNova},
		{"EqMag7", v4.EqMag7, v6.EqMag7},
		{"EqSwag7", v4.EqSwag7, v6.EqSwag7},
		{"EqXM1014", v4.EqXM1014, v6.EqXM1014},
		{"EqM249", v4.EqM249, v6.EqM249},
		{"EqNegev", v4.EqNegev, v6.EqNegev},
		{"EqGalil", v4.EqGalil, v6.EqGalil},
		{"EqFamas", v4.EqFamas, v6.EqFamas},
		{"EqAK47", v4.EqAK47, v6.EqAK47},
		{"EqM4A4", v4.EqM4A4, v6.EqM4A4},
		{"EqM4A1", v4.EqM4A1, v6.EqM4A1},
		{"EqScout", v4.EqScout, v6.EqScout},
		{"EqSSG08", v4.EqSSG08, v6.EqSSG08},
		{"EqSG556", v4.EqSG556, v6.EqSG556},
		{"EqSG553", v4.EqSG553, v6.EqSG553},
		{"EqAUG", v4.EqAUG, v6.EqAUG},
		{"EqAWP", v4.EqAWP, v6.EqAWP},
		{"EqScar20", v4.EqScar20, v6.EqScar20},
		{"EqG3SG1", v4.EqG3SG1, v6.EqG3SG1},
		{"EqZeus", v4.EqZeus, v6.EqZeus},
		{"EqKevlar", v4.EqKevlar, v6.EqKevlar},
		{"EqHelmet", v4.EqHelmet, v6.EqHelmet},
		{"EqBomb", v4.EqBomb, v6.EqBomb},
		{"EqKnife", v4.EqKnife, v6.EqKnife},
		{"EqDefuseKit", v4.EqDefuseKit, v6.EqDefuseKit},
		{"EqWorld", v4.EqWorld, v6.EqWorld},
		{"EqZoneRepulsor", v4.EqZoneRepulsor, v6.EqZoneRepulsor},
		{"EqShield", v4.EqShield, v6.EqShield},
		{"EqHeavyAssaultSuit", v4.EqHeavyAssaultSuit, v6.EqHeavyAssaultSuit},
		{"EqNightVision", v4.EqNightVision, v6.EqNightVision},
		{"EqHealthShot", v4.EqHealthShot, v6.EqHealthShot},
		{"EqTacticalAwarenessGrenade", v4.EqTacticalAwarenessGrenade, v6.EqTacticalAwarenessGrenade},
		{"EqFists", v4.EqFists, v6.EqFists},
		{"EqBreachCharge", v4.EqBreachCharge, v6.EqBreachCharge},
		{"EqTablet", v4.EqTablet, v6.EqTablet},
		{"EqAxe", v4.EqAxe, v6.EqAxe},
		{"EqHammer", v4.EqHammer, v6.EqHammer},
		{"EqWrench", v4.EqWrench, v6.EqWrench},
		{"EqSnowball", v4.EqSnowball, v6.EqSnowball},
		{"EqBumpMine", v4.EqBumpMine, v6.EqBumpMine},
		{"EqDecoy", v4.EqDecoy, v6.EqDecoy},
		{"EqMolotov", v4.EqMolotov, v6.EqMolotov},
		{"EqIncendiary", v4.EqIncendiary, v6.EqIncendiary},
		{"EqFlash", v4.EqFlash, v6.EqFlash},
		{"EqSmoke", v4.EqSmoke, v6.EqSmoke},
		{"EqHE", v4.EqHE, v6.EqHE},
	} {
		if int(tt.v4) != int(tt.v6) {
			t.Errorf("%s: v4 = %d, v6 = %d", tt.name, int(tt.v4), int(tt.v6))
		}
	}
}
