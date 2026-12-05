// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package register_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Privasys/container-app-register/internal/model"
	"github.com/Privasys/container-app-register/internal/register"
)

func TestARenewalIsLinkedToTheInvitationItReplaces(t *testing.T) {
	h := newHarnessWith(t, t.TempDir(), carPackWithOrganisations(t))
	recordOrganisations(t, h, "ORG-NORTH", "ORG-SOUTH")
	join(t, h, "operator-1", "sub-north-1", register.InviteRequest{Role: "police", Organisation: "ORG-NORTH"})
	join(t, h, "operator-1", "sub-south-1", register.InviteRequest{Role: "police", Organisation: "ORG-SOUTH"})
	admin := h.principal("sub-north-1", "police")
	operator := h.principal("operator-1", "operator")

	// An expired invitation, renewed: the old one stays expired.
	h.tick()
	expired, _, err := h.reg.Invite(admin, register.InviteRequest{Organisation: "ORG-NORTH", ValidFor: 24 * time.Hour,
		To: &register.InviteRecipient{Email: "late@example.invalid"}})
	if err != nil {
		t.Fatal(err)
	}
	h.now = h.now.Add(25 * time.Hour)
	renewal, _, err := h.reg.Invite(admin, register.InviteRequest{Organisation: "ORG-NORTH", Renews: expired.ID,
		To: &register.InviteRecipient{Email: "late@example.invalid"}})
	if err != nil {
		t.Fatal(err)
	}
	if renewal.Renews != expired.ID {
		t.Errorf("the renewal answers renews %q", renewal.Renews)
	}
	old := listedInvite(t, h, "sub-north-1", "police", expired.ID)
	if old.Status != "expired" || old.RenewedBy != renewal.ID {
		t.Errorf("the renewed invitation lists %+v", old)
	}
	if got := listedInvite(t, h, "sub-north-1", "police", renewal.ID); got.Renews != expired.ID || got.Status != "open" {
		t.Errorf("the renewal lists %+v", got)
	}

	// Renewed once only.
	h.tick()
	if _, _, err := h.reg.Invite(admin, register.InviteRequest{Organisation: "ORG-NORTH", Renews: expired.ID}); err == nil ||
		!strings.Contains(err.Error(), "already renewed") {
		t.Errorf("a second renewal of the same invitation: %v", err)
	}

	// An open invitation, renewed: withdrawn by the same transaction.
	h.tick()
	second, _, err := h.reg.Invite(admin, register.InviteRequest{Organisation: "ORG-NORTH", Renews: renewal.ID,
		To: &register.InviteRecipient{Email: "right@example.invalid"}})
	if err != nil {
		t.Fatal(err)
	}
	old = listedInvite(t, h, "sub-north-1", "police", renewal.ID)
	if old.Status != "revoked" || old.RenewedBy != second.ID || old.RevokedReason != "Renewed." || old.To != nil {
		t.Errorf("the open invitation renewed lists %+v", old)
	}
	entries, err := h.reg.Log(operator, register.LogFilter{RefType: model.RefRelates, Target: "invite:" + second.ID})
	if err != nil || len(entries) != 1 {
		t.Fatalf("the renewal's transactions: %d %v", len(entries), err)
	}
	env := entries[0].Envelope
	if env.Kind != model.KindInviteCreate || !slices.Contains(env.Refs, model.Ref{Type: model.RefRelates, Target: "invite:" + renewal.ID}) ||
		!strings.Contains(env.Body(), "withdrawn by the same commit") {
		t.Errorf("the renewal was recorded as %s %v %q", env.Kind, env.Refs, env.Body())
	}

	// Another party's, a used one, or a different invitation: refused.
	// "Another party" is issuedByParty's: today a role, so a second firm
	// holding police is not one until RG12 makes the firm part of it.
	h.tick()
	_, _, err = h.reg.Invite(operator, register.InviteRequest{Organisation: "ORG-NORTH", Renews: second.ID})
	refused(t, "another party renewing", err)
	h.tick()
	used, secret, err := h.reg.Invite(admin, register.InviteRequest{Organisation: "ORG-NORTH"})
	if err != nil {
		t.Fatal(err)
	}
	h.tick()
	if _, _, err := h.reg.RedeemInvite("gov", "sub-north-2", used.ID, secret); err != nil {
		t.Fatal(err)
	}
	h.tick()
	if _, _, err := h.reg.Invite(admin, register.InviteRequest{Organisation: "ORG-NORTH", Renews: used.ID}); err == nil ||
		!strings.Contains(err.Error(), "nothing to renew") {
		t.Errorf("renewing a used invitation: %v", err)
	}
	h.tick()
	if _, _, err := h.reg.Invite(operator, register.InviteRequest{Role: "insurer", Organisation: "ORG-NORTH", Renews: second.ID}); err == nil {
		t.Error("a renewal for another role was accepted")
	}
	// A refused renewal changed nothing.
	if got := listedInvite(t, h, "sub-north-1", "police", second.ID); got.Status != "open" || got.RenewedBy != "" {
		t.Errorf("after refused renewals the invitation lists %+v", got)
	}
}
