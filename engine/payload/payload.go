// Package payload runs the engine over a demo and builds the payload the worker sends Stats: the
// calculators' rows of the committed rounds, folded once (Core-planning#303, #681).
package payload

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/csconfederation/fragg-3.0/engine/calc"
	"github.com/csconfederation/fragg-3.0/engine/calc/extended"
	"github.com/csconfederation/fragg-3.0/engine/fact"
	"github.com/csconfederation/fragg-3.0/engine/fold"
	"github.com/csconfederation/fragg-3.0/engine/ingest"
	"github.com/csconfederation/fragg-3.0/engine/match"
	"github.com/csconfederation/fragg-3.0/engine/round"
	"github.com/csconfederation/fragg-3.0/engine/row"
)

// The errors Run returns besides a *match.InvariantError and stream failures. The worker maps them
// to statuses: ErrInvalidFileType 400; a *Rejection (ErrNoRounds or ErrUnfinished) 422 (D8), with the
// Rejection marshaled as the body; everything else 500.
var (
	ErrInvalidFileType = errors.New("not a CS2 demo")
	ErrNoRounds        = errors.New("no valid rounds")
	ErrUnfinished      = errors.New("the demo stops before the match ends")
	ErrDecode          = errors.New("demo data could not be decoded")
)

// Rejection is a map that gets no payload (D57). Marshaled, it is the 422 body
// {"outcome", "reason", "detail"}.
type Rejection struct {
	Outcome string `json:"outcome"`
	Reason  string `json:"reason"`
	Detail  string `json:"detail"`
	cause   error
}

func (r *Rejection) Error() string {
	if r.Detail == "" {
		return r.cause.Error()
	}
	return r.cause.Error() + ": " + r.Detail
}

// Unwrap is ErrNoRounds or ErrUnfinished.
func (r *Rejection) Unwrap() error { return r.cause }

func rejection(res *match.Result, cause error) *Rejection {
	return &Rejection{Outcome: res.Outcome.String(), Reason: res.Reason, Detail: res.Detail, cause: cause}
}

// Run parses r and returns the payload and the match result. A map the rounds don't cover (D9) is a score-only
// payload; a stream that breaks after the match ended still yields the full payload.
func Run(ctx context.Context, r io.Reader) (*Payload, *match.Result, error) {
	s := &rows{rounds: map[*match.Round]*round.Round{}}
	d := round.NewDeriver(s)
	m := match.New(d)
	term, _ := ingest.Run(ctx, r, m)
	res, err := m.Finish(term)
	var inv *match.InvariantError
	switch {
	case err != nil && errors.As(err, &inv):
		return nil, nil, err
	case err != nil && term.Kind == fact.InvalidFileType:
		return nil, nil, fmt.Errorf("%w: %w", ErrInvalidFileType, err)
	case err != nil && term.Kind == fact.Decode:
		return nil, nil, fmt.Errorf("%w: %w", ErrDecode, err)
	case err != nil:
		return nil, nil, err
	case res.Outcome == match.NoRounds:
		return nil, res, rejection(res, ErrNoRounds)
	case res.Outcome == match.Unfinished:
		return nil, res, rejection(res, ErrUnfinished)
	}
	if err := d.Close(); err != nil {
		return nil, nil, err
	}
	if res.Outcome != match.Ended {
		return build(res, nil, nil), res, nil
	}
	rounds := make([]*row.Round, 0, len(res.Rounds))
	extra := extended.New()
	for _, key := range res.Rounds {
		r := s.rounds[key]
		rr := calc.Run(r)
		rounds = append(rounds, rr)
		extra.Round(r, rr)
	}
	folded, err := fold.Fold(rounds)
	if err != nil {
		return nil, nil, err
	}
	p := build(res, folded, rounds)
	p.Kills, p.Weapons, p.OtherKills = extra.Kills, extra.Weapons(), extra.OtherKills
	return p, res, nil
}

// rows retains committed rounds by lifecycle identity. A later restore can supersede them.
type rows struct{ rounds map[*match.Round]*round.Round }

func (s *rows) Round(r *round.Round) error {
	s.rounds[r.Key] = r
	return nil
}
