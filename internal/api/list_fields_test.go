// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Privasys/container-app-register/internal/auth"
)

// A list asks for a personal field with fields=: a reader cleared for
// personal data gets it on each record, as reading the record would show
// them; a reader who is not gets the same list without it. A field that is
// not personal is refused: it is a projection already, or not listed.
func TestAListCarriesPersonalFieldsForClearedReaders(t *testing.T) {
	ts, srv, reg := newTestServer(t)
	srv.Ready(reg, auth.DevVerifier{})
	auditorToken := "dev:auditor-1:Auditor:register:auditor"

	status, body := get(t, ts, "/api/v1/records?class=owner&fields=name", registrarToken)
	if status != http.StatusOK {
		t.Fatalf("registrar = %d %v", status, body)
	}
	records, _ := body["records"].([]any)
	if len(records) == 0 {
		t.Fatal("no owners listed")
	}
	for _, rec := range records {
		fields, _ := rec.(map[string]any)["fields"].(map[string]any)
		if name, _ := fields["name"].(string); name == "" {
			t.Errorf("the registrar's list carries no name: %v", rec)
		}
	}

	status, body = get(t, ts, "/api/v1/records?class=owner&fields=name", auditorToken)
	if status != http.StatusOK {
		t.Fatalf("auditor = %d %v", status, body)
	}
	plain, _ := body["records"].([]any)
	if len(plain) != len(records) {
		t.Errorf("the auditor lists %d owners, the registrar %d", len(plain), len(records))
	}
	for _, rec := range plain {
		if _, ok := rec.(map[string]any)["fields"]; ok {
			t.Errorf("a reader not cleared for personal data reads %v", rec)
		}
	}

	status, body = get(t, ts, "/api/v1/records?class=owner&fields=reference", registrarToken)
	if status != http.StatusBadRequest || !strings.Contains(body["error"].(string), "not a personal field") {
		t.Errorf("a field that is not personal = %d %v", status, body)
	}
}
