package ingest

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"

	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/msg"
	"google.golang.org/protobuf/proto"
)

type recorder struct {
	facts []fact.Fact
	stop  func(fact.Fact) error
}

func (r *recorder) Fact(f fact.Fact) error {
	r.facts = append(r.facts, f)
	if r.stop != nil {
		return r.stop(f)
	}
	return nil
}

// ciDemo reads a CI demo by name from FRAGG_CI_DEMOS (scripts/fetch-ci-demos.sh).
func ciDemo(t *testing.T, name string) []byte {
	t.Helper()
	dir := os.Getenv("FRAGG_CI_DEMOS")
	if dir == "" {
		t.Skip("FRAGG_CI_DEMOS not set; run scripts/fetch-ci-demos.sh")
	}
	raw, err := os.ReadFile("../../testdata/ci/demos.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Demos []struct{ Name, DemSha256 string }
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, d := range m.Demos {
		if d.Name == name {
			b, err := os.ReadFile(filepath.Join(dir, d.DemSha256+".dem"))
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
	}
	t.Fatalf("no CI demo %q", name)
	return nil
}

func count[T fact.Fact](facts []fact.Fact) (n int, last T) {
	for _, f := range facts {
		if v, ok := f.(T); ok {
			n++
			last = v
		}
	}
	return n, last
}

func TestRunFullMatch(t *testing.T) {
	r := &recorder{}
	term, err := Run(context.Background(), bytes.NewReader(ciDemo(t, "mid9984-cache")), r)
	if err != nil || term.Kind != fact.Clean {
		t.Fatalf("terminal %+v, sink error %v", term, err)
	}
	if _, h := count[fact.Header](r.facts); !strings.HasPrefix(h.ServerName, "CSC Match - 9984 |") {
		t.Errorf("header server name %q", h.ServerName)
	}
	if _, si := count[fact.ServerInfo](r.facts); si.Map != "de_cache" {
		t.Errorf("map %q", si.Map)
	}
	if n, _ := count[fact.WinPanelMatch](r.facts); n != 1 {
		t.Errorf("win panels = %d, want 1", n)
	}
	ended := false
	for _, f := range r.facts {
		if g, ok := f.(fact.GamePhase); ok && g.Phase == fact.GamePhaseEnded {
			ended = true
		}
	}
	if !ended {
		t.Error("no GamePhase ended")
	}
	n, last := count[fact.RoundEnd](r.facts)
	if n < 21 || last.WinnerTeam.Score+last.LoserTeam.Score < 20 {
		t.Errorf("round ends = %d, last %+v", n, last)
	}
	if _, fe := count[fact.FreezeEnd](r.facts); len(fe.Players) < 10 {
		t.Errorf("last freeze-end snapshot has %d players", len(fe.Players))
	}
}

func TestRunTerminals(t *testing.T) {
	demo := ciDemo(t, "mid9984-cache")
	for _, tc := range []struct {
		name string
		data []byte
		want fact.TerminalKind
	}{
		{"truncated", demo[:len(demo)/2], fact.Truncated},
		{"corrupt", corrupt(demo), fact.Decode},
		{"zeros", make([]byte, 1<<20), fact.InvalidFileType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term, err := Run(context.Background(), bytes.NewReader(tc.data), &recorder{})
			if err != nil || term.Kind != tc.want {
				t.Errorf("terminal %+v, sink error %v; want kind %d", term, err, tc.want)
			}
		})
	}
}

// corrupt is the CI corrupt-mid transform: 64 KiB of 0xFF at 60% of the file.
func corrupt(demo []byte) []byte {
	b := bytes.Clone(demo)
	at := len(b) * 6 / 10
	for i := at; i < at+65536; i++ {
		b[i] = 0xFF
	}
	return b
}

func TestRunDeadlineIsStopped(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	term, err := Run(ctx, bytes.NewReader(ciDemo(t, "mid9984-cache")), &recorder{})
	if err != nil || term.Kind != fact.Stopped {
		t.Errorf("terminal %+v, sink error %v; want Stopped", term, err)
	}
}

func TestRunStopsOnSinkError(t *testing.T) {
	stop := errors.New("invariant")
	r := &recorder{stop: func(f fact.Fact) error {
		if _, ok := f.(fact.RoundEnd); ok {
			return stop
		}
		return nil
	}}
	term, err := Run(context.Background(), bytes.NewReader(ciDemo(t, "mid9984-cache")), r)
	if !errors.Is(err, stop) || term.Kind != fact.Stopped {
		t.Fatalf("terminal %+v, sink error %v", term, err)
	}
	if _, ok := r.facts[len(r.facts)-1].(fact.RoundEnd); !ok {
		t.Errorf("facts continued after the sink error: last is %T", r.facts[len(r.facts)-1])
	}
}

// rankDemo is a minimal demo holding one rank update message. The CI demos have none: only Valve's do.
func rankDemo(t *testing.T, updates ...*msg.CCSUsrMsg_ServerRankUpdate_RankUpdate) []byte {
	t.Helper()
	marshal := func(m proto.Message) []byte {
		b, err := proto.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var bits []bool
	put := func(v uint64, n int) {
		for i := range n {
			bits = append(bits, v>>i&1 == 1)
		}
	}
	// A packet holds each message as its type (a 6+8 bit ubitint), its size and its bytes.
	typ := uint64(msg.ECstrike15UserMessages_CS_UM_ServerRankUpdate)
	put(typ&15|32, 6)
	put(typ>>4, 8)
	body := marshal(&msg.CCSUsrMsg_ServerRankUpdate{RankUpdate: updates})
	for _, b := range append(binary.AppendUvarint(nil, uint64(len(body))), body...) {
		put(uint64(b), 8)
	}
	packet := make([]byte, (len(bits)+7)/8)
	for i, b := range bits {
		if b {
			packet[i/8] |= 1 << (i % 8)
		}
	}
	demo := append([]byte("PBDEMS2\x00"), make([]byte, 8)...)
	frame := func(cmd msg.EDemoCommands, payload []byte) {
		demo = binary.AppendUvarint(demo, uint64(cmd))
		demo = binary.AppendUvarint(demo, 0) // tick
		demo = binary.AppendUvarint(demo, uint64(len(payload)))
		demo = append(demo, payload...)
	}
	frame(msg.EDemoCommands_DEM_FileHeader, marshal(&msg.CDemoFileHeader{DemoFileStamp: proto.String("PBDEMS2")}))
	frame(msg.EDemoCommands_DEM_Packet, marshal(&msg.CDemoPacket{Data: packet}))
	return append(binary.AppendUvarint(demo, uint64(msg.EDemoCommands_DEM_Stop)), 0)
}

func TestRankUpdate(t *testing.T) {
	update := func(account, old, new, wins, typ int32) *msg.CCSUsrMsg_ServerRankUpdate_RankUpdate {
		return &msg.CCSUsrMsg_ServerRankUpdate_RankUpdate{AccountId: &account, RankOld: &old, RankNew: &new, NumWins: &wins, RankTypeId: &typ}
	}
	demo := rankDemo(t, update(1, 15000, 15300, 20, 11), update(0, 1, 2, 3, 11), update(-1, 0, 0, 4, 12))
	const base = 76561197960265728
	want := []fact.Fact{
		fact.RankUpdate{Steam64: base + 1, Type: 11, Old: 15000, New: 15300, Wins: 20},
		fact.RankUpdate{Steam64: base + 1<<32 - 1, Type: 12, Wins: 4}, // an account ID past int32
	}
	ranks := func(r *recorder) (out []fact.Fact) {
		for _, f := range r.facts {
			if _, ok := f.(fact.RankUpdate); ok {
				out = append(out, f)
			}
		}
		return out
	}
	r := &recorder{}
	if term, err := Run(context.Background(), bytes.NewReader(demo), r); err != nil || term.Kind != fact.Clean {
		t.Fatalf("terminal %+v, sink error %v", term, err)
	}
	if got := ranks(r); !slices.Equal(got, want) {
		t.Errorf("ranks %+v, want %+v", got, want)
	}

	stop := errors.New("stop")
	r = &recorder{stop: func(f fact.Fact) error {
		if _, ok := f.(fact.RankUpdate); ok {
			return stop
		}
		return nil
	}}
	if _, err := Run(context.Background(), bytes.NewReader(demo), r); !errors.Is(err, stop) || len(ranks(r)) != 1 {
		t.Errorf("sink error %v after %d ranks, want stop after 1", err, len(ranks(r)))
	}
}
