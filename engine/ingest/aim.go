package ingest

import (
	"math"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	dem "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	common "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/cs"
	st "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/sendtables"
)

// aim fills each shot's Aim from its shooter's settled state at the end of the shot's frame (Core-planning#776).
type aim struct {
	p         *dem.Parser
	protocol  int // the demo's network protocol; from 14089 the pawn networks m_vecVelocity
	shots     []pendingShot
	pawns     map[*st.Entity]struct{}
	positions map[*st.Entity]position // before 14089: each live pawn's position at the previous frame end
	unscoped  map[*st.Entity]int      // the tick each pawn's m_bIsScoped last turned false
}

type pendingShot struct {
	aim     *fact.Aim
	shooter *common.Player
}

type position struct {
	tick   int
	x, y   float64
	interp any // m_ubInterpolationFrame; a teleport or respawn changes it
}

func newAim(p *dem.Parser) *aim {
	return &aim{p: p, pawns: map[*st.Entity]struct{}{}, positions: map[*st.Entity]position{},
		unscoped: map[*st.Entity]int{}}
}

// track registers the pawn handlers; call it once the data tables are parsed.
func (a *aim) track() {
	class := a.p.ServerClasses().FindByName("CCSPlayerPawn")
	if class == nil {
		return
	}
	class.OnEntityCreated(func(e *st.Entity) {
		a.pawns[e] = struct{}{}
		e.OnDestroy(func() {
			delete(a.pawns, e)
			delete(a.positions, e)
			delete(a.unscoped, e)
		})
		if scoped := e.Property("m_bIsScoped"); scoped != nil {
			scoped.OnUpdate(func(v st.PropertyValue) {
				if on, _ := v.Any.(bool); !on {
					a.unscoped[e] = a.p.GameState().IngameTick()
				}
			})
		}
	})
}

// networkProtocolAnimGraph2 is demoinfocs' internal NetworkProtocolAnimGraph2: the first patch that networks pawn
// velocity.
const networkProtocolAnimGraph2 = 14089

func (a *aim) networked() bool { return a.protocol >= networkProtocolAnimGraph2 }

// frameDone fills the frame's shots' Aim, then records positions for the next frame.
func (a *aim) frameDone() {
	tick := a.p.GameState().IngameTick()
	for _, s := range a.shots {
		if pawn := s.shooter.PlayerPawnEntity(); pawn != nil {
			a.sample(s.aim, pawn, tick)
		}
	}
	a.shots = a.shots[:0]
	if !a.networked() {
		for pawn := range a.pawns {
			if alive(pawn) {
				pos := pawn.Position()
				a.positions[pawn] = position{tick, pos.X, pos.Y, prop(pawn, "m_ubInterpolationFrame")}
			} else {
				delete(a.positions, pawn)
			}
		}
	}
}

func (a *aim) sample(r *fact.Aim, pawn *st.Entity, tick int) {
	r.Sampled = true
	if inAir := airborne(pawn); inAir != nil {
		r.Airborne = *inAir
	}
	if flags, ok := prop(pawn, "m_fFlags").(uint64); ok {
		r.Ducking = common.PlayerFlags(flags).Ducking()
	}
	scoped, _ := prop(pawn, "m_bIsScoped").(bool)
	if at, ok := a.unscoped[pawn]; ok && at == tick {
		scoped = true
	}
	r.Scoped = scoped
	if a.networked() {
		x, okX := prop(pawn, "m_vecVelocity.m_vecX").(float32)
		y, okY := prop(pawn, "m_vecVelocity.m_vecY").(float32)
		if okX && okY {
			r.Speed, r.SpeedOK = math.Hypot(float64(x), float64(y)), true
		}
		return
	}
	// Our own position delta from the previous frame end: same pawn and interpolation frame, alive at both ends, time
	// elapsed.
	if last, ok := a.positions[pawn]; ok && last.tick < tick && alive(pawn) &&
		last.interp == prop(pawn, "m_ubInterpolationFrame") {
		if rate := a.p.TickRate(); rate > 0 {
			pos := pawn.Position()
			dt := float64(tick-last.tick) / rate
			r.Speed, r.SpeedOK = math.Hypot(pos.X-last.x, pos.Y-last.y)/dt, true
		}
	}
}

func alive(pawn *st.Entity) bool {
	switch state := prop(pawn, "m_lifeState").(type) {
	case uint64:
		return state == 0
	case uint32:
		return state == 0
	case int32:
		return state == 0
	default:
		return true
	}
}
