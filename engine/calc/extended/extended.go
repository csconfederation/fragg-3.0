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
}

type OtherKill struct {
	RoundNum int     `json:"roundNum"`
	Ordinal  int     `json:"ordinal"`
	Tick     int     `json:"tick"`
	Killer   *string `json:"killer"`
	Weapon   *string `json:"weapon"`
	Type     string  `json:"type"`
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
	for ordinal, e := range r.Events[:r.Commit] {
		if e.Dropped {
			continue
		}
		planted = planted || e.After.Phase == round.PostPlant
		switch f := e.Fact.(type) {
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
			if e.Dealt {
				if w := s.weapon(f.Attacker, resolve(f.Weapon, f.WeaponRaw), rows); w != nil {
					w.Damage += f.HealthDamageTaken
					w.DamageEvents++
				}
			}
		case fact.WeaponFire:
			if w := s.weapon(f.Shooter, resolve(&f.Weapon, ""), rows); w != nil {
				w.Shots++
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
