// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Privasys/container-app-register/internal/auth"
	"github.com/Privasys/container-app-register/internal/drafts"
)

// A filing sent back for more information is filed again with a note in
// the filer's words; the reviewer reads it on the proposal. For a personal
// class (an owner) the note is sealed with the proposal: the ledger's
// message does not repeat it, and it goes with the proposal's key.
func TestAResubmissionCarriesTheFilersNote(t *testing.T) {
	ts, srv, reg := newTestServer(t)
	srv.TrustSession = true
	store, err := drafts.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv.Drafts = store
	for sub, role := range map[string]string{"sub-clerk": "clerk", "sub-registrar": "registrar"} {
		if _, err := reg.BootstrapMember(sub, role); err != nil {
			t.Fatal(err)
		}
	}
	srv.Ready(reg, auth.DevVerifier{})

	file := func(workflow, payload, body string) string {
		t.Helper()
		status, out := call(t, ts, http.MethodPost, "/api/v1/drafts", "sub-clerk",
			`{"workflow":"`+workflow+`","title":"A filing","payload":`+payload+`}`)
		if status != http.StatusOK {
			t.Fatalf("create: %d %v", status, out)
		}
		id := out["draft"].(map[string]any)["id"].(string)
		evidence := `{}`
		if workflow == "first_registration" {
			evidence = `{"proof_of_conformity":"` + strings.Repeat("a", 64) + `"}`
		}
		status, out = call(t, ts, http.MethodPost, "/api/v1/drafts/"+id+"/submit", "sub-clerk", `{"revision":1,"body":`+body+`,"evidence":`+evidence+`}`)
		if status != http.StatusOK {
			t.Fatalf("submit: %d %v", status, out)
		}
		return out["task"].(map[string]any)["id"].(string)
	}
	vehicle := func(colour string) string {
		return `{"vin":"VF3CCHMZ3PT000098","make":"Peugeot","model":"208","year":2024,"colour":"` + colour +
			`","fuel":"petrol","engine_cc":1199,"first_registration":"2024-06-01","plate":"ZZ-998-ZZ"}`
	}
	first := file("first_registration", vehicle("blue"), `""`)
	if status, out := call(t, ts, http.MethodPost, "/api/v1/tasks/"+first+"/return", "sub-registrar",
		`{"reason":"The colour looks wrong."}`); status != http.StatusOK {
		t.Fatalf("return: %d %v", status, out)
	}
	note := "Corrected the colour to red, as on the certificate."
	second := file("first_registration", vehicle("red"), `"`+note+`"`)

	status, task := call(t, ts, http.MethodGet, "/api/v1/tasks/"+second, "sub-registrar", "")
	if status != http.StatusOK || task["note"] != note {
		t.Fatalf("the reviewer reads %d %v", status, task)
	}
	if _, earlier := call(t, ts, http.MethodGet, "/api/v1/tasks/"+first, "sub-registrar", ""); earlier["note"] != nil {
		t.Error("the first filing, filed without one, has a note")
	}
	sealedNote := "The owner asked to be written to in French."
	owner := file("register_owner", `{"kind":"company","country":"FR","name":"Dupont Holdings","reference":"QH-0001"}`, `"`+sealedNote+`"`)
	status, log := call(t, ts, http.MethodGet, "/api/v1/log?ref_type=relates&target="+owner, "sub-registrar", "")
	if status != http.StatusOK || len(log["transactions"].([]any)) == 0 {
		t.Fatalf("log: %d %v", status, log)
	}
	for _, e := range log["transactions"].([]any) {
		msg := e.(map[string]any)["envelope"].(map[string]any)["message"].(string)
		if strings.Contains(msg, "French") {
			t.Errorf("the ledger repeats the sealed note: %q", msg)
		}
	}
	// Approved under policy at once, the proposal's key is gone, and the
	// sealed note with it.
	if _, decided := call(t, ts, http.MethodGet, "/api/v1/tasks/"+owner, "sub-registrar", ""); decided["note"] != nil || decided["redacted"] != true {
		t.Errorf("a decided personal proposal shows %v", decided)
	}

	long := strings.Repeat("x", 2001)
	status, out := call(t, ts, http.MethodPost, "/api/v1/drafts", "sub-clerk",
		`{"workflow":"register_owner","payload":{"kind":"company","country":"FR","name":"Other","reference":"QH-0002"}}`)
	if status != http.StatusOK {
		t.Fatal(out)
	}
	id := out["draft"].(map[string]any)["id"].(string)
	if status, _ := call(t, ts, http.MethodPost, "/api/v1/drafts/"+id+"/submit", "sub-clerk", `{"revision":1,"body":"`+long+`"}`); status != http.StatusBadRequest {
		t.Errorf("a note of 2,001 characters answered %d", status)
	}
}
