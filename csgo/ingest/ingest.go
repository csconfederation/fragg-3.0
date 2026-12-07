// Package ingest turns a CS:GO demo into engine facts.
package ingest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/csconfederation/fragg-3.0/engine/fact"

	dem "github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/events"
	"github.com/markus-wa/demoinfocs-golang/v4/pkg/demoinfocs/msg"
)

var Rules = fact.Rules{MR: 15, TickRate: 128}

// Run emits facts in dispatch order. The returned error reports a rejected demo or a sink failure.
func Run(ctx context.Context, r io.Reader, sink fact.Sink) (fact.Terminal, error) {
	p := dem.NewParser(r)
	defer p.Close()

	header, err := parseHeader(p)
	if err != nil {
		return terminal(err), err
	}
	if header.Filestamp != "HL2DEMO" {
		err := fmt.Errorf("not a CS:GO demo (file stamp %q): %w", header.Filestamp, dem.ErrInvalidFileType)
		return terminal(err), err
	}

	var sinkErr error
	var pendingKill *fact.Kill
	deliver := func(f fact.Fact) {
		if sinkErr != nil {
			return
		}
		if ctx.Err() != nil {
			p.Cancel()
			return
		}
		if err := sink.Fact(f); err != nil {
			sinkErr = err
			p.Cancel()
		}
	}
	flushKill := func() {
		if pendingKill != nil {
			deliver(*pendingKill)
			pendingKill = nil
		}
	}
	emit := func(f fact.Fact) {
		flushKill()
		deliver(f)
	}
	gs := p.GameState()
	tick := gs.IngameTick
	snap := func() fact.Snapshot { return snapshot(p) }
	shots := newAim(p)

	emit(fact.Header{ServerName: header.ServerName})
	if sinkErr != nil {
		return terminal(dem.ErrCancelled), sinkErr
	}
	if err := ctx.Err(); err != nil {
		return terminal(dem.ErrCancelled), err
	}

	// TickRate can use the header before ServerInfo arrives. Require the server's tick rate.
	var serverInfo bool
	// CS:GO's halftime swap updates the team entities' scores up to a second before their clan names, so a score read
	// at the update can carry the other team's name. Report the updated teams at the next round boundary instead,
	// when both have settled; the values are absolute, so only their timing moves.
	var scored []*common.TeamState
	flushScores := func() {
		for _, ts := range scored {
			emit(fact.ScoreUpdated{Tick: tick(), Team: team(ts), Opponent: team(ts.Opponent)})
		}
		scored = scored[:0]
	}
	p.RegisterNetMessageHandler(func(m *msg.CSVCMsg_ServerInfo) {
		serverInfo = m.GetTickInterval() != 0
		emit(fact.ServerInfo{Map: m.GetMapName()})
	})
	p.RegisterEventHandler(func(events.RoundStart) {
		emit(fact.RoundStart{Tick: tick(), RoundsPlayed: gs.TotalRoundsPlayed()})
	})
	p.RegisterEventHandler(func(events.DataTablesParsed) { shots.track() })
	p.RegisterEventHandler(func(events.FrameDone) {
		shots.frameDone()
		emit(fact.Frame{Tick: tick(), Frame: p.CurrentFrame(), Sample: snap})
	})
	p.RegisterEventHandler(func(events.RoundFreezetimeEnd) {
		flushScores()
		emit(fact.FreezeEnd{Snapshot: snap()})
	})
	p.RegisterEventHandler(func(e events.RoundEnd) {
		flushScores()
		s := snap()
		// Source 1 dispatches round_end before updating the round counter and scores.
		if e.Winner == common.TeamTerrorists || e.Winner == common.TeamCounterTerrorists {
			s.RoundsPlayed++
		}
		emit(fact.RoundEnd{
			Snapshot:   s,
			Winner:     fact.Side(e.Winner),
			Reason:     int(e.Reason),
			WinnerTeam: team(e.WinnerState),
			LoserTeam:  team(e.LoserState),
		})
	})
	p.RegisterEventHandler(func(e events.ScoreUpdated) {
		if e.TeamState != nil && !slices.Contains(scored, e.TeamState) {
			scored = append(scored, e.TeamState)
		}
	})
	p.RegisterEventHandler(func(events.RoundEndOfficial) {
		flushScores()
		emit(fact.RoundEndOfficial{Snapshot: snap()})
	})
	p.RegisterEventHandler(func(e events.Kill) {
		f := fact.Kill{Snapshot: snap(), Killer: actor(e.Killer), Victim: actor(e.Victim), Assister: actor(e.Assister),
			Weapon: equipment(e.Weapon), Headshot: e.IsHeadshot, AssistedFlash: e.AssistedFlash,
			ThroughSmoke: e.ThroughSmoke, NoScope: e.NoScope, KillerBlind: e.AttackerBlind,
			Penetrated: e.PenetratedObjects, Distance: float64(e.Distance)}
		if f.Victim != nil {
			for _, w := range e.Victim.Weapons() {
				if w != nil {
					f.Victim.Weapons = append(f.Victim.Weapons, int(w.Type))
				}
			}
		}
		flushKill()
		observeKill(&f, e)
		pendingKill = &f
	})
	p.RegisterEventHandler(func(e events.GenericGameEvent) {
		if e.Name != "player_death" {
			return
		}
		// v4 dispatches the typed death before the raw event that carries the weapon string.
		if pendingKill == nil {
			return
		}
		pendingKill.WeaponRaw = e.Data["weapon"].GetValString()
		if pendingKill.Weapon == nil {
			pendingKill.Weapon = rawWeapon(pendingKill.WeaponRaw)
		}
		flushKill()
	})
	p.RegisterEventHandler(func(e events.PlayerHurt) {
		f := fact.Hurt{Snapshot: snap(), Player: actor(e.Player), Attacker: actor(e.Attacker),
			Weapon: equipment(e.Weapon), WeaponRaw: e.WeaponString,
			HealthDamageTaken: e.HealthDamageTaken, HitGroup: int(e.HitGroup)}
		if f.Weapon == nil {
			f.Weapon = rawWeapon(f.WeaponRaw)
		}
		emit(f)
	})
	p.RegisterEventHandler(func(e events.WeaponFire) {
		f := fact.WeaponFire{Tick: tick(), Shooter: identity(e.Shooter), Aim: &fact.Aim{}}
		if e.Weapon != nil {
			f.Weapon = int(e.Weapon.Type)
		}
		emit(f)
		shots.shots = append(shots.shots, pendingShot{f.Aim, e.Shooter})
	})
	p.RegisterEventHandler(func(e events.OtherDeath) {
		if isChicken(e.OtherType) {
			emit(fact.ChickenDeath{Tick: tick(), Killer: identity(e.Killer), Weapon: equipment(e.Weapon)})
		}
	})
	p.RegisterEventHandler(func(e events.PlayerFlashed) {
		f := fact.Flashed{Tick: tick(), Player: actor(e.Player), Attacker: actor(e.Attacker)}
		if e.Player != nil { // v4 can dispatch it for an unresolved user ID; FlashDuration reads the player
			f.Duration = e.FlashDuration().Seconds()
		}
		emit(f)
	})
	p.RegisterEventHandler(func(e events.BombPlanted) {
		emit(fact.BombPlanted{Snapshot: snap(), Player: actor(e.Player)})
	})
	p.RegisterEventHandler(func(e events.BombDefused) {
		emit(fact.BombDefused{Snapshot: snap(), Player: actor(e.Player)})
	})
	p.RegisterEventHandler(func(e events.BombExplode) {
		emit(fact.BombExplode{Snapshot: snap(), Player: actor(e.Player)})
	})
	p.RegisterEventHandler(func(e events.GrenadeProjectileThrow) {
		f := fact.GrenadeThrow{Tick: tick()}
		if e.Projectile != nil {
			f.Thrower = actor(e.Projectile.Thrower)
			f.Weapon = equipment(e.Projectile.WeaponInstance)
		}
		emit(f)
	})
	p.RegisterEventHandler(func(e events.PlayerTeamChange) {
		if e.Player == nil {
			return
		}
		emit(fact.TeamChange{Tick: tick(), Player: player(e.Player, false), NewSide: fact.Side(e.NewTeam), NewTeam: team(e.NewTeamState)})
	})
	p.RegisterEventHandler(func(e events.PlayerInfo) {
		f := fact.PlayerInfo{Tick: tick(), XUID: e.Info.XUID}
		if pl := gs.Participants().AllByUserID()[e.Info.UserID]; pl != nil {
			f.Found, f.Resolved = true, pl.SteamID64
		}
		emit(f)
	})
	p.RegisterEventHandler(func(e events.PlayerConnect) {
		if e.Player != nil {
			emit(fact.Connect{Tick: tick(), Steam64: e.Player.SteamID64})
		}
	})
	p.RegisterEventHandler(func(e events.PlayerDisconnected) {
		if e.Player != nil {
			// A CS:GO disconnect is dispatched before v4 clears IsConnected (CS2 clears it first), so drop the
			// departing record from the snapshot as CS2 would, or the round still counts the player alive.
			s := snap()
			for i := range s.Players {
				if s.Players[i].Steam64 == e.Player.SteamID64 && s.Players[i].UserID == e.Player.UserID {
					s.Players[i].Connected, s.Players[i].Listed = false, false
				}
			}
			emit(fact.Disconnect{Snapshot: s, Steam64: e.Player.SteamID64})
		}
	})
	p.RegisterEventHandler(func(events.Footstep) {
		emit(fact.Footstep{Tick: tick()})
	})
	p.RegisterEventHandler(func(e events.GamePhaseChanged) {
		emit(fact.GamePhase{Tick: tick(), Phase: int(e.NewGamePhase)})
	})
	p.RegisterEventHandler(func(events.AnnouncementWinPanelMatch) {
		flushScores()
		emit(fact.WinPanelMatch{Tick: tick()})
	})

	err = p.ParseToEnd()
	flushKill()
	flushScores()
	term := terminal(err)
	term.End = snap()
	if sinkErr != nil {
		return term, sinkErr
	}
	if errors.Is(err, dem.ErrCancelled) && ctx.Err() != nil {
		term.Err = ctx.Err()
	} else if !serverInfo {
		return term, errors.New("CS:GO demo is missing server tick rate")
	} else if err := checkRules(p.TickRate(), gs.Rules().ConVars()); err != nil {
		return term, err
	}
	return term, nil
}

func parseHeader(p dem.Parser) (header common.DemoHeader, err error) {
	// ParseHeader doesn't catch a short read; ParseToEnd normally does.
	defer func() {
		switch v := recover(); v {
		case nil:
		case io.EOF, io.ErrUnexpectedEOF:
			err = dem.ErrUnexpectedEndOfDemo
		default:
			panic(v)
		}
	}()
	return p.ParseHeader()
}

// checkRules accepts only the rules the engine is given: MR15 at 128 tick, with the default 6-round overtime that
// the clinch rule assumes. The convars are the demo's final values.
func checkRules(tickRate float64, convars map[string]string) error {
	if tickRate != float64(Rules.TickRate) {
		return fmt.Errorf("CS:GO demo tick rate %g, want %d", tickRate, Rules.TickRate)
	}
	want := Rules.MR * 2
	if maxRounds := convars["mp_maxrounds"]; maxRounds != strconv.Itoa(want) {
		return fmt.Errorf("CS:GO demo mp_maxrounds %q, want %d", maxRounds, want)
	}
	if ot := convars["mp_overtime_maxrounds"]; ot != "" && ot != "6" {
		return fmt.Errorf("CS:GO demo mp_overtime_maxrounds %q, want 6", ot)
	}
	return nil
}

func terminal(err error) fact.Terminal {
	switch {
	case err == nil:
		return fact.Terminal{Kind: fact.Clean}
	case errors.Is(err, dem.ErrInvalidFileType):
		return fact.Terminal{Kind: fact.InvalidFileType, Err: err}
	case errors.Is(err, dem.ErrUnexpectedEndOfDemo):
		return fact.Terminal{Kind: fact.Truncated, Err: err}
	case errors.Is(err, dem.ErrCancelled):
		return fact.Terminal{Kind: fact.Stopped, Err: err}
	default:
		return fact.Terminal{Kind: fact.Failed, Err: err}
	}
}

func team(ts *common.TeamState) fact.Team {
	if ts == nil {
		return fact.Team{}
	}
	return fact.Team{Side: fact.Side(ts.Team()), ID: ts.ID(), Clan: ts.ClanName(), Score: ts.Score()}
}

func player(pl *common.Player, listed bool) fact.Player {
	pos := pl.Position()
	f := fact.Player{
		Steam64:       pl.SteamID64,
		Name:          pl.Name,
		Side:          fact.Side(pl.Team),
		IsBot:         pl.IsBot,
		UserID:        pl.UserID,
		Alive:         pl.IsAlive(),
		Connected:     pl.IsConnected,
		Listed:        listed,
		Money:         pl.Money(),
		Spent:         pl.MoneySpentThisRound(),
		EquipValue:    pl.EquipmentValueCurrent(),
		Pos:           [3]float64{pos.X, pos.Y, pos.Z},
		FlashDuration: float64(pl.FlashDuration),
	}
	if pl.TeamState != nil {
		id := pl.TeamState.ID()
		f.TeamStateID = &id
	}
	return f
}

// actor is an event's player, nil when the event has none.
func actor(pl *common.Player) *fact.Player {
	if pl == nil {
		return nil
	}
	f := player(pl, false)
	return &f
}

// identity is sufficient for events that need no event-time player state.
func identity(pl *common.Player) *fact.Player {
	if pl == nil {
		return nil
	}
	return &fact.Player{Steam64: pl.SteamID64, IsBot: pl.IsBot, UserID: pl.UserID, Side: fact.Side(pl.Team)}
}

// equipment is an event's weapon type, nil when the event has none.
func equipment(e *common.Equipment) *int {
	if e == nil {
		return nil
	}
	t := int(e.Type)
	return &t
}

// snapshot reads every T and CT participant record, in the game's participant order, marking the
// records the team member lists hold (which are also the game's Playing records).
func snapshot(p dem.Parser) fact.Snapshot {
	gs := p.GameState()
	t, ct := gs.TeamTerrorists(), gs.TeamCounterTerrorists()
	s := fact.Snapshot{Tick: gs.IngameTick(), RoundsPlayed: gs.TotalRoundsPlayed(),
		Warmup: gs.IsWarmupPeriod(), FreezeTime: gs.IsFreezetimePeriod(), T: team(t), CT: team(ct)}
	for _, pl := range gs.Participants().All() {
		if pl.Team == common.TeamTerrorists || pl.Team == common.TeamCounterTerrorists {
			// TeamState.Members() and Participants().Playing() keep the records ByUserID keeps:
			// connected, with an entity.
			s.Players = append(s.Players, player(pl, pl.IsConnected && pl.Entity != nil))
		}
	}
	return s
}

// rawWeapon is the type an event's weapon name gives, for events where v4 lost the grenade entity.
func rawWeapon(name string) *int {
	if kind := common.MapEquipment(name); kind != common.EqUnknown {
		weapon := int(kind)
		return &weapon
	}
	return nil
}
