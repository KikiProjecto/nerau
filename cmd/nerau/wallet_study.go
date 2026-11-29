package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"sort"
	"strconv"

	"nerau/internal/walletstudy"
)

const (
	studyMaxFileBytes   = 8 << 20
	studyMaxTotalBytes  = 64 << 20
	studyMaxReportBytes = 16 << 20
)

// studyFileReader is deliberately not a provider or general path opener.
// Each implementation pins one explicit study directory for its lifetime.
type studyFileReader interface {
	Read(string) ([]byte, error)
	Close() error
}

type studyOpenFunc func(string) (studyFileReader, string, error)

func validStudyBasename(s string) bool {
	if len(s) == 0 || len(s) > 96 || !studyAlphaNum(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !studyAlphaNum(s[i]) && s[i] != '.' && s[i] != '_' && s[i] != '-' {
			return false
		}
	}
	return true
}

func studyAlphaNum(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

func studySHA(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func walletStudy(args []string, out io.Writer) error {
	return walletStudyWithOpener(args, out, openStudyFiles)
}

// walletStudyWithOpener keeps the file-only boundary testable without invoking
// config.Load, source constructors, a datastore, or an executor.
func walletStudyWithOpener(args []string, out io.Writer, open studyOpenFunc) error {
	fs := flag.NewFlagSet("wallet-study", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	manifestPath := fs.String("manifest", "", "local study manifest")
	if err := fs.Parse(args); err != nil || *manifestPath == "" || fs.NArg() != 0 {
		return errors.New("wallet-study: expected --manifest FILE")
	}
	files, name, err := open(*manifestPath)
	if err != nil {
		return errors.New("wallet-study: study directory unavailable")
	}
	defer files.Close()
	manifestBytes, err := files.Read(name)
	if err != nil {
		return errors.New("wallet-study: manifest unavailable")
	}
	manifest, err := walletstudy.DecodeManifest(manifestBytes)
	if err != nil {
		return errors.New("wallet-study: invalid manifest")
	}
	seen := map[string]bool{name: true}
	refs := append([]walletstudy.FileRef{manifest.Policy}, manifest.Captures...)
	refs = append(refs, manifest.Candidates...)
	for _, ref := range refs {
		if !validStudyBasename(ref.Path) || seen[ref.Path] {
			return errors.New("wallet-study: invalid or repeated file reference")
		}
		seen[ref.Path] = true
	}
	read := func(ref walletstudy.FileRef) ([]byte, error) {
		data, err := files.Read(ref.Path)
		if err != nil || studySHA(data) != ref.SHA256 {
			return nil, errors.New("wallet-study: evidence unavailable or changed")
		}
		return data, nil
	}
	policyBytes, err := read(manifest.Policy)
	if err != nil {
		return err
	}
	policy, err := walletstudy.DecodePolicy(policyBytes)
	if err != nil || policy.StudyID != manifest.StudyID {
		return errors.New("wallet-study: invalid policy")
	}
	captures := make(map[string]bool, len(manifest.Captures))
	for _, ref := range manifest.Captures {
		if _, err := read(ref); err != nil {
			return err
		}
		captures[ref.SHA256] = true
	}
	reports := make([]walletstudy.Report, 0, len(manifest.Candidates))
	wallets := make(map[string]bool, len(manifest.Candidates))
	counts := map[string]int{"qualified": 0, "unqualified": 0, "unknown": 0}
	for _, ref := range manifest.Candidates {
		data, err := read(ref)
		if err != nil {
			return err
		}
		report, err := walletstudy.Evaluate(policy, data, captures)
		if err != nil {
			return errors.New("wallet-study: invalid candidate evidence")
		}
		if wallets[report.Wallet] {
			return errors.New("wallet-study: repeated candidate wallet")
		}
		wallets[report.Wallet] = true
		counts[report.Status]++
		reports = append(reports, report)
	}
	sort.Slice(reports, func(i, j int) bool { return reports[i].Wallet < reports[j].Wallet })
	result := struct {
		Schema                 string               `json:"schema"`
		StudyID                string               `json:"study_id"`
		ManifestSHA256         string               `json:"manifest_sha256"`
		PolicySHA256           string               `json:"policy_sha256"`
		Synthetic              bool                 `json:"synthetic"`
		WalletCount            string               `json:"wallet_count"`
		Qualified              string               `json:"qualified"`
		Unqualified            string               `json:"unqualified"`
		Unknown                string               `json:"unknown"`
		LiveChainAuthenticated bool                 `json:"live_chain_authenticated"`
		ActivationEligible     bool                 `json:"activation_eligible"`
		PaperReviewEligible    bool                 `json:"paper_review_eligible"`
		Reports                []walletstudy.Report `json:"reports"`
	}{
		Schema: "nerau-wallet-study-report-v1", StudyID: manifest.StudyID,
		ManifestSHA256: studySHA(manifestBytes), PolicySHA256: manifest.Policy.SHA256,
		Synthetic: policy.Synthetic, WalletCount: strconv.Itoa(len(reports)),
		Qualified: strconv.Itoa(counts["qualified"]), Unqualified: strconv.Itoa(counts["unqualified"]),
		Unknown: strconv.Itoa(counts["unknown"]), Reports: reports,
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil || len(encoded)+1 > studyMaxReportBytes {
		return errors.New("wallet-study: report exceeds output budget")
	}
	encoded = append(encoded, '\n')
	n, err := out.Write(encoded)
	if err != nil || n != len(encoded) {
		return errors.New("wallet-study: report write failed")
	}
	return nil
}
