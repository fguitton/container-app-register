// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package register

import (
	"encoding/json"
	"fmt"

	"github.com/Privasys/container-app-register/internal/auth"
	"github.com/Privasys/container-app-register/internal/model"
	"github.com/Privasys/container-app-register/internal/store"
)

// Why a caller may read a proposal. A document comes back only to a reader
// who is not there only as an explorer.
const (
	readsAsDecider  = "decider"
	readsAsParty    = "party"
	readsAsRecord   = "record"
	readsAsExplorer = "explorer"
)

// proposalReader says why the caller may read a proposal, or "" when they
// may not. It admits those who decide it (the permission and the role the
// workflow names; approve:* for a workflow the pack no longer declares);
// its parties (the proposer, the counterparty, and members of the
// proposer's firm acting in the proposer's role); readers of its record,
// when the pack says so (proposals.record_readers); and, for the proposal
// but not its documents, the explorer, who reads the same ops in the log.
func (r *Register) proposalReader(tx *store.Tx, p *auth.Principal, task *model.Task) (string, error) {
	if task.Tenant != p.Tenant {
		return "", nil
	}
	if wf := r.pk.Workflow(task.Workflow); wf != nil {
		if p.CanOn(auth.PermApprove, wf.Name) && containsString(wf.ApproveRoles, p.Acting) {
			return readsAsDecider, nil
		}
	} else if p.CanOn(auth.PermApprove, "*") {
		return readsAsDecider, nil
	}
	if p.Sub == task.ProposerSub || (task.Counterparty != "" && p.Sub == task.Counterparty) {
		return readsAsParty, nil
	}
	if p.Acting == task.ProposerRole {
		same, err := r.proposersFirm(tx, p, task)
		if err != nil || same {
			return readsAsParty, err
		}
	}
	if r.pk.ProposalsReadByRecordReaders() {
		ok, err := r.readsProposalsRecord(tx, p, task)
		if err != nil || ok {
			return readsAsRecord, err
		}
	}
	if p.Can(auth.PermExplorer) {
		return readsAsExplorer, nil
	}
	return "", nil
}

// proposersFirm says whether the caller, acting in the proposer's role, is
// of the firm that filed: the organisation the proposal's transaction was
// stamped with, or for an older one the proposer's own.
func (r *Register) proposersFirm(tx *store.Tx, p *auth.Principal, task *model.Task) (bool, error) {
	firm, err := r.actingFirm(tx, p.Tenant, p.Sub, p.Acting)
	if err != nil || firm == "" {
		return false, err
	}
	filer := ""
	if task.TxID != "" {
		row, err := tx.QueryOne("SELECT envelope FROM `transactions` WHERE txid = " + store.Lit(task.TxID))
		if err != nil {
			return false, err
		}
		if row != nil {
			var env model.Envelope
			if json.Unmarshal(row.Bytes("envelope"), &env) == nil {
				filer = env.Author.Organisation
			}
		}
	}
	if filer == "" {
		if filer, err = r.singleOrganisation(tx, p.Tenant, task.ProposerSub); err != nil {
			return false, err
		}
	}
	return filer == firm, nil
}

// readsProposalsRecord says whether the caller may read the record a
// proposal is about: the class's read permission, and the record (or, for
// a proposal that creates one, its payload) within the caller's scope.
func (r *Register) readsProposalsRecord(tx *store.Tx, p *auth.Principal, task *model.Task) (bool, error) {
	class := r.pk.Class(task.Class)
	if class == nil || !p.CanOn(auth.PermRead, class.Name) {
		return false, nil
	}
	if task.ObjectID != "" {
		if _, err := r.headVersion(tx, class, task.ObjectID); err == nil {
			err := r.checkScope(tx, p, class, task.ObjectID)
			return err == nil, nil
		}
	}
	return r.inScope(tx, p, class, task.Payload)
}

// readableTask loads a proposal the caller may read, and says why. Any
// other id, in this tenant or not, gets the answer an unknown one does.
func (r *Register) readableTask(tx *store.Tx, p *auth.Principal, id string) (*model.Task, string, error) {
	task, err := r.taskByIDAs(tx, p, id)
	if err != nil {
		return nil, "", err
	}
	why, err := r.proposalReader(tx, p, task)
	if err != nil {
		return nil, "", err
	}
	if why == "" {
		return nil, "", fmt.Errorf("no proposal %s", id)
	}
	return task, why, nil
}

// EvidenceTask returns a proposal whose documents the caller may download:
// one they may read for a reason other than reading the log.
func (r *Register) EvidenceTask(p *auth.Principal, id string) (*model.Task, error) {
	var out *model.Task
	err := r.st.Do(func(tx *store.Tx) error {
		task, why, err := r.readableTask(tx, p, id)
		if err != nil {
			return err
		}
		if why == readsAsExplorer {
			return fmt.Errorf("no proposal %s", id)
		}
		out = task
		return nil
	})
	return out, err
}

// NamesReadableEvidence says whether a document is already named as
// evidence by a proposal in the caller's tenant that the caller may read
// (as a decider, a party or, where the pack says so, a reader of its
// record), or whose record the caller reads, which shows the digest
// anyway. Such a document may be named again by the caller: a council's
// document, filed on a task an agent reads, goes on into the agent's
// filing.
func (r *Register) NamesReadableEvidence(p *auth.Principal, digest string) (bool, error) {
	found := false
	err := r.st.Do(func(tx *store.Tx) error {
		rows, err := tx.Query("SELECT id FROM `tasks` WHERE tenant = " + store.Lit(p.Tenant) +
			" AND evidence LIKE " + store.Lit("%\""+digest+"\"%"))
		if err != nil {
			return err
		}
		for _, row := range rows {
			task, err := r.taskByIDAs(tx, p, row.Str("id"))
			if err != nil {
				return err
			}
			if !namesDigest(task, digest) {
				continue
			}
			why, err := r.proposalReader(tx, p, task)
			if err != nil {
				return err
			}
			if why != "" && why != readsAsExplorer {
				found = true
				return nil
			}
			if task.State == model.TaskApproved {
				if ok, err := r.readsProposalsRecord(tx, p, task); err != nil || ok {
					found = ok
					return err
				}
			}
		}
		return nil
	})
	return found, err
}

func namesDigest(task *model.Task, digest string) bool {
	for _, v := range task.Evidence {
		if d, _ := v.(string); d == digest {
			return true
		}
	}
	return false
}
