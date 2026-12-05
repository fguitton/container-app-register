// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package register_test

import (
	"slices"
	"testing"

	"github.com/Privasys/container-app-register/internal/register"
)

// Two organisations holding one role are two parties: neither lists, nor
// withdraws, renews or reminds for, the other's invitations, administrator
// or not. Colleagues of one organisation are one party, as before.
func TestTwoFirmsOfOneRoleAreTwoParties(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), carPackWithOrganisations(t))
	recordOrganisations(t, h, "ORG-A", "ORG-B")
	join(t, h, "operator-1", "sub-a", register.InviteRequest{Role: "insurer", Organisation: "ORG-A"})
	join(t, h, "operator-1", "sub-b", register.InviteRequest{Role: "insurer", Organisation: "ORG-B"})
	join(t, h, "sub-a", "sub-a2", register.InviteRequest{Organisation: "ORG-A"})
	join(t, h, "sub-b", "sub-b2", register.InviteRequest{Organisation: "ORG-B"})
	adminA, memberA := h.principal("sub-a", "insurer"), h.principal("sub-a2", "insurer")
	adminB, memberB := h.principal("sub-b", "insurer"), h.principal("sub-b2", "insurer")

	h.tick()
	invA, _, err := h.reg.Invite(adminA, register.InviteRequest{Organisation: "ORG-A",
		To: &register.InviteRecipient{Email: "colleague-a@example.invalid", Name: "Colleague of A"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		sub  string
	}{{"B's administrator", "sub-b"}, {"a member of B", "sub-b2"}} {
		got, err := h.reg.Invites(h.principal(c.sub, "insurer"))
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(ids(got), invA.ID) {
			t.Errorf("%s lists firm A's invitation", c.name)
		}
	}
	h.tick()
	_, err = h.reg.RevokeInvite(memberB, invA.ID, "")
	refused(t, "a member of B withdrawing A's invitation", err)
	_, err = h.reg.ManualReminder(adminB, invA.ID)
	refused(t, "B's administrator reminding for A's invitation", err)
	h.tick()
	_, _, err = h.reg.Invite(adminB, register.InviteRequest{Organisation: "ORG-A", Renews: invA.ID})
	refused(t, "B's administrator renewing A's invitation", err)

	// A colleague of A who is not its administrator still lists it, with
	// its recipient, and may withdraw it.
	got, err := h.reg.Invites(memberA)
	if err != nil {
		t.Fatal(err)
	}
	var listed *register.Invite
	for _, inv := range got {
		if inv.ID == invA.ID {
			listed = inv
		}
	}
	if listed == nil || listed.To == nil || listed.To.Email != "colleague-a@example.invalid" {
		t.Fatalf("a colleague of A lists %+v", listed)
	}
	h.tick()
	if _, err := h.reg.RevokeInvite(memberA, invA.ID, ""); err != nil {
		t.Errorf("a colleague of A withdrawing A's invitation: %v", err)
	}
}

// For a role held personally, an invitation to an appointment is the
// party's whose scope holds the appointment: two people of one role invite
// to their own appointments, and neither sees the other's.
func TestAnAppointmentsInvitationIsItsScopesParty(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), carPackWithAppointments(t, func(doc map[string]any) {
		for _, r := range doc["roles"].([]any) {
			if role := r.(map[string]any); role["name"] == "fleet_manager" {
				role["held"] = "person"
			}
		}
	}))
	recordOrganisations(t, h, "ORG-NORTH", "ORG-SOUTH")
	join(t, h, "operator-1", "sub-north", register.InviteRequest{Role: "fleet_manager", Organisation: "ORG-NORTH"})
	join(t, h, "operator-1", "sub-south", register.InviteRequest{Role: "fleet_manager", Organisation: "ORG-SOUTH"})
	record(t, h, "record_fleet", map[string]any{"fleet_number": "F-1", "operator": "ORG-NORTH"})
	record(t, h, "record_fleet", map[string]any{"fleet_number": "F-2", "operator": "ORG-SOUTH"})
	record(t, h, "appoint_driver", map[string]any{"ref": "DA-1", "fleet_number": "F-1"})
	record(t, h, "appoint_driver", map[string]any{"ref": "DA-2", "fleet_number": "F-2"})
	north, err := as(t, h, "sub-north", "fleet_manager")
	if err != nil {
		t.Fatal(err)
	}
	south, err := as(t, h, "sub-south", "fleet_manager")
	if err != nil {
		t.Fatal(err)
	}
	h.tick()
	invN, _, err := h.reg.Invite(north, register.InviteRequest{Role: "designated_driver", Appointment: "DA-1"})
	if err != nil {
		t.Fatal(err)
	}
	h.tick()
	invS, _, err := h.reg.Invite(south, register.InviteRequest{Role: "designated_driver", Appointment: "DA-2"})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := h.reg.Invites(north); !slices.Equal(ids(got), []string{invN.ID}) {
		t.Errorf("the north manager lists %v", ids(got))
	}
	if got, _ := h.reg.Invites(south); !slices.Equal(ids(got), []string{invS.ID}) {
		t.Errorf("the south manager lists %v", ids(got))
	}
	h.tick()
	_, err = h.reg.RevokeInvite(south, invN.ID, "")
	refused(t, "a manager withdrawing an invitation to another's appointment", err)
}
