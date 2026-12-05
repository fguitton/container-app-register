// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package register_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Privasys/container-app-register/internal/register"
)

// carPackWithFirmClerks is carPackWithOrganisations with clerks held by
// organisations, so a filing is a firm's; recordReaders sets the pack's
// proposals.record_readers.
func carPackWithFirmClerks(t *testing.T, recordReaders bool) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(carPackWithOrganisations(t), &doc); err != nil {
		t.Fatal(err)
	}
	for _, r := range doc["roles"].([]any) {
		if role := r.(map[string]any); role["name"] == "clerk" {
			role["held"] = "organisation"
		}
	}
	if recordReaders {
		doc["proposals"] = map[string]any{"record_readers": true}
	}
	out, _ := json.Marshal(doc)
	return out
}

func fileFirstRegistration(t *testing.T, h *harness, sub string) string {
	t.Helper()
	h.tick()
	out, err := h.reg.Propose(h.principal(sub, "clerk"), "first_registration", register.ProposeRequest{
		Payload: map[string]any{"vin": "VF3CCHMZ3PT000098", "make": "Peugeot", "model": "208",
			"year": float64(2024), "colour": "red", "fuel": "petrol", "engine_cc": float64(1199),
			"first_registration": "2024-06-01", "plate": "ZZ-998-ZZ"},
		Evidence: map[string]string{"proof_of_conformity": strings.Repeat("a", 64)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.Task.ID
}

// A proposal is read by those who decide it and by the firm that filed it.
// Another firm of the same role, and a reader of the class, get the answer
// an unknown proposal gets; the explorer, who reads the same in the log,
// reads it but downloads none of its documents.
func TestAProposalIsReadByItsDecidersAndItsFirm(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), carPackWithFirmClerks(t, false))
	recordOrganisations(t, h, "ORG-A", "ORG-B")
	join(t, h, "operator-1", "clerk-a", register.InviteRequest{Role: "clerk", Organisation: "ORG-A"})
	join(t, h, "operator-1", "clerk-b", register.InviteRequest{Role: "clerk", Organisation: "ORG-B"})
	join(t, h, "clerk-a", "clerk-a2", register.InviteRequest{Organisation: "ORG-A"})
	id := fileFirstRegistration(t, h, "clerk-a")

	for _, c := range []struct {
		name     string
		sub      string
		role     string
		reads    bool
		download bool
	}{
		{"the proposer", "clerk-a", "clerk", true, true},
		{"a colleague of the filing firm", "clerk-a2", "clerk", true, true},
		{"the registrar, who decides it", "registrar-1", "registrar", true, true},
		{"a clerk of another firm", "clerk-b", "clerk", false, false},
		{"the insurer, who reads vehicles", "insurer-1", "insurer", false, false},
		{"the explorer", "dpo-1", "dpo", true, false},
	} {
		task, err := h.reg.Task(h.principal(c.sub, c.role), id)
		if c.reads && (err != nil || task.ID != id) {
			t.Errorf("%s reading it: %v", c.name, err)
		}
		if !c.reads && (err == nil || err.Error() != "no proposal "+id) {
			t.Errorf("%s reading it: got %v, want no proposal", c.name, err)
		}
		_, err = h.reg.EvidenceTask(h.principal(c.sub, c.role), id)
		if c.download != (err == nil) {
			t.Errorf("%s reaching its documents: %v", c.name, err)
		}
	}
}

// With proposals.record_readers, whoever may read the record a proposal is
// about reads it and its documents too.
func TestRecordReadersReadProposalsWhenThePackSays(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), carPackWithFirmClerks(t, true))
	recordOrganisations(t, h, "ORG-A", "ORG-B")
	join(t, h, "operator-1", "clerk-a", register.InviteRequest{Role: "clerk", Organisation: "ORG-A"})
	id := fileFirstRegistration(t, h, "clerk-a")
	if _, err := h.reg.EvidenceTask(h.principal("insurer-1", "insurer"), id); err != nil {
		t.Errorf("a reader of vehicles reaching the documents: %v", err)
	}
	if _, err := h.reg.Task(h.principal("citizen-1", "citizen"), id); err != nil {
		t.Errorf("a citizen, who reads vehicles: %v", err)
	}
}
