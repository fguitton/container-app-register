# DAR asks: proposed register changes

Working proposals for the register changes the DAR (Data Asset Register)
redesign asks for, after the walkthrough of 3 December 2026. Each ask is
one commit on `feat/dar-api-asks`, cut from `v0.3.50` (the version the DAR
web app pins), so each can be reviewed, discussed and taken or left on its
own. **Nothing here is pushed or sent to Privasys yet.**

Sources, in the DAR repository under
`docs/design/directions/walkthrough-2026-12/spec/`: `register.md` (the asks
RG1–RG20), `register-feasibility.md` (fit, size, suggested order, what not
to ask), `decisions.md` and `questions-for-the-client.md` (the client
decisions D…, with their defaults), `api-revisit.md` (the web app changes
C… each ask unlocks), `security-drafts/RG10.md` and `RG12.md`.

Rules followed:
- One ask per commit; `go test ./...` passes after each.
- Where an ask depends on a client decision, the commit implements the
  recorded **default** and keeps the choice in one place (a permission the
  pack grants, a constant), so the other option is a small change.
- `DEVIATION:` marks, in the commit body and below, where the register can
  reasonably offer something materially different from what the spec
  agreed, to evaluate with the client.
- RG10 and RG12 are access-control concerns. The register's `SECURITY.md`
  asks that such gaps go to Privasys privately (security@privasys.org), not
  in a public issue. Their commits here are proposals for that private
  thread.

## Status

| Ask | What | Commit | API added | Decision default taken | Unlocks (web app) | Status | Deviation |
|---|---|---|---|---|---|---|---|
| RG1 | Members read their organisation's people | `feat(organisations): Let every member read their organisation's people` | `GET /api/v1/organisations/{key}/members` open to every member of the organisation (read only); new permission `organisation_members` (every organisation, read only) | D3 = A (the office reads only its own people): the register offers `organisation_members`, and the DAR pack does not grant it until D3 says B/C (PK13) | C3.6, C3.15, C3.17, C4.8, C4.11, C9.12; C2.12, C5.10, C7.11 also wait on RG2 | Proposed | — |
| RG7 | Names for a draft's `created_by`/`updated_by` and an invitation's `created_by` | `feat(members): Name who saved a draft and who issued an invitation` | `created_by_display`, `updated_by_display` on `GET /api/v1/drafts` and `GET /api/v1/drafts/{id}`; `created_by_display` on `GET /api/v1/invites` (issuing party and cleared oversight, as `used_by_display`); `Register.DisplayNames` | — | C4.9, C8.13 | Proposed. When RG19's paged drafts list lands, it takes the same `withNames` | — |
| RG15 | Date, author and reason of a withdrawal | `feat(invites): Keep when, by whom and why an invitation was withdrawn` | `DELETE /api/v1/invites/{id}` takes an optional `reason` (≤ 255, query or JSON body); the invitation lists `revoked_at`, `revoked_by`, `revoked_reason`, `revoked_by_display`; the transaction carries the reason and relates to `invite:<id>`; side table `invite_revocations` | — (D46's 14 days after withdrawal can now count from `revoked_at`) | C3.20 | Proposed. Withdrawals made before the change carry no date (not backfilled) | — |
| RG3 (parts 1–2) | Show when an invitation was reminded; remind by hand | `feat(invites): Show when an invitation was reminded, and remind by hand` | `reminded_at` on emailed invitations in `GET /api/v1/invites`; `POST /api/v1/invites/{id}/remind` for the issuing party, while open, once a day (429 otherwise), recorded as `invite.remind` with the person as author only after the sender took it; answers `{invite, transaction}` | — | C3.12 (Reminded), C7.12 (Reminded, Send a reminder) | Proposed. Part 3 (delivery) not asked | Until RG12 (closed by the RG12 commit), another firm of the same role could remind. No `manual_reminders` count (not in the acceptance; a side table if wanted) |
| RG4 (first half) | Membership transactions carry their organisation | `feat(organisations): Relate every membership change to its organisation` | Refs `relates organisation:<key>` on `invite.create`/`invite.revoke`/`invite.redeem` into an organisation, `affiliation.admin`, removal from an organisation and withdrawal of an organisation role; `relates invite:<id>` on every invitation transaction (create, revoke, redeem, remind). Readable today by `explorer` through `GET /api/v1/log?ref_type=relates&target=organisation:<key>` | D28 open (default: no firm history). Not needed for the refs; the reader is the second half | (none yet: C2.16 and C9.9 need the second half) | Proposed. Second half: see the next row. History accumulates from the release; no backfill | — |
| RG4 (second half) | An organisation's history, laid out to read | `feat(organisations): Lay out an organisation's membership history` | `GET /api/v1/organisations/{key}/history?limit=&offset=` → `{entries: [{txid, kind, at, summary, author, actor, invite}]}`, newest first, from the RG4 refs; `actor` by the `history_actors` rule. Readers: `explorer` and `organisation_members` for any organisation; its own people per the pack's `organisations.history` (`"admins"`, `"members"`, absent = none) | D28 default (no firm history): the DAR pack leaves `organisations.history` absent, so only the office (explorer) reads it. D28 = A is `"admins"` or `"members"` | C2.16, C9.9 | Proposed. Lists only changes made after the RG4 refs (no backfill) | D28 B (naming the office only) and C (colleagues only) are not built: under A the actor rule already decides names. B would hide `actor` for authors outside the organisation; a few lines if chosen |
| RG16 | Link a renewal to the invitation it replaces | `feat(invites): Link a renewal to the invitation it replaces` | `renews` on `POST /api/v1/invites`; one transaction withdraws the old one if still open (reason "Renewed.") and issues the new one, relating to both; `renews` and `renewed_by` on `GET /api/v1/invites`; side table `invite_renewals` | — (RG2 option C not taken: the address is given again) | C3.19 | Proposed. Same role, organisation and appointment only; a used or already renewed invitation is refused | DEVIATION until RG12 (closed by the RG12 commit, which comes after it on this branch) |
| RG17 | The office names a firm's administrator | `feat(organisations): Let an overseeing role name a firm's administrator` | `POST /api/v1/organisations/{key}/admins` takes `reason`; a role with the new permission `organisation_admins` that manages every role the organisation holds may name (not stand down) an administrator, with a mandatory reason, recorded as `affiliation.admin` relating to the organisation | D27 = A (the service operator, at the office's request): the DAR pack does not grant `organisation_admins` until D27 says B | C9 (a firm whose administrator has gone; no C number in api-revisit) | Proposed | **DEVIATION (shape)**: the spec let `members:<role>` itself allow it; here it also needs `organisation_admins`, so that D27 stays a pack grant and `members:<role>` keeps meaning what it means today |
| RG2 (option B) | Joined people's profile email on members lists | `feat(organisations): Show joined people's emails where the pack says` | `email` on `GET /api/v1/organisations/{key}/members` when the pack sets `organisations.member_emails`, to the organisation's administrators and to a role with the new permission `member_emails`, both `pii`; from the sealed profile (`SeeIdentity`), so erasure removes it | D2 = A (emails only where a record holds one): the DAR pack leaves `member_emails` off. D2 = B is the flag plus `member_emails` granted to the registrar. D2 = C (keep finished invitations' addresses, switch 2) not built | C2.12, C5.10, C7.11 (with RG1) | Proposed | Appointment holders (stewards, Data Enforcer) are not covered: they are not an organisation's members. A small follow-up on the appointment list if the client wants them |
| RG20 | Count each held role's work without switching | `feat(workflows): Count the work waiting under each held role` | `GET /api/v1/me/work-counts` → `{roles: [{role, waiting, review, records: {name: n}}], counterparty}`; pack `work_counts: [{role, name, class, status?, match?}]` (the DAR: `council_member`/`registered_agent` open `party_task`s) | — | Flow 10 ("Act as" shows what waits) | Proposed. Independent of RG19 (counts with its own `COUNT(*)` and paged lists, capped at 1000) | **DEVIATION (shape)**: counterparty proposals wait on the person, not a role, so they are one top-level `counterparty` count rather than repeated under each role. "Open party tasks" is not built in: the pack names the records per role, as the feasibility note suggested |
| RG21 (new, from UI feedback C2.7) | A proposal names who filed it | `feat(workflows): Name who filed a proposal to roles that see who acted` | `proposer_actor` (`sub`, `name`, `email`, `organisation`, `organisation_name`) on `GET /api/v1/tasks` and `GET /api/v1/tasks/{id}`, for a role marked `history_actors`, from the proposal's own transaction; `Actor` moved to `model` | — (follows the `history_actors` grants, D34) | C2.7 | Proposed | Shown to every reader of the proposal whose role sees actors, which RG10 limits to deciders and parties (and record readers if D1 = A). Under D1's default that is the office and the filing side, who are the readers C2.7 is about |
| RG12 | Invitations scoped by firm, not by role (**access-control concern**) | `fix(invites): Make a firm, not a role, the party that issued an invitation` | No new route. `GET /api/v1/invites` lists fewer; withdraw, renew (RG16) and remind (RG3) refuse another firm's with "another party issued it". A party is the acting role and, when held through an organisation, the organisation (from the issuing envelope's `author.organisation`, else the issuer's single current organisation); for an appointment invitation, the appointment within the caller's scope | D10 = A (any registrar may withdraw an office invitation): unchanged while every registrar belongs to the office organisation. D10 = C (issuer and administrators) would be a few lines in `sameParty` | Flows 3, 7, 9 (each firm's invitations can be trusted); closes the RG3/RG16 deviation | Proposed, for Privasys's private security thread (`SECURITY.md`), together with RG10. DAR's evidence test passes with no FINDING line | Changes a documented rule (`docs/packs.md`, updated). Q2 of the draft (a non-administrator colleague still lists and withdraws) kept as today |
| RG10 (read rule) | A proposal and its documents only to those who decide it, its parties, and (pack flag) its record's readers (**access-control concern**) | `fix(workflows): Show a proposal and its documents only to those it concerns` | No new route. `GET /api/v1/tasks/{id}` and `GET /api/v1/documents/{digest}?task=` admit deciders (`approve` on the workflow and a role in `approve_roles`), the proposer, the counterparty, the proposer's firm in the proposer's role (envelope `author.organisation`), and the explorer for the proposal only; anyone else gets `404` as for an unknown id (an unknown document now answers `404`, was `400`). Pack setting `"proposals": {"record_readers": true}` admits readers of the record within scope | D1 = B (the office and the side that filed): `record_readers` off. D1 = A is that flag; D1 = C (per kind of document) is not built | Flow 2 Documents tab for the filer's side; flow 6 Document view for the office; the shared Document view for other readers needs D1 = A (flag on) | Proposed, for Privasys's private security thread, with RG12 | The explorer still reads proposals (it reads the same ops in the log), not their documents: the draft listed no explorer. The proposals list (`GET /api/v1/tasks`) is unchanged: it already shows non-deciders only their own and counterparty proposals |
| RG10 (evidence) | Evidence names only documents its proposer may name (**access-control concern**) | `fix(workflows): Let a proposal name only documents its proposer may name` | No new route. Each `POST /api/v1/documents` is noted beside the file (`<digest>.uploads`: tenant, subject, organisations, time, size; not in the ledger). Proposing (`/workflows/{name}/propose`, the tools route, submitting a draft) refuses, `403 may not name document …: upload it first`, a digest neither the proposer nor their organisation uploaded and that no proposal they decide or are party to, nor an approved one whose record they read, already names | D1 = B, as above | The council's document goes on into the agent's filing (the agent reads the approved `party_task`) | Proposed, with the read rule | Documents uploaded before the change have no note: only the proposals that already name them, and their readers, can name them again |

## Relation to the work-list branches (RG19)

RG8, RG9 and RG11, and RG19 as a whole, are on `feat/work-list-apis`
(5f67995) and its two siblings, `feat/needs-action-work-list` (4e62856)
and `feat/scoped-history-and-name-search` (bcfe200), each cut from
`v0.3.50` like this branch. They are DAR-authored (30 November 2026),
unreviewed by Privasys, and not redone here.

| Ask | Where it is | How it answers | What is missing, and where it goes |
|---|---|---|---|
| RG8 | `feat/work-list-apis`: `text`, `text_column` and `link=alias:field:class` on `GET /api/v1/records?paged=1` (`projection_links.go`, `ListObjectsWithCount`) | Search across a linked projection (an asset by its foundation's name), within the caller's scope on the linked class | Nothing for the register; register.md says the browser-side fallback may make it unnecessary |
| RG9 | `feat/work-list-apis`: `GET /api/v1/drafts?paged=1&workflow=…&include_payload=1` | The whole payload, broader than the pack-named fields asked; it never leaves the draft's owner | Once merged with RG7 here, the paged path should also go through `withNames` (a one-line change in `listDrafts`, made while resolving the merge) |
| RG11 | `feat/work-list-apis`: `GET /api/v1/tasks?paged=1` with `total` and `next_offset` (`task_list.go`, `ListTaskPage`) | Exact totals past 500, by offset (the register's idiom, as `/api/v1/log`), not the cursor register.md sketched | Nothing; ask for the offset form |
| RG19 | The three branches | Paged tasks and drafts; record search with linked projections; version-checked automatic proposals (plan B's safe confirmation); filing handoffs to colleagues; private search over encrypted names | To offer as separate pieces, smallest risk first (feasibility step 1). Every listing they add must take RG10's read rule when it lands |

Merging: `feat/work-list-apis` and `feat/scoped-history-and-name-search`
merge with this branch without conflict (`git merge-tree`, 5 December).
`feat/needs-action-work-list` conflicts in `internal/api/drafts.go` only,
where its resumable-draft filter and RG7's names both change `listDrafts`;
the two compose.

## Not asked

- RG2 option C (keep finished invitations' addresses): against a stated
  register rule (`invite_mail.go`: "nothing of the address remains").
  Renewal retypes the address for now; a two-step expiry is a question for
  the client's privacy lead first.
- RG3 part 3 (delivery tracking): a failed send is already reported at
  sending (`"email": "failed"`); bounces are a follow-up with the client.
- RG6: dropped (D4 settled; the pack re-declares the workflows, PK12).
- RG18: a pack change first (an anchor to a seat record); a sealed
  per-person reference only if still wanted after D43.
