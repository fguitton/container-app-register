// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package register_test

import (
	"testing"

	"github.com/Privasys/container-app-register/internal/register"
)

// Personal fields on a list are scoped as the records are: a scoped reader
// gets them for the records in their scope, and no others are listed.
func TestListedPersonalFieldsFollowTheScope(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), carPackWithOrganisations(t))
	recordOrganisations(t, h, "ORG-NORTH", "ORG-SOUTH")
	join(t, h, "operator-1", "sub-north-1", register.InviteRequest{Role: "police", Organisation: "ORG-NORTH"})
	got, err := h.reg.ListObjects(h.principal("sub-north-1", "police"), register.ListFilter{Class: "owner", Fields: []string{"name"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Projection["reference"] != "ORG-NORTH" || got[0].Fields["name"] != "Organisation ORG-NORTH" {
		t.Fatalf("police of ORG-NORTH list %+v", got)
	}
}
