// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package register_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Privasys/container-app-register/internal/register"
)

func listedInvite(t *testing.T, h *harness, who, role, id string) *register.Invite {
	t.Helper()
	got, err := h.reg.Invites(h.principal(who, role))
	if err != nil {
		t.Fatal(err)
	}
	for _, inv := range got {
		if inv.ID == id {
			return inv
		}
	}
	t.Fatalf("%s does not list invitation %s", who, id)
	return nil
}

func TestTheIssuingPartyRemindsByHandOnceADay(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), carPackWithOrganisations(t))
	recordOrganisations(t, h, "ORG-NORTH", "ORG-SOUTH")
	join(t, h, "operator-1", "sub-north-1", register.InviteRequest{Role: "police", Organisation: "ORG-NORTH"})
	join(t, h, "operator-1", "sub-south-1", register.InviteRequest{Role: "police", Organisation: "ORG-SOUTH"})
	operator := h.principal("operator-1", "operator")
	h.tick()
	inv, secret, err := h.reg.Invite(operator, register.InviteRequest{Role: "insurer",
		To: &register.InviteRecipient{Email: "ana@example.invalid", Name: "Ana"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := listedInvite(t, h, "operator-1", "operator", inv.ID); got.RemindedAt != 0 {
		t.Errorf("a new invitation lists reminded_at %d", got.RemindedAt)
	}

	// Another party may not; a link has nobody to remind.
	_, err = h.reg.ManualReminder(h.principal("sub-north-1", "police"), inv.ID)
	refused(t, "another party reminding", err)
	h.tick()
	link, _, err := h.reg.Invite(operator, register.InviteRequest{Role: "insurer"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.reg.ManualReminder(operator, link.ID); err == nil || !strings.Contains(err.Error(), "nobody to remind") {
		t.Errorf("reminding a link: %v", err)
	}

	// Opening the reminder records nothing: a send that fails leaves the
	// invitation as it was.
	h.tick()
	due, err := h.reg.ManualReminder(operator, inv.ID)
	if err != nil || due.To.Email != "ana@example.invalid" || due.To.Secret != secret {
		t.Fatalf("the reminder opened as %+v %v", due, err)
	}
	if got := listedInvite(t, h, "operator-1", "operator", inv.ID); got.RemindedAt != 0 {
		t.Errorf("a reminder not sent moved reminded_at to %d", got.RemindedAt)
	}

	// Sent, it is recorded with the person as author.
	at := h.now.Unix()
	got, txn, err := h.reg.RecordManualReminder(operator, inv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.RemindedAt != at || txn.Envelope.Author.Sub != "operator-1" || txn.Envelope.Kind != "invite.remind" {
		t.Errorf("recorded %+v by %+v", got, txn.Envelope.Author)
	}
	if listed := listedInvite(t, h, "operator-1", "operator", inv.ID); listed.RemindedAt != at {
		t.Errorf("listed reminded_at %d, want %d", listed.RemindedAt, at)
	}

	// Not twice in a day; again the day after.
	h.now = h.now.Add(23 * time.Hour)
	if _, err := h.reg.ManualReminder(operator, inv.ID); err == nil || !strings.Contains(err.Error(), "less than a day ago") {
		t.Errorf("a second reminder the same day: %v", err)
	}
	if _, _, err := h.reg.RecordManualReminder(operator, inv.ID); err == nil {
		t.Error("a second reminder the same day was recorded")
	}
	h.now = h.now.Add(2 * time.Hour)
	if _, _, err := h.reg.RecordManualReminder(operator, inv.ID); err != nil {
		t.Errorf("a reminder the next day: %v", err)
	}

	// One sent by hand stands in for the register's own on day 7.
	h.now = h.now.Add(register.RemindAfter)
	if due, _ := h.reg.InviteReminders(); len(due) != 0 {
		t.Errorf("the register reminds again after a reminder by hand: %v", due)
	}

	// Finished, there is nobody left to remind.
	h.tick()
	if _, err := h.reg.RevokeInvite(operator, inv.ID, ""); err != nil {
		t.Fatal(err)
	}
	h.now = h.now.Add(2 * register.RemindAgainAfter)
	if _, err := h.reg.ManualReminder(operator, inv.ID); err == nil || !strings.Contains(err.Error(), "is not awaiting") {
		t.Errorf("reminding a withdrawn invitation: %v", err)
	}
}

// The register's own reminder shows on the listing too.
func TestTheDaySevenReminderIsListed(t *testing.T) {
	h := newHarness(t)
	h.tick()
	operator := h.principal("operator-1", "operator")
	inv, _, err := h.reg.CreateEmailedInvite(operator, "registrar", 14*24*time.Hour, register.InviteRecipient{Email: "late@example.invalid"})
	if err != nil {
		t.Fatal(err)
	}
	h.now = h.now.Add(register.RemindAfter + time.Hour)
	if err := h.reg.MarkReminded(inv.ID); err != nil {
		t.Fatal(err)
	}
	if got := listedInvite(t, h, "operator-1", "operator", inv.ID); got.RemindedAt != h.now.Unix() {
		t.Errorf("listed reminded_at %d, want %d", got.RemindedAt, h.now.Unix())
	}
}
