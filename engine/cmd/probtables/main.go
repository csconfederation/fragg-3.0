// Command probtables runs the engine over a demo and records, for its committed rounds, OUT.events.jsonl:
// one row per win-probability read, what swing's situation table is fit on (Core-planning#760).
// OUT.rounds.json supplies the map and open equipment for those reads and for buy-type
// classification (Core-planning#590). It prints one JSON status line. A row's match id comes
// from the caller's manifest.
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
	// committed holds each commit until Finish says which rounds count: an in-demo restore (D12)
	// supersedes rounds after they commit.
	committed map[*match.Round]commit
}

type commit struct {
	row   roundRow
	reads []read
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

func bombKill(f fact.Fact) bool {
	k, ok := f.(fact.Kill)
	return ok && k.Weapon != nil && *k.Weapon == fact.EqBomb
}

// Round records the win-probability reads and open equipment for a committed round.
func (c *collector) Round(r *round.Round) error {
	k := commit{row: roundRow{Num: r.Num, FreezeEnd: r.FreezeEnd,
		T: buy(r, fact.SideT), CT: buy(r, fact.SideCT)}}
	tEquip, ctEquip := sum(k.row.T.Equip), sum(k.row.CT.Equip)
	plantTick, winTick, defused := -1, 0, false
	add := func(kind string, tick, tAlive, ctAlive, tEq, ctEq int) {
		rd := read{Round: r.Num, FreezeEnd: r.FreezeEnd, Kind: kind, Tick: tick,
			Sec: float64(tick-r.Open.Tick) / float64(fact.CS2.TickRate), TAlive: tAlive, CTAlive: ctAlive, TEquip: tEq, CTEquip: ctEq, Defused: defused}
		st := &probability.RoundState{TAlive: tAlive, CTAlive: ctAlive, BombDefused: defused,
			TimeRemaining: probability.RoundTimeSeconds - rd.Sec, TEquip: tEq, CTEquip: ctEq, Map: r.Map}
		if plantTick >= 0 {
			s := float64(tick-plantTick) / float64(fact.CS2.TickRate)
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
				k.row.Winner, k.row.Reason = int(w.Side), r.Events[w.Event].Fact.(fact.RoundEnd).Reason
				winTick = w.Tick
				if !r.Events[w.Event].Fact.(fact.RoundEnd).Snapshot.Warmup {
					ta, cta, te, cte := round.AliveTotals(r.Survivors(w))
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
		switch f := e.Fact.(type) {
		case fact.Kill:
			if !e.Expected || !e.Victim {
				continue
			}
			bt, bct, te, cte := e.KillEquipment(*f.Victim)
			if e.Enemy && e.Before.Phase != round.Decided {
				add(readKillBefore, f.Tick, e.Before.TAlive, e.Before.CTAlive, bt, bct)
				add(readKillAfter, f.Tick, e.After.TAlive, e.After.CTAlive, te, cte)
			}
			tEquip, ctEquip = te, cte
		case fact.BombPlanted:
			if e.Before.Phase == round.PrePlant {
				tEquip, ctEquip = e.AliveEquipment()
				add(readPlantBefore, f.Tick, e.Before.TAlive, e.Before.CTAlive, tEquip, ctEquip)
				plantTick = f.Tick
				add(readPlantAfter, f.Tick, e.After.TAlive, e.After.CTAlive, tEquip, ctEquip)
			}
		case fact.BombDefused:
			if e.Before.Phase == round.PostPlant {
				tEquip, ctEquip = e.AliveEquipment()
				add(readDefuseBefore, f.Tick, e.Before.TAlive, e.Before.CTAlive, tEquip, ctEquip)
				defused = true
			}
		case fact.Frame:
			if e.Sample != nil && e.Before.Phase != round.Decided {
				te, cte := e.AliveEquipment()
				add(readSample, f.Tick, e.Before.TAlive, e.Before.CTAlive, te, cte)
			}
		case fact.BombExplode:
			if e.Before.Phase == round.PostPlant {
				add(readExplode, f.Tick, preBlast[0], preBlast[1], preBlast[2], preBlast[3])
			}
		}
	}
	for i := range k.reads {
		k.reads[i].Winner, k.reads[i].Reason, k.reads[i].WinTick = k.row.Winner, k.row.Reason, winTick
	}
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
	c := &collector{committed: map[*match.Round]commit{}}
	d := round.NewDeriver(fact.CS2, c)
	m := match.New(fact.CS2, d)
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
	b, err := json.Marshal(map[string]any{"map": res.Map, "rounds": rows})
	if err == nil {
		err = os.WriteFile(os.Args[2]+".rounds.json", b, 0o644)
	}
	if err != nil {
		status["error"] = err.Error()
	}
}
