package ingest

import (
	"math"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	st "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/sendtables"
)

// aim fills each shot's Aim from its shooter's settled state at the end of the shot's frame (Core-planning#776).
type aim struct {
	p        dem.Parser
	shots    []pendingShot
	unscoped map[st.Entity]int // the tick each player's m_bIsScoped last turned false
}

type pendingShot struct {
	aim     *fact.Aim
	shooter *common.Player
}

func newAim(p dem.Parser) *aim { return &aim{p: p, unscoped: map[st.Entity]int{}} }

// track registers the player handlers; call it once the data tables are parsed.
func (a *aim) track() {
	class := a.p.ServerClasses().FindByName("CCSPlayer")
	if class == nil {
		return
	}
	class.OnEntityCreated(func(e st.Entity) {
		e.OnDestroy(func() { delete(a.unscoped, e) })
		if scoped := e.Property("m_bIsScoped"); scoped != nil {
			scoped.OnUpdate(func(v st.PropertyValue) {
				if !v.BoolVal() {
					a.unscoped[e] = a.p.GameState().IngameTick()
				}
			})
		}
	})
}

// frameDone fills the frame's shots' Aim.
func (a *aim) frameDone() {
	tick := a.p.GameState().IngameTick()
	for _, s := range a.shots {
		if s.shooter != nil && s.shooter.Entity != nil {
			a.sample(s.aim, s.shooter.Entity, tick)
		}
	}
	a.shots = a.shots[:0]
}

func (a *aim) sample(r *fact.Aim, ent st.Entity, tick int) {
	r.Sampled = true
	if inAir := airborne(ent); inAir != nil {
		r.Airborne = *inAir
	}
	if flags, ok := ent.PropertyValue("m_fFlags"); ok {
		r.Ducking = common.PlayerFlags(flags.Int()).Ducking()
	}
	if scoped, ok := ent.PropertyValue("m_bIsScoped"); ok {
		r.Scoped = scoped.BoolVal()
	}
	if at, ok := a.unscoped[ent]; ok && at == tick {
		r.Scoped = true
	}
	// GOTV demos network every player's velocity; Velocity() panics where it doesn't.
	x, okX := ent.PropertyValue("localdata.m_vecVelocity[0]")
	y, okY := ent.PropertyValue("localdata.m_vecVelocity[1]")
	if okX && okY {
		r.Speed, r.SpeedOK = math.Hypot(float64(x.Float()), float64(y.Float())), true
	}
}
