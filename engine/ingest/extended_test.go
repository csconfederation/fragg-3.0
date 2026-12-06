package ingest

import "testing"

func TestChickenTypes(t *testing.T) {
	for name, want := range map[string]bool{"chicken": true, "CChicken": true, "prop_physics_multiplayer": false, "": false} {
		if got := isChicken(name); got != want {
			t.Errorf("isChicken(%q) = %t, want %t", name, got, want)
		}
	}
}
