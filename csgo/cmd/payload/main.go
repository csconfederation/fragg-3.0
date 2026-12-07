// Command payload runs the engine over a CS:GO demo and writes the payload, gzipped, for the parity
// check. It prints one JSON status line.
//
//	go run ./cmd/payload DEMO.dem OUT.json.gz
package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/csconfederation/fragg-3.0/csgo/ingest"
	"github.com/csconfederation/fragg-3.0/engine/payload"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: payload DEMO.dem OUT.json.gz")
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
	p, res, err := payload.RunWith(context.Background(), f, ingest.Run, ingest.Rules)
	if res != nil {
		status["outcome"], status["reason"] = res.Outcome.String(), res.Reason
	}
	if err != nil {
		status["error"] = err.Error()
		return
	}
	b, err := json.Marshal(p)
	if err != nil {
		status["error"] = "encode: " + err.Error()
		return
	}
	out, err := os.Create(os.Args[2])
	if err != nil {
		status["error"] = err.Error()
		return
	}
	defer out.Close()
	zw := gzip.NewWriter(out)
	defer zw.Close()
	zw.Write(b)
}
