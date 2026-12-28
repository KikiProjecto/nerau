package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"nerau/internal/apicatalog"
)

func apis(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("apis: expected list, request, or check")
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return errors.New("apis list takes no options")
		}
		return enc.Encode(struct {
			NetworkUsed bool                  `json:"network_used"`
			Providers   []apicatalog.Provider `json:"providers"`
		}{NetworkUsed: false, Providers: apicatalog.Catalog()})
	case "request":
		fs := flag.NewFlagSet("apis request", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		provider := fs.String("provider", "", "provider id")
		mint := fs.String("mint", "", "Solana token mint")
		queryID := fs.String("query-id", "", "Dune query id")
		clientID := fs.String("client-id", "", "caller-provided GMGN request UUID")
		chainID := fs.String("chain-id", "", "caller-provided DEXTools chain id")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 || *provider == "" {
			return errors.New("apis request: use --provider ID [--mint MINT] [--query-id ID] [--client-id UUID] [--chain-id ID]")
		}
		req, err := apicatalog.BuildRequest(*provider, *mint, *queryID, *clientID, *chainID, time.Now().UTC())
		if err != nil {
			return err
		}
		return enc.Encode(req)
	case "check":
		fs := flag.NewFlagSet("apis check", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		provider := fs.String("provider", "", "provider id")
		mint := fs.String("mint", "", "expected Solana token mint")
		queryID := fs.String("query-id", "", "expected Dune query id")
		chainID := fs.String("chain-id", "", "caller-provided DEXTools chain id")
		file := fs.String("file", "", "saved response JSON file")
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() != 0 || *provider == "" || *file == "" {
			return errors.New("apis check: use --provider ID --file FILE [--mint MINT] [--query-id ID] [--chain-id ID]")
		}
		// Use a trusted local directory. Reject non-regular files (and final
		// symlinks) before opening so an ordinary FIFO path cannot block here.
		info, err := os.Lstat(*file)
		if err != nil || !info.Mode().IsRegular() || info.Size() > apicatalog.MaxResponseBytes {
			return errors.New("apis check: expected a regular saved response file up to 1 MiB")
		}
		f, err := os.Open(*file)
		if err != nil {
			return errors.New("apis check: saved response unavailable")
		}
		defer f.Close()
		opened, err := f.Stat()
		if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
			return errors.New("apis check: saved response file changed before opening")
		}
		data, err := io.ReadAll(io.LimitReader(f, apicatalog.MaxResponseBytes+1))
		if err != nil || len(data) > apicatalog.MaxResponseBytes {
			return errors.New("apis check: saved response unreadable or exceeds 1 MiB")
		}
		result, err := apicatalog.CheckResponse(*provider, *mint, *queryID, *chainID, data)
		if err != nil {
			return err
		}
		if err := enc.Encode(result); err != nil {
			return err
		}
		if !result.Accepted {
			return fmt.Errorf("apis check: response rejected: %s", result.Reason)
		}
		return nil
	default:
		return errors.New("apis: unknown operation; expected list, request, or check")
	}
}
