package model

import (
	"encoding/json"
	"testing"
)

func TestUnknownHolderEvidenceDoesNotExportAZeroClusterObservation(t *testing.T) {
	encoded, err := json.Marshal(BubbleReport{})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if _, present := fields["cluster_count"]; present {
		t.Fatal("unknown wallet linkage was exported as an observed cluster count")
	}
	for _, name := range []string{"top10_pct", "insider_pct", "max_cluster_pct", "holder_count"} {
		if string(fields[name]) != "null" {
			t.Errorf("missing %s must remain unknown, got %s", name, fields[name])
		}
	}
}
