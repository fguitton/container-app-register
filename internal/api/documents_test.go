// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package api

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Privasys/container-app-register/internal/auth"
)

// A document comes back only through a proposal the caller may see that
// names it in its evidence: the Registrar reads the instrument of the
// application in front of them, and nothing else.
func TestDocumentReadThroughItsProposal(t *testing.T) {
	ts, srv, reg := newTestServer(t)
	srv.Ready(reg, auth.DevVerifier{})
	srv.Documents = t.TempDir()
	clerkToken := "dev:clerk-1:Clerk:register:clerk"

	content := "%PDF-1.4 a certificate of conformity\n"
	_, uploaded := post(t, ts, "/api/v1/documents", clerkToken, content)
	digest, _ := uploaded["digest"].(string)
	if len(digest) != 64 {
		t.Fatalf("upload: %v", uploaded)
	}
	proposal := `{"payload":{"vin":"VF3CCHMZ3PT000098","make":"Peugeot","model":"208",
	  "year":2024,"colour":"red","fuel":"petrol","engine_cc":1199,
	  "first_registration":"2024-06-01","plate":"ZZ-998-ZZ"},
	  "evidence":{"proof_of_conformity":"` + digest + `"}}`
	status, body := post(t, ts, "/api/v1/workflows/first_registration/propose", clerkToken, proposal)
	if status != http.StatusOK {
		t.Fatalf("propose = %d (%v)", status, body)
	}
	taskID, _ := body["task"].(map[string]any)["id"].(string)

	fetch := func(path string) (int, http.Header, string) {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+registrarToken)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header, string(b)
	}

	status, h, got := fetch("/api/v1/documents/" + digest + "?task=" + taskID)
	if status != http.StatusOK || got != content {
		t.Fatalf("download = %d %q", status, got)
	}
	if !strings.Contains(h.Get("Content-Disposition"), `filename="proof_of_conformity.pdf"`) || h.Get("Content-Type") != "application/pdf" {
		t.Errorf("headers: %v", h)
	}
	if status, _, _ := fetch("/api/v1/documents/" + digest); status == http.StatusOK {
		t.Error("a document was served without its proposal")
	}
	if status, _, _ := fetch("/api/v1/documents/" + strings.Repeat("b", 64) + "?task=" + taskID); status == http.StatusOK {
		t.Error("a document the proposal does not name was served")
	}
	if status, _, _ := fetch("/api/v1/documents/" + digest + "?task=nope"); status == http.StatusOK {
		t.Error("a document was served through a proposal that does not exist")
	}
}

// Another member of the tenant, who neither filed nor decides the proposal,
// gets the answers an unknown proposal and an unknown document get, even
// though they read the class; with proposals.record_readers they read both.
func TestADocumentIsNotServedToAnUnrelatedMember(t *testing.T) {
	for _, recordReaders := range []bool{false, true} {
		ts, srv, reg := newTestServerWith(t, func(pack map[string]any) {
			if recordReaders {
				pack["proposals"] = map[string]any{"record_readers": true}
			}
		})
		srv.Ready(reg, auth.DevVerifier{})
		srv.Documents = t.TempDir()
		clerkToken := "dev:clerk-1:Clerk:register:clerk"
		content := "%PDF-1.4 a certificate of conformity\n"
		_, uploaded := post(t, ts, "/api/v1/documents", clerkToken, content)
		digest, _ := uploaded["digest"].(string)
		proposal := `{"payload":{"vin":"VF3CCHMZ3PT000098","make":"Peugeot","model":"208",
		  "year":2024,"colour":"red","fuel":"petrol","engine_cc":1199,
		  "first_registration":"2024-06-01","plate":"ZZ-998-ZZ"},
		  "evidence":{"proof_of_conformity":"` + digest + `"}}`
		status, body := post(t, ts, "/api/v1/workflows/first_registration/propose", clerkToken, proposal)
		if status != http.StatusOK {
			t.Fatalf("propose = %d (%v)", status, body)
		}
		taskID, _ := body["task"].(map[string]any)["id"].(string)

		fetch := func(token, path string) (int, string) {
			req, _ := http.NewRequest(http.MethodGet, ts.URL+path, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			return resp.StatusCode, string(b)
		}
		for _, c := range []struct {
			name  string
			token string
			reads bool
		}{
			{"another clerk, who reads vehicles", "dev:clerk-2:Clerk:register:clerk", recordReaders},
			{"the police, who read vehicles", "dev:police-1:Police:register:police", recordReaders},
		} {
			status, got := fetch(c.token, "/api/v1/tasks/"+taskID)
			if c.reads != (status == http.StatusOK) {
				t.Errorf("record readers %v: %s reading the proposal = %d %s", recordReaders, c.name, status, got)
			}
			if !c.reads && (status != http.StatusNotFound || !strings.Contains(got, "no proposal "+taskID)) {
				t.Errorf("%s: %d %s, want the unknown proposal's answer", c.name, status, got)
			}
			status, got = fetch(c.token, "/api/v1/documents/"+digest+"?task="+taskID)
			if c.reads != (status == http.StatusOK) {
				t.Errorf("record readers %v: %s downloading = %d %s", recordReaders, c.name, status, got)
			}
			if !c.reads && (status != http.StatusNotFound || !strings.Contains(got, "no document "+digest)) {
				t.Errorf("%s: %d %s, want the unknown document's answer", c.name, status, got)
			}
		}
	}
}

// A proposal names only a document its proposer, or their organisation,
// uploaded, or one a proposal they may read already names. Another clerk
// who learnt the digest is refused, without being told it exists.
func TestEvidenceNamesOnlyADocumentItsProposerMayName(t *testing.T) {
	ts, srv, reg := newTestServer(t)
	srv.Ready(reg, auth.DevVerifier{})
	srv.Documents = t.TempDir()
	clerkToken := "dev:clerk-1:Clerk:register:clerk"
	otherToken := "dev:clerk-2:Clerk:register:clerk"
	_, uploaded := post(t, ts, "/api/v1/documents", clerkToken, "%PDF-1.4 a certificate of conformity\n")
	digest, _ := uploaded["digest"].(string)
	proposal := func(digest, plate string) string {
		return `{"payload":{"vin":"VF3CCHMZ3PT0000` + plate[:2] + `","make":"Peugeot","model":"208",
		  "year":2024,"colour":"red","fuel":"petrol","engine_cc":1199,
		  "first_registration":"2024-06-01","plate":"` + plate + `"},
		  "evidence":{"proof_of_conformity":"` + digest + `"}}`
	}
	status, body := post(t, ts, "/api/v1/workflows/first_registration/propose", otherToken, proposal(digest, "AA-111-AA"))
	if status != http.StatusForbidden || !strings.Contains(body["error"].(string), "upload it first") {
		t.Errorf("another clerk naming it = %d %v", status, body)
	}
	unknown := strings.Repeat("c", 64)
	status, body2 := post(t, ts, "/api/v1/workflows/first_registration/propose", otherToken, proposal(unknown, "AB-111-AA"))
	if status != http.StatusForbidden || body2["error"] != strings.Replace(body["error"].(string), digest, unknown, 1) {
		t.Errorf("an unknown document answers otherwise: %d %v", status, body2)
	}
	if status, body := post(t, ts, "/api/v1/workflows/first_registration/propose", clerkToken, proposal(digest, "BB-222-BB")); status != http.StatusOK {
		t.Fatalf("the uploader naming it = %d %v", status, body)
	}
	if status, body := post(t, ts, "/api/v1/workflows/first_registration/propose", registrarToken, proposal(digest, "CC-333-CC")); status != http.StatusOK {
		t.Errorf("the registrar, who reads a proposal naming it = %d %v", status, body)
	}
	if status, _ := post(t, ts, "/api/v1/workflows/first_registration/propose", otherToken, proposal(digest, "DD-444-DD")); status == http.StatusOK {
		t.Error("another clerk named it once it was filed")
	}
}
