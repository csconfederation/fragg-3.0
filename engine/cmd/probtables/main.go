// Command probtables runs the engine over a demo and records, for its committed rounds, what swing's
// probability tables are built from (rating/probability's DataCollector: alive-count states before
// each kill and bomb event, kill equipment matchups, the winner) and each team's equipment at freeze
// end, for buy-type classification (Core-planning#590). It writes OUT.prob.json and OUT.rounds.json,
// and OUT.events.jsonl: one row per win-probability read (Core-planning#760). It prints one JSON
// status line. A row's match id comes from the caller's manifest; its map and open equipment, from
// OUT.rounds.json.
//
//	go run ./engine/cmd/probtables DEMO.dem OUT
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/ingest"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/rating/probability"
)

// teamBuy is one team's equipment at the round's last open.
type teamBuy struct {
	Equip []int `json:"equip"` // each listed member's equipment value
	Money []int `json:"money"` // each member's money left
}

type roundRow struct {
	Num int `json:"num"`
	// FreezeEnd is the last open being the freeze-end one; otherwise the round committed from its
	// early open and the equipment is from before the buy.
	FreezeEnd bool    `json:"freezeEnd"`
	Winner    int     `json:"winner"` // 2 T, 3 CT
	Reason    int     `json:"reason"`
	T         teamBuy `json:"t"`
	CT        teamBuy `json:"ct"`
}

// read is the raw state at one of swing's win-probability reads, for fitting and grading a table
// (Core-planning#760). The round's open equipment and map are in OUT.rounds.json.
type read struct {
	Round     int    `json:"round"`
	FreezeEnd bool   `json:"freezeEnd"`
	Kind      string `json:"kind"`
	Tick      int    `json:"tick"`
	// Sec is seconds since the open; SecPlant, since the plant, once planted.
	Sec      float64  `json:"sec"`
	SecPlant *float64 `json:"secPlant"`
	// Defused is the bomb defused before the read: swing's probability is decided there.
	Defused bool `json:"defused"`
	TAlive  int  `json:"tAlive"`
	CTAlive int  `json:"ctAlive"`
	// TEquip and CTEquip sum the alive players' equipment values.
	TEquip  int `json:"tEquip"`
	CTEquip int `json:"ctEquip"`
	// PT is the engine's P(T wins) at this state, for checking the shipped table against the grader.
	PT float64 `json:"pT"`
	// The round's outcome: its last Win before the commit.
	Winner  int `json:"winner"` // 2 T, 3 CT
	Reason  int `json:"reason"`
	WinTick int `json:"winTick"`
}

// Read kinds. Kill reads are enemy kills before the round is decided. Two kinds aren't swing reads:
// "explode" is the state before the blast's deaths, and "sample" the state at each 4 s Frame
// sample while the round is undecided, with its live equipment, for fitting a table on every
// moment of the round, not just the reads.
const (
	readOpen         = "open"
	readKillBefore   = "kill_before"
	readKillAfter    = "kill_after"
	readPlantBefore  = "plant_before"
	readPlantAfter   = "plant_after"
	readDefuseBefore = "defuse_before"
	readWin          = "win"
	readExplode      = "explode"
	readSample       = "sample"
)

var wp = probability.NewDefaultEngine()

type collector struct {
	data *probability.DataCollector
	// committed holds each commit until Finish says which rounds count: an in-demo restore (D12)
	// supersedes rounds after they commit.
	committed map[*match.Round]commit
}

type commit struct {
	pending         probability.PendingRound
	tAlive, ctAlive int
	planted         bool
	row             roundRow
	reads           []read
}

func buy(r *round.Round, side fact.Side) teamBuy {
	b := teamBuy{Equip: []int{}, Money: []int{}}
	for _, p := range r.Roster.Members(r.Open, side) {
		b.Equip = append(b.Equip, p.EquipValue)
		b.Money = append(b.Money, p.Money)
	}
	return b
}

func sum(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

// equip sums ps's equipment values by side.
func equip(ps []fact.Player) (t, ct int) {
	_, _, t, ct = alive(ps)
	return t, ct
}

// alive counts ps by side and sums their equipment values.
func alive(ps []fact.Player) (t, ct, tEquip, ctEquip int) {
	for _, p := range ps {
		switch p.Side {
		case fact.SideT:
			t, tEquip = t+1, tEquip+p.EquipValue
		case fact.SideCT:
			ct, ctEquip = ct+1, ctEquip+p.EquipValue
		}
	}
	return t, ct, tEquip, ctEquip
}

func bombKill(f fact.Fact) bool {
	k, ok := f.(fact.Kill)
	return ok && k.Weapon != nil && *k.Weapon == fact.EqBomb
}

// Round takes a committed round's states and kills up to its last Win, as the old CLI did at its
// round snapshot; kills after the win aren't counted. It also records the round's reads, with the
// state swing's reads have: equipment changes only at a read or a death, from the event's Alive.
func (c *collector) Round(r *round.Round) error {
	c.data.RecordRoundStart(0, 0, false, "")
	k := commit{row: roundRow{Num: r.Num, FreezeEnd: r.FreezeEnd,
		T: buy(r, fact.SideT), CT: buy(r, fact.SideCT)}}
	end, cur := round.State{}, round.State{TAlive: r.InitT, CTAlive: r.InitCT} // cur: the state before event i
	tEquip, ctEquip := sum(k.row.T.Equip), sum(k.row.CT.Equip)
	plantTick, winTick, defused := -1, 0, false
	add := func(kind string, tick, tAlive, ctAlive, tEq, ctEq int) {
		rd := read{Round: r.Num, FreezeEnd: r.FreezeEnd, Kind: kind, Tick: tick,
			Sec: float64(tick-r.Open.Tick) / fact.TickRate, TAlive: tAlive, CTAlive: ctAlive, TEquip: tEq, CTEquip: ctEq, Defused: defused}
		st := &probability.RoundState{TAlive: tAlive, CTAlive: ctAlive, BombDefused: defused,
			TimeRemaining: probability.RoundTimeSeconds - rd.Sec, TEquip: tEq, CTEquip: ctEq, Map: r.Map}
		if plantTick >= 0 {
			s := float64(tick-plantTick) / fact.TickRate
			rd.SecPlant = &s
			st.BombPlanted, st.TimeRemaining = true, probability.BombTimerSeconds-s
		}
		rd.PT = wp.GetWinProbability(st, fact.SideT)
		k.reads = append(k.reads, rd)
	}
	add(readOpen, r.Open.Tick, r.InitT, r.InitCT, tEquip, ctEquip)
	// preBlast is the state before the explosion's bomb kills, which precede its BombExplode.
	var preBlast [4]int
	blast := false
	wins := r.WinList()
	for i := 0; i <= r.Commit; i++ {
		for _, w := range wins {
			if w.At == i && w.Event < r.Commit {
				end, k.pending = cur, c.data.TakePending()
				k.row.Winner, k.row.Reason = int(w.Side), r.Events[w.Event].Fact.(fact.RoundEnd).Reason
				winTick = w.Tick
				if !r.Events[w.Event].Fact.(fact.RoundEnd).Snapshot.Warmup {
					ta, cta, te, cte := alive(r.Survivors(w))
					add(readWin, w.Tick, ta, cta, te, cte)
				}
			}
		}
		if i == r.Commit {
			break
		}
		e := r.Events[i]
		if e.Dropped {
			continue
		}
		if _, explode := e.Fact.(fact.BombExplode); !blast && (explode || bombKill(e.Fact)) {
			preBlast, blast = [4]int{e.Before.TAlive, e.Before.CTAlive, tEquip, ctEquip}, true
		}
		cur = e.After
		snap := func(planted bool) {
			c.data.RecordStateSnapshot(min(e.Before.TAlive, 5), min(e.Before.CTAlive, 5), planted)
		}
		switch f := e.Fact.(type) {
		case fact.Kill:
			if !e.Expected {
				continue
			}
			snap(k.planted)
			if e.Enemy {
				c.data.RecordKill(float64(f.Killer.EquipValue), float64(f.Victim.EquipValue))
			}
			if !e.Victim {
				continue
			}
			te, cte := equip(e.Alive)
			if e.Enemy && e.Before.Phase != round.Decided {
				bt, bct := te, cte
				if f.Victim.Side == fact.SideT {
					bt += f.Victim.EquipValue
				} else {
					bct += f.Victim.EquipValue
				}
				add(readKillBefore, f.Tick, e.Before.TAlive, e.Before.CTAlive, bt, bct)
				add(readKillAfter, f.Tick, e.After.TAlive, e.After.CTAlive, te, cte)
			}
			tEquip, ctEquip = te, cte
		case fact.BombPlanted:
			snap(false)
			k.planted = true
			if e.Before.Phase == round.PrePlant {
				tEquip, ctEquip = equip(e.Alive)
				add(readPlantBefore, f.Tick, e.Before.TAlive, e.Before.CTAlive, tEquip, ctEquip)
				plantTick = f.Tick
				add(readPlantAfter, f.Tick, e.After.TAlive, e.After.CTAlive, tEquip, ctEquip)
			}
		case fact.BombDefused:
			snap(true)
			if e.Before.Phase == round.PostPlant {
				tEquip, ctEquip = equip(e.Alive)
				add(readDefuseBefore, f.Tick, e.Before.TAlive, e.Before.CTAlive, tEquip, ctEquip)
				defused = true
			}
		case fact.Frame:
			if e.Sample != nil && e.Before.Phase != round.Decided {
				te, cte := equip(e.Alive)
				add(readSample, f.Tick, e.Before.TAlive, e.Before.CTAlive, te, cte)
			}
		case fact.BombExplode:
			snap(true)
			if e.Before.Phase == round.PostPlant {
				add(readExplode, f.Tick, preBlast[0], preBlast[1], preBlast[2], preBlast[3])
			}
		}
	}
	for i := range k.reads {
		k.reads[i].Winner, k.reads[i].Reason, k.reads[i].WinTick = k.row.Winner, k.row.Reason, winTick
	}
	k.tAlive, k.ctAlive = min(end.TAlive, 5), min(end.CTAlive, 5)
	c.committed[r.Key] = k
	return nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: probtables DEMO.dem OUT")
		os.Exit(2)
	}
	status := map[string]any{"demo": os.Args[1]}
	defer func() { json.NewEncoder(os.Stdout).Encode(status) }()
	f, err := os.Open(os.Args[1])
	if err != nil {
		status["error"] = err.Error()
		return
	}
	defer f.Close()
	c := &collector{data: probability.NewDataCollector(), committed: map[*match.Round]commit{}}
	d := round.NewDeriver(c)
	m := match.New(d)
	term, _ := ingest.Run(context.Background(), f, m)
	res, err := m.Finish(term)
	if err == nil {
		err = d.Close()
	}
	if err != nil {
		status["error"] = err.Error()
		return
	}
	status["outcome"], status["map"], status["rounds"] = res.Outcome.String(), res.Map, len(res.Rounds)
	if res.Outcome != match.Ended {
		return // only whole matches feed the tables
	}
	rows, events := []roundRow{}, []byte{}
	for _, r := range res.Rounds {
		k := c.committed[r]
		c.data.CommitPending(k.pending, k.tAlive, k.ctAlive, k.planted, fact.Side(k.row.Winner), res.Map)
		rows = append(rows, k.row)
		for _, rd := range k.reads {
			b, _ := json.Marshal(rd)
			events = append(append(events, b...), '\n')
		}
	}
	if err := os.WriteFile(os.Args[2]+".events.jsonl", events, 0o644); err != nil {
		status["error"] = err.Error()
		return
	}
	if err := c.data.SaveToFile(os.Args[2] + ".prob.json"); err != nil {
		status["error"] = err.Error()
		return
	}
	b, err := json.Marshal(map[string]any{"map": res.Map, "rounds": rows})
	if err == nil {
		err = os.WriteFile(os.Args[2]+".rounds.json", b, 0o644)
	}
	if err != nil {
		status["error"] = err.Error()
	}
}
