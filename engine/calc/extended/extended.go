// Package extended calculates the v3 kill and per-weapon rows from selected rounds.
package extended

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/engine/row"
)

type Kill struct {
	RoundNum             int         `json:"roundNum"`
	Ordinal              int         `json:"ordinal"`
	Tick                 int         `json:"tick"`
	Killer               *string     `json:"killer"`
	Victim               *string     `json:"victim"`
	Assister             *string     `json:"assister"`
	KillerIsBot          bool        `json:"killerIsBot"`
	VictimIsBot          bool        `json:"victimIsBot"`
	KillerUserID         *int        `json:"killerUserId"`
	VictimUserID         *int        `json:"victimUserId"`
	KillerSide           *int        `json:"killerSide"`
	VictimSide           *int        `json:"victimSide"`
	Weapon               string      `json:"weapon"`
	WeaponRaw            string      `json:"weaponRaw"`
	Headshot             bool        `json:"headshot"`
	ThroughSmoke         bool        `json:"throughSmoke"`
	NoScope              bool        `json:"noScope"`
	KillerBlind          bool        `json:"killerBlind"`
	Penetrated           int         `json:"penetrated"`
	Distance             float64     `json:"distance"`
	KillerAirborne       *bool       `json:"killerAirborne"`
	VictimAirborne       *bool       `json:"victimAirborne"`
	KillerScoped         *bool       `json:"killerScoped"`
	KillerDucking        *bool       `json:"killerDucking"`
	KillerHP             *int        `json:"killerHP"`
	KillerEquip          *int        `json:"killerEquip"`
	VictimEquip          *int        `json:"victimEquip"`
	VictimBlindRemaining *float64    `json:"victimBlindRemaining"`
	FlashAssister        *string     `json:"flashAssister"`
	TAliveBefore         int         `json:"tAliveBefore"`
	CTAliveBefore        int         `json:"ctAliveBefore"`
	AfterPlant           bool        `json:"afterPlant"`
	VictimPlanting       *bool       `json:"victimPlanting"`
	VictimDefusing       *bool       `json:"victimDefusing"`
	KillerPos            *[3]float64 `json:"killerPos"`
	VictimPos            *[3]float64 `json:"victimPos"`
	Enemy                bool        `json:"enemy"`
	VictimCounted        bool        `json:"victimCounted"`
	AssistCounted        bool        `json:"assistCounted"`
	Opening              bool        `json:"opening"`
	Traded               bool        `json:"traded"`
	IsTradeKill          bool        `json:"isTradeKill"`
}

type Weapon struct {
	SteamID       string `json:"steamID"`
	Side          int    `json:"side"`
	Weapon        string `json:"weapon"`
	Shots         int    `json:"shots"`
	DamageEvents  int    `json:"damageEvents"`
	Damage        int    `json:"damage"`
	Kills         int    `json:"kills"`
	HeadshotKills int    `json:"headshotKills"`
	// v4 aim counters (Core-planning#776). Hits count enemy firearm Hurts by hit group; the others count shots.
	HitShots      int `json:"hitShots"`
	HeadHits      int `json:"headHits"`
	NeckHits      int `json:"neckHits"`
	ChestHits     int `json:"chestHits"`
	StomachHits   int `json:"stomachHits"`
	LeftArmHits   int `json:"leftArmHits"`
	RightArmHits  int `json:"rightArmHits"`
	LeftLegHits   int `json:"leftLegHits"`
	RightLegHits  int `json:"rightLegHits"`
	OtherHits     int `json:"otherHits"`
	FirstShots    int `json:"firstShots"`
	FirstShotHits int `json:"firstShotHits"`
	SprayShots    int `json:"sprayShots"`
	SprayHitShots int `json:"sprayHitShots"`
	CSShots       int `json:"csShots"`
	CSGoodShots   int `json:"csGoodShots"`
	// Purchased counts net buys (v5, Core-planning#788); a bought but unused item has a row with only this set.
	Purchased int `json:"purchased"`
}

type OtherKill struct {
	RoundNum int     `json:"roundNum"`
	Ordinal  int     `json:"ordinal"`
	Tick     int     `json:"tick"`
	Killer   *string `json:"killer"`
	Weapon   *string `json:"weapon"`
	Type     string  `json:"type"`
}

// shotKey is a shot's tick, attacker and weapon: the join between shots and enemy hits.
type shotKey struct {
	tick   int
	actor  uint64
	weapon string
}

// shot is a firearm shot in a round. live is before the round was decided.
type shot struct {
	key       shotKey
	w         *Weapon
	gun       gun
	live, hit bool
	aim       *fact.Aim
}

type weaponKey struct {
	steam uint64
	side  int
	name  string
}

type Stats struct {
	Kills      []Kill
	OtherKills []OtherKill
	weapons    map[weaponKey]*Weapon
}

func New() *Stats {
	return &Stats{Kills: []Kill{}, OtherKills: []OtherKill{}, weapons: map[weaponKey]*Weapon{}}
}

func (s *Stats) Weapons() []Weapon {
	keys := slices.SortedFunc(maps.Keys(s.weapons), func(a, b weaponKey) int {
		return cmp.Or(cmp.Compare(a.steam, b.steam), cmp.Compare(a.side, b.side), cmp.Compare(a.name, b.name))
	})
	out := make([]Weapon, 0, len(keys))
	for _, k := range keys {
		out = append(out, *s.weapons[k])
	}
	return out
}

func (s *Stats) weapon(p *fact.Player, name string, r *row.Round) *Weapon {
	if p == nil || r.Players[p.Steam64] == nil {
		return nil
	}
	member := r.Players[p.Steam64]
	k := weaponKey{p.Steam64, member.Side, name}
	w := s.weapons[k]
	if w == nil {
		w = &Weapon{SteamID: member.SteamID, Side: k.side, Weapon: k.name}
		s.weapons[k] = w
	}
	return w
}

// Round appends one selected round, in match order. Dispatch ordinals are zero-based.
func (s *Stats) Round(r *round.Round, rows *row.Round) {
	deaths := map[int]int{}
	planted := false
	var shots []shot
	hits, fired := map[shotKey]bool{}, map[shotKey]int{}
	var bought map[uint64]map[int]int
	for ordinal, e := range r.Events[:r.Commit] {
		if e.Dropped {
			continue
		}
		planted = planted || e.After.Phase == round.PostPlant
		switch f := e.Fact.(type) {
		case fact.RoundEnd:
			if e.Win {
				bought = f.Purchases // cumulative since the round's start: the last win's counts
			}
		case fact.Kill:
			k := makeKill(r.Num, ordinal, planted, e.Context, f, rows)
			if k.Enemy {
				// Enemy implies both actors have round rows, so w is set; the guard keeps that invariant local.
				if w := s.weapon(f.Killer, k.Weapon, rows); w != nil {
					w.Kills++
					if k.Headshot {
						w.HeadshotKills++
					}
				}
				deaths[ordinal] = len(s.Kills)
			}
			for _, death := range e.Avenged {
				if idx, ok := deaths[death.Ordinal]; ok {
					s.Kills[idx].Traded = true
				}
			}
			s.Kills = append(s.Kills, k)
		case fact.ChickenDeath:
			c := OtherKill{RoundNum: r.Num, Ordinal: ordinal, Tick: f.Tick, Killer: steamID(f.Killer), Type: "chicken"}
			if f.Weapon != nil {
				name := resolve(f.Weapon, "")
				c.Weapon = &name
			}
			s.OtherKills = append(s.OtherKills, c)
		case fact.Hurt:
			if !e.Dealt {
				continue
			}
			name := resolve(f.Weapon, f.WeaponRaw)
			if w := s.weapon(f.Attacker, name, rows); w != nil {
				w.Damage += f.HealthDamageTaken
				w.DamageEvents++
				if _, firearm := guns[name]; firearm && f.HealthDamageTaken > 0 {
					w.hit(f.HitGroup)
					hits[shotKey{f.Tick, round.Actor(f.Attacker), name}] = true
				}
			}
		case fact.WeaponFire:
			name := resolve(&f.Weapon, "")
			w := s.weapon(f.Shooter, name, rows)
			if w == nil {
				continue
			}
			w.Shots++
			if g, firearm := guns[name]; firearm {
				k := shotKey{f.Tick, round.Actor(f.Shooter), name}
				fired[k]++
				aim := f.Aim
				if aim != nil && !aim.Sampled {
					aim = nil
				}
				shots = append(shots, shot{key: k, w: w, gun: g, live: e.Before.Phase != round.Decided, aim: aim})
			}
		}
	}
	for i := range shots {
		// A hit joins the one shot of its tick, attacker and weapon; a shot hitting several enemies counts once.
		shots[i].hit = fired[shots[i].key] == 1 && hits[shots[i].key]
	}
	aimShots(shots, r.Rules.TickRate)
	for steam, items := range bought {
		for eq, n := range items {
			if w := s.weapon(&fact.Player{Steam64: steam}, resolve(&eq, ""), rows); w != nil {
				w.Purchased += n
			}
		}
	}
}

func makeKill(n, ordinal int, planted bool, c round.Context, f fact.Kill, r *row.Round) Kill {
	k := Kill{RoundNum: n, Ordinal: ordinal, Tick: f.Tick, Killer: steamID(f.Killer),
		Victim: steamID(f.Victim), Assister: steamID(f.Assister), Weapon: resolve(f.Weapon, f.WeaponRaw), WeaponRaw: f.WeaponRaw,
		Headshot: f.Headshot, ThroughSmoke: f.ThroughSmoke, NoScope: f.NoScope, KillerBlind: f.KillerBlind,
		Penetrated: f.Penetrated, Distance: f.Distance, KillerAirborne: f.KillerAirborne, VictimAirborne: f.VictimAirborne,
		KillerScoped: f.KillerScoped, KillerDucking: f.KillerDucking, KillerHP: f.KillerHP,
		KillerEquip: f.KillerEquip, VictimEquip: f.VictimEquip, VictimBlindRemaining: f.VictimBlindRemaining,
		TAliveBefore: c.Before.TAlive, CTAliveBefore: c.Before.CTAlive, AfterPlant: planted,
		VictimPlanting: f.VictimPlanting, VictimDefusing: f.VictimDefusing, KillerPos: f.KillerPos, VictimPos: f.VictimPos,
		Enemy: c.Enemy, VictimCounted: c.Victim, AssistCounted: c.Assist,
		Opening: c.Enemy && c.Before.Opening, IsTradeKill: len(c.Avenged) > 0}
	if f.Killer != nil {
		k.KillerIsBot, k.KillerUserID, k.KillerSide = f.Killer.IsBot, &f.Killer.UserID, side(f.Killer, r)
	}
	if f.Victim != nil {
		k.VictimIsBot, k.VictimUserID, k.VictimSide = f.Victim.IsBot, &f.Victim.UserID, side(f.Victim, r)
	}
	if c.FlashAssisted {
		id := strconv.FormatUint(c.FlashAssister, 10)
		k.FlashAssister = &id
	}
	return k
}

func steamID(p *fact.Player) *string {
	if p == nil {
		return nil
	}
	id := strconv.FormatUint(p.Steam64, 10)
	return &id
}

func side(p *fact.Player, r *row.Round) *int {
	if member := r.Players[p.Steam64]; member != nil {
		return &member.Side
	}
	if p.Side == fact.SideT || p.Side == fact.SideCT {
		value := int(p.Side)
		return &value
	}
	return nil
}

// hit counts an enemy firearm hit by the game's hit group.
func (w *Weapon) hit(group int) {
	switch group {
	case 1:
		w.HeadHits++
	case 2:
		w.ChestHits++
	case 3:
		w.StomachHits++
	case 4:
		w.LeftArmHits++
	case 5:
		w.RightArmHits++
	case 6:
		w.LeftLegHits++
	case 7:
		w.RightLegHits++
	case 8:
		w.NeckHits++
	default:
		w.OtherHits++
	}
}

// aimShots counts a round's shots, in order (Core-planning#776). Hit shots count every committed shot; first shots,
// sprays and counter-strafes only live ones. Times are per player, in ticks at rate.
func aimShots(shots []shot, rate int) {
	ticks := func(seconds float64) float64 { return seconds * float64(rate) }
	last := map[uint64]int{}
	runs := map[uint64][]shot{}
	for _, sh := range shots {
		w, g, a := sh.w, sh.gun, sh.aim
		if sh.hit {
			w.HitShots++
		}
		if !sh.live {
			continue
		}
		actor := sh.key.actor
		prev, seen := last[actor]
		last[actor] = sh.key.tick
		gap := float64(sh.key.tick - prev)
		// A burst starts once the weapon has recovered; one that can't fire before recovering (AWP) has no bursts.
		recovery := g.recoverStand
		if a != nil && a.Ducking {
			recovery = g.recoverCrouch
		}
		if g.cycle < g.recoverStand && (!seen || gap >= ticks(recovery)) {
			w.FirstShots++
			if sh.hit {
				w.FirstShotHits++
			}
		}
		if a != nil && a.SpeedOK && !a.Airborne && !a.Ducking {
			w.CSShots++
			limit := g.maxSpeed
			if a.Scoped {
				limit = g.maxSpeedScoped
			}
			if a.Speed < 0.34*limit {
				w.CSGoodShots++
			}
		}
		// A run is one weapon's shots; switching weapons or a gap over 1.5 cycle times ends it.
		run := runs[actor]
		if len(run) > 0 && (run[0].key.weapon != sh.key.weapon || gap > ticks(1.5*g.cycle)) {
			spray(run)
			run = run[:0]
		}
		if g.auto {
			run = append(run, sh)
		}
		runs[actor] = run
	}
	for _, run := range runs {
		spray(run)
	}
}

// spray counts a run of a full-auto weapon's shots, each within 1.5 cycle times of the last, when it has 3 or more.
func spray(run []shot) {
	if len(run) < 3 {
		return
	}
	for _, sh := range run {
		sh.w.SprayShots++
		if sh.hit {
			sh.w.SprayHitShots++
		}
	}
}
