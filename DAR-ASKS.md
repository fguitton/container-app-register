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
| RG1 (merged, #11, v0.3.51) | Members read their organisation's people | `feat(organisations): Let every member read their organisation's people` | `GET /api/v1/organisations/{key}/members` open to every member of the organisation (read only); new permission `organisation_members` (every organisation, read only) | D3 = A (the office reads only its own people): the register offers `organisation_members`, and the DAR pack does not grant it until D3 says B/C (PK13) | C3.6, C3.15, C3.17, C4.8, C4.11, C9.12; C2.12, C5.10, C7.11 also wait on RG2 | Proposed | — |
| RG7 (merged, #12) | Names for a draft's `created_by`/`updated_by` and an invitation's `created_by` | `feat(members): Name who saved a draft and who issued an invitation` | `created_by_display`, `updated_by_display` on `GET /api/v1/drafts` and `GET /api/v1/drafts/{id}`; `created_by_display` on `GET /api/v1/invites` (issuing party and cleared oversight, as `used_by_display`); `Register.DisplayNames` | — | C4.9, C8.13 | Proposed. When RG19's paged drafts list lands, it takes the same `withNames` | — |
| RG15 (merged, #13) | Date, author and reason of a withdrawal | `feat(invites): Keep when, by whom and why an invitation was withdrawn` | `DELETE /api/v1/invites/{id}` takes an optional `reason` (≤ 255, query or JSON body); the invitation lists `revoked_at`, `revoked_by`, `revoked_reason`, `revoked_by_display`; the transaction carries the reason and relates to `invite:<id>`; side table `invite_revocations` | — (D46's 14 days after withdrawal can now count from `revoked_at`) | C3.20 | Proposed. Withdrawals made before the change carry no date (not backfilled) | — |
| RG3 (parts 1–2) | Show when an invitation was reminded; remind by hand | `feat(invites): Show when an invitation was reminded, and remind by hand` | `reminded_at` on emailed invitations in `GET /api/v1/invites`; `POST /api/v1/invites/{id}/remind` for the issuing party, while open, once a day (429 otherwise), recorded as `invite.remind` with the person as author only after the sender took it; answers `{invite, transaction}` | — | C3.12 (Reminded), C7.12 (Reminded, Send a reminder) | Proposed. Part 3 (delivery) not asked | Until RG12 (closed by the RG12 commit), another firm of the same role could remind. No `manual_reminders` count (not in the acceptance; a side table if wanted) |
| RG4 (first half; merged, #14) | Membership transactions carry their organisation | `feat(organisations): Relate every membership change to its organisation` | Refs `relates organisation:<key>` on `invite.create`/`invite.revoke`/`invite.redeem` into an organisation, `affiliation.admin`, removal from an organisation and withdrawal of an organisation role; `relates invite:<id>` on every invitation transaction (create, revoke, redeem, remind). Readable today by `explorer` through `GET /api/v1/log?ref_type=relates&target=organisation:<key>` | D28 open (default: no firm history). Not needed for the refs; the reader is the second half | (none yet: C2.16 and C9.9 need the second half) | Proposed. Second half: see the next row. History accumulates from the release; no backfill | — |
| RG4 (second half; merged, #17) | An organisation's history, laid out to read | `feat(organisations): Lay out an organisation's membership history` | `GET /api/v1/organisations/{key}/history?limit=&offset=` → `{entries: [{txid, kind, at, summary, author, actor, invite}]}`, newest first, from the RG4 refs; `actor` by the `history_actors` rule. Readers: `explorer` and `organisation_members` for any organisation; its own people per the pack's `organisations.history` (`"admins"`, `"members"`, absent = none) | D28 default (no firm history): the DAR pack leaves `organisations.history` absent, so only the office (explorer) reads it. D28 = A is `"admins"` or `"members"` | C2.16, C9.9 | Proposed. Lists only changes made after the RG4 refs (no backfill) | D28 B (naming the office only) and C (colleagues only) are not built: under A the actor rule already decides names. B would hide `actor` for authors outside the organisation; a few lines if chosen |
| RG16 | Link a renewal to the invitation it replaces | `feat(invites): Link a renewal to the invitation it replaces` | `renews` on `POST /api/v1/invites`; one transaction withdraws the old one if still open (reason "Renewed.") and issues the new one, relating to both; `renews` and `renewed_by` on `GET /api/v1/invites`; side table `invite_renewals` | — (RG2 option C not taken: the address is given again) | C3.19 | Proposed. Same role, organisation and appointment only; a used or already renewed invitation is refused | DEVIATION until RG12 (closed by the RG12 commit, which comes after it on this branch) |
| RG17 (merged, #15) | The office names a firm's administrator | `feat(organisations): Let an overseeing role name a firm's administrator` | `POST /api/v1/organisations/{key}/admins` takes `reason`; a role with the new permission `organisation_admins` that manages every role the organisation holds may name (not stand down) an administrator, with a mandatory reason, recorded as `affiliation.admin` relating to the organisation | D27 = A (the service operator, at the office's request): the DAR pack does not grant `organisation_admins` until D27 says B | C9 (a firm whose administrator has gone; no C number in api-revisit) | Proposed | **DEVIATION (shape)**: the spec let `members:<role>` itself allow it; here it also needs `organisation_admins`, so that D27 stays a pack grant and `members:<role>` keeps meaning what it means today |
| RG2 (option B; merged, #16) | Joined people's profile email on members lists | `feat(organisations): Show joined people's emails where the pack says` | `email` on `GET /api/v1/organisations/{key}/members` when the pack sets `organisations.member_emails`, to the organisation's administrators and to a role with the new permission `member_emails`, both `pii`; from the sealed profile (`SeeIdentity`), so erasure removes it | D2 = A (emails only where a record holds one): the DAR pack leaves `member_emails` off. D2 = B is the flag plus `member_emails` granted to the registrar. D2 = C (keep finished invitations' addresses, switch 2) not built | C2.12, C5.10, C7.11 (with RG1) | Proposed | Appointment holders (stewards, Data Enforcer) are not covered: they are not an organisation's members. A small follow-up on the appointment list if the client wants them |
| RG20 (merged, #18) | Count each held role's work without switching | `feat(workflows): Count the work waiting under each held role` | `GET /api/v1/me/work-counts` → `{roles: [{role, waiting, review, records: {name: n}}], counterparty}`; pack `work_counts: [{role, name, class, status?, match?}]` (the DAR: `council_member`/`registered_agent` open `party_task`s) | — | Flow 10 ("Act as" shows what waits) | Proposed. Independent of RG19 (counts with its own `COUNT(*)` and paged lists, capped at 1000) | **DEVIATION (shape)**: counterparty proposals wait on the person, not a role, so they are one top-level `counterparty` count rather than repeated under each role. "Open party tasks" is not built in: the pack names the records per role, as the feasibility note suggested |
| RG21 | Names for a task's proposer and decider (spec df71e491; first built here as the C2.7 answer) | `feat(workflows): Name who filed a proposal to roles that see who acted`, then `feat(workflows): Name a task's proposer and decider` | `proposer_name` and `decided_by_name` on `GET /api/v1/tasks` and `GET /api/v1/tasks/{id}`, from the sealed profiles, for roles marked `history_actors` (the record-history audience); also `proposer_actor` (sub, name, email, organisation) from the first commit | D34 for agents: follows the pack's `history_actors` grant | C2.7; flows 1, 8, 10 | Proposed | `proposer_actor` carries the email, as record-history actors do; the spec says names only. Drop it if the client wants names only |
| C6.9/C6.11 documents (unnumbered; was "RG22" here before the spec used that number) | A proposal lists its documents, with size and provider | `feat(workflows): List a proposal's documents with their size and provider` | `documents: [{key, digest, size, provided_at, provided_by: {sub, organisations, name}}]` on `GET /api/v1/tasks/{id}`; size from the kept file; provider = first upload noted in the tenant (RG10's uploads note), name for `history_actors` roles | D1 = B, through RG10 | C6.9 (size), C6.11 (who provided it). C6.9's **View** for the agent: see below | Proposed. Needs RG10's second commit (the uploads note) | Not on the list (`GET /api/v1/tasks`), to keep it to the ledger's rows. A document uploaded before RG10 names no provider |
| RG22 | Personal fields in list results, for readers cleared for them (spec df71e491) | `feat(records): List personal fields for readers cleared for them` | `GET /api/v1/records?class=…&fields=display_name,…` → `fields: {name: value}` on each record, for a role cleared for personal data (`pii`), within its scope; a field that is not `pii` in the class is refused (400); a reader not cleared gets the list without `fields` | — | Flow 3 (the Data Enforcers list: `enforcer_approval` with `display_name`) | Proposed | Not on the paged list of `feat/work-list-apis` (`ListObjectsWithCount`); to add when merged. Opens each listed record (one read per row, ≤ 500) |
| RG23 | A note with a resubmitted filing (spec 85271900) | `feat(workflows): Keep the filer's note on a proposal` | `body` on `POST /api/v1/drafts/{id}/submit`; any proposal's `body` (≤ 2,000 characters, else 400) is kept as `note` on the task (`GET /api/v1/tasks`, `GET /api/v1/tasks/{id}`); side table `task_notes`, sealed under the proposal's key when the class has personal fields | — | Flows 1, 6 (RM4) | Proposed | **DEVIATION**: for a personal class the ledger's message no longer carries the body (it says a note is sealed), so `/workflows/{name}/propose` changes too. A sealed note goes with the proposal's key once decided, like the sealed payload, so the office reads it while deciding, not afterwards |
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

Merging (`git merge-tree`, 5 December, at the docs commit after the C6.9/C6.11 ask):
all three branches now conflict with this one, in small places that
compose.
- `internal/api/drafts.go`, `submitDraft`: RG10's evidence check and the
  branches' `supersedes` ref for a resubmitted draft both change the
  `Propose` call; keep both. `feat/needs-action-work-list` also changes
  `listDrafts`, where RG7 adds names.
- `internal/api/openapi.yaml`: RG10's text on `GET /api/v1/tasks/{id}`
  and RG20's new path sit next to the branches' paged `GET /api/v1/tasks`.
- `internal/api/handlers.go` (`feat/needs-action-work-list` only): next to
  RG20's and the documents handlers.
The paged task list (RG11, `ListTaskPage`) should then name the filer as
RG21 does (`withProposerActors`); it already shows non-deciders only their
own and counterparty proposals, as RG10 expects.

## The client's answers of 8 December 2026

The specification drafter answered most of the open decisions on 8
December (`answers-2026-12-08.md` in the DAR repository's spec). For this
branch and the eight PRs opened from it (Privasys #11 to #18):

- **No code changes.** Each answer either matches the default a commit
  implements, or is the option it keeps in a pack setting: RG1 (members
  read colleagues, D47; the office reads every organisation through
  `organisation_members`, D3), RG4 (option A, the whole history, D28: the
  `DEVIATION` below no longer is one), RG17 (the office names a new
  administrator, D27), RG2 B (emails of organisations' members, D2), RG7
  (decisions named, D34).
- **RG5 (D8) is now an ask:** levels for every kind of organisation,
  including the office and the council; administrator, read and write,
  read only; set by each organisation's administrators.
- **RG13 (D9) and RG14's blocking options are not wanted:** one approval
  per decision; presence only as a notice (D15 = B), never a lock.
- **RG3's manual reminder is wanted** (PK6 = A); no bounce tracking.
- **New asks for a next batch:** RG24 (a record's appointment holders'
  names and emails), RG25 (council members invited per data asset), RG26
  (notices: a document provided, an application about to lapse, a Data
  Enforcer leaving the approved list, a firm changing its people), RG27
  (a draft section saved over a newer version is refused), RG28 (the
  office keeps two administrators), and RG2's two-step expiry with 90
  days.
- **D10** (who withdraws an office invitation) is still open.

## Merged upstream on 8 December 2026

Privasys merged #11 to #18 the same day, each with changes its maintainer
made, and tagged them in **v0.3.51**. This branch keeps the versions as
proposed; upstream's are the reference from now on:

- **#11 (RG1), 17bdee9.** A colleague who isn't an administrator sees
  names and the roles the organisation holds, not roles held elsewhere.
  `organisation_members` sees every role, and names only with `pii`.
- **#12 (RG7), 9d60553.** Names are looked up only for the subjects listed.
  Behaviour unchanged.
- **#13 (RG15), 643ec51.** The withdrawal reason is one line: breaks and
  runs of spaces fold into one, other control characters are refused.
- **#14 (RG4 refs), 2004bcc.** An organisation key over the ref index's
  160 characters (with `organisation:`) gets no ref; `organisationRef`
  became `organisationRefs`.
- **#15 (RG17), 1cb9b88.** The reason is one line (`oneLineReason`, shared
  with #13). An overseer may not name an administrator in an organisation
  that holds no role.
- **#16 (RG2 B), bd3d9ea and 16b53b9.** `member_emails` adds emails only to
  lists a role already reads, so every organisation's needs
  `organisation_members` too. One helper (`affiliationIn`) for membership.
  The history no longer lists reminders.
- **#18 (RG20), 2e9c699.** A `work_counts` entry is checked against its
  class's statuses and queryable properties when the pack loads.

None conflicts with the client's answers. The DAR's side (rule set, pin,
pages) is in `register-merged-2026-12-08.md` in the DAR repository's spec.
The asks still only here (RG3, RG16, RG21, RG22, RG23, the C6.9/C6.11
documents, and the held RG10 and RG12) were written on v0.3.50 and need
rebuilding on v0.3.51 before they're offered.

## Asks that stay questions (no code until the client decides)

The defaults below ask for nothing from the register, so these are left as
questions, with what the register change would be if the client chooses
the other option.

- **RG5 · Access levels (D8).** Default: a preview on the firm's People
  page, marked "not yet working"; nothing in the register. If D8 says
  "registered agents first, per member, Read and write by default" (the
  recommendation): `level` on affiliations and invitations, a pack
  `levels` section listing permissions each level **removes** from roles
  inherited through the organisation (never personal or appointment
  roles), applied in `Resolve`; `POST /api/v1/organisations/{key}/levels`
  by the organisation's administrators, a new `affiliation.level`
  transaction relating to the organisation (RG4 refs). Questions for the
  client: which organisations; what "Read and write" may not do (invite a
  council? answer the office?); the starting level. Size M–L: it touches
  `Resolve`, which every request goes through.
- **RG13 · One wallet approval for several decisions (D9).** Default A:
  one approval per decision, which is today's step-up. Nothing to build.
  Option B would be `POST /api/v1/tasks/decide` with at most ~10
  decisions, one approval whose wallet summary lists every item and whose
  hash covers the list, one transaction per decision carrying the same
  approval; any task that moved refuses the batch. Question: is the
  phone's list readable enough that one approval stays a real decision?
- **RG14 · Presence on a proposal (D15).** Default A: nothing; a second
  decision is already refused. Option B would be
  `PUT /api/v1/tasks/{id}/presence` (heartbeat, in memory only, expiring
  after two minutes) and `presence` on the proposal for its deciders.
  Option C (reservations) is not proposed.
- **D10 · Who withdraws an office invitation.** Default A (any registrar)
  is what RG12 leaves: every registrar is of the office organisation, one
  party. Option C (the issuer and the office's administrators) would be a
  few lines in `sameParty` (`internal/register/members.go`), not built.

## Web app feedback on stand-ins (answers)

- **C2.7, the filer of a task for every reader.** **RG21**,
  built: `proposer_actor`, `proposer_name`, `decided_by_name` on proposals for roles marked `history_actors`.
  Who reads the proposal at all is RG10's rule: under D1's default the
  office and the filing side; other readers with D1 = A.
- **C6.9, a document provided through a request has no size and no
  View.** Size: an unnumbered ask, built (`documents[].size` on
  `GET /api/v1/tasks/{id}`). View: under D1 = B the agent cannot open the
  council's request (`complete_council_task` on a `party_task`), so there
  is no proposal to download it through. Two ways, neither a new ask:
  (1) once the agent names it in their own filing, which RG10's evidence
  rule allows because the agent reads the approved `party_task`, the View
  works through the agent's filing; (2) D1 = A
  (`proposals.record_readers`), which lets every reader of the
  `party_task` download it from the request itself. A narrower rule ("the
  readers of an approved proposal's record download its documents", D1 =
  A for approved proposals only) would be a few lines on RG10 if the
  client wants View before filing but not D1 = A.
- **C6.11, who provided a document.** The same unnumbered ask: `provided_by` (subject,
  organisations, name for `history_actors` roles) from the uploads note
  RG10 now keeps. Documents uploaded before it name no one; they could be
  credited to the proposer of the first proposal naming them, if wanted.
- **C3.6, naming administrators.** Confirmed: RG1 lets every member list
  their organisation's people, with each one's `admin` flag; naming one
  stays with the firm's administrators, and RG17 lets the office name one
  only with `organisation_admins` (D27). The office *reading* a firm's
  administrators needs `organisation_members`, which the DAR pack grants
  only if D3 says B or C. RG1's office part is therefore built and waits
  only on that pack grant.
- **Shared Document view.** Works for the office (a decider of every
  filing) and the filing side now. For other readers of the record
  (stewards, the Data Enforcer, an engaged assurance provider) it needs D1
  = A, which is `"proposals": {"record_readers": true}` in the DAR pack:
  a pack change, no register change.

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
