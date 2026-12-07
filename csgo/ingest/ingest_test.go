package ingest

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/csconfederation/fragg-3.0/engine/fact"
)

func TestCheckRules(t *testing.T) {
	for _, tt := range []struct {
		tickRate   float64
		rounds, ot string
		want       string
	}{
		{128, "30", "", ""},
		{128, "30", "6", ""},
		{64, "30", "", "tick rate 64, want 128"},
		{128, "24", "", `mp_maxrounds "24", want 30`},
		{128, "", "", `mp_maxrounds "", want 30`},
		{128, "30", "10", `mp_overtime_maxrounds "10", want 6`},
	} {
		convars := map[string]string{"mp_maxrounds": tt.rounds, "mp_overtime_maxrounds": tt.ot}
		err := checkRules(tt.tickRate, convars)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%g/%q/%q: got %v, want %q", tt.tickRate, tt.rounds, tt.ot, err, tt.want)
		}
	}
}

type sinkFunc func(fact.Fact) error

func (f sinkFunc) Fact(event fact.Fact) error { return f(event) }

func TestRejectCS2Header(t *testing.T) {
	data := append([]byte("PBDEMS2\x00"), make([]byte, 8)...)
	term, err := Run(context.Background(), bytes.NewReader(data), sinkFunc(func(fact.Fact) error {
		t.Fatal("received a fact for a CS2 demo")
		return nil
	}))
	if term.Kind != fact.InvalidFileType || err == nil || !strings.Contains(err.Error(), "not a CS:GO demo") {
		t.Fatalf("got terminal %v and error %v", term.Kind, err)
	}
}

func TestStopOnHeaderSinkError(t *testing.T) {
	data := append([]byte("HL2DEMO\x00"), make([]byte, 1064)...)
	copy(data[16:], "CSC MATCH M1 - AK")
	stop := errors.New("stop")
	term, err := Run(context.Background(), bytes.NewReader(data), sinkFunc(func(f fact.Fact) error {
		if f != (fact.Header{ServerName: "CSC MATCH M1 - AK"}) {
			t.Errorf("got %#v, want CS:GO header", f)
		}
		return stop
	}))
	if term.Kind != fact.Stopped || !errors.Is(err, stop) {
		t.Fatalf("got terminal %v and error %v", term.Kind, err)
	}
}
