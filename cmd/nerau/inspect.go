package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/gagliardetto/solana-go"

	"nerau/internal/engine"
	"nerau/internal/model"
	"nerau/internal/source"
)

// inspect uses neither Redis nor the trading executor. It never invokes AI,
// signs, sends transactions, or loads a private key into a model request.
func inspect(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("inspect", flag.ContinueOnError)
	flags.SetOutput(out)
	mock := flags.Bool("mock", false, "use deterministic offline sources")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: nerau inspect [--mock] <Solana mint>")
	}
	mint := flags.Arg(0)
	if _, err := solana.PublicKeyFromBase58(mint); err != nil {
		return fmt.Errorf("inspect requires an exact Solana mint address")
	}
	cfg, err := researchConfig(*mock)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	set := source.New(cfg, source.NewAPIClient(cfg.APIs.Timeout))
	eng := engine.New(cfg, nil, set.Market, set.Security, set.Bubble, set.Virality)
	// KOL evidence is absent during a manual inspection; no synthetic KOL
	// count is supplied, even when the real-source report looks healthy.
	sig, err := eng.Analyze(ctx, mint, model.ChainSolana, 0, model.Settings{})
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(struct {
		Mode      string        `json:"mode"`
		Simulated bool          `json:"simulated"`
		Signal    *model.Signal `json:"signal"`
	}{Mode: "read_only_inspection", Simulated: *mock, Signal: sig})
}
