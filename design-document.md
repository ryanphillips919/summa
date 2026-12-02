# Summa: Use Cases, Requirements, and Feature Plan

**Team working plan · updated 30 November 2026**  
**Team:** Graham Taggart, Ryan Phillips, Sawyer Evans, David Kendall  
**Status:** This plan incorporates the 30 November team meeting and Sawyer’s follow-up. Feature descriptions state planned outcomes, not claims that the features are implemented. The Summa team reviewed the document; the use cases also received an AI-assisted structural and workflow-link check.

## Contents

1. [Product vision](#1-product-vision)
2. [Use cases](#2-use-cases)
3. [Workflows](#3-workflows)
4. [Architecture](#4-architecture)
5. [Features](#5-features)
6. [Personnel](#6-personnel)
7. [Development process](#7-development-process)
8. [Changes since week 12 feedback](#8-changes-since-week-12-feedback)
9. [Open decisions and evidence](#9-open-decisions-and-evidence)

## 1. Product vision

Summa is a web-based accounting prototype primarily for small businesses where owners, bookkeepers, and staff share financial work. It combines understandable financial workflows, double-entry records, live collaboration on drafts with visible presence, useful financial reports, and a traceable history. Small businesses are the primary audience, but features useful to larger organizations are not excluded merely because of their size; each addition must justify its complexity and fit the capstone. A business can record receivables, payables, cash income and expenses, and adjustments without requiring a full ERP. The project also gives four computer science students substantive work on concurrency, reliability, security, accounting data, and measured performance.

The original vision and presentation describe a shared financial core with live collaboration, understandable history, reporting, analysis and potential programmatic access. These are design goals, not proof that competing products are slow or unusable. Interviews and task-based evaluation should test the value proposition. Summa is a capstone prototype, not a promise of QuickBooks parity, legal compliance, or production-readiness for real businesses.

**Actors and proposed authority**

| Actor | Goals and proposed access |
|---|---|
| Owner | Set up one organization; manage members, roles, settings; perform Editor and Viewer actions. |
| Editor | Maintain master data and drafts, post permitted transactions and corrections, read records and reports. |
| Viewer | Read authorized records, reports, timeline and live changes; no financial or administrative mutations. |
| Visitor | Register, accept an invitation, sign in or request access recovery. |
| System | Expire sessions, deliver notifications, restore views, refresh analysis, and operate scheduled backups. |
| Authorized external client | Read limited organization data through an optional MCP interface; never bypass a user's role. |

The team favored predefined Viewer, Editor and Admin roles rather than user-defined roles. This plan uses **Owner** for the administrative role; the exact permissions remain a design decision. Roles are intentionally coarse. Each user needs access to one organization; the schema may accommodate future memberships but multi-organization switching is not required. Staff, outside accountants, and business owners are personas, not necessarily separate security roles. The permission details and account recovery mechanism are implementation decisions.

**Scope convention.** Essential = infrastructure necessary to operate safely; Defining = user value for the capstone; Advanced = individually owned reach work, contingent on core quality and available time. These ranks describe the planned features rather than their implementation status. Optional/out-of-scope use cases are explicitly marked.

**Working boundary:** single currency per organization (initially USD), accrual-oriented ledger, tax-exclusive examples, manual payment recording with no money movement, no inventory; a bank connection is planned, with provider and scope undecided. No sales tax calculations or filing; users may record tax liabilities with a suitable journal entry after professional review. Demo data is synthetic. Accounting behavior requires validation with a knowledgeable reviewer before the prototype is used for actual books.

## 2. Use cases

### 2.1 Index and traceability

The IDs UC-01 through UC-22 retain Graham's meanings; new IDs begin at UC-23. The active use cases have corresponding sketches in the linked PDF, including the new bank-connection use case; UC-21 is deferred and retains its identifier only. Primary cases UC-06, 07, 08, 09 and 20 each have two alternatives. P = primary. Optional and excluded use cases are labeled; their scenarios describe potential future behavior. Feature IDs map to §5. The workflow and use case numbers share the same suffix.

| Use case | Goal | Status | Workflow(s) | Features |
|---|---|---|---|---|
| UC-01 | Sign up and create an organization | Core | WF-01a | F-03, F-06, F-18 |
| UC-02 | Log in and log out | Core | WF-02a | F-03 |
| UC-03 | Manage my account | Core | WF-03a | F-03, F-19 |
| UC-04 | Change organization settings | Core | WF-04a | F-06, F-19 |
| UC-05 | Invite members and assign roles | Core | WF-05a | F-03, F-16 |
| UC-06 | Post a journal entry | Core · P | WF-06a, WF-06b | F-01, F-18, F-10 |
| UC-07 | Edit the books together in real time | Core · P | WF-07a, WF-07b | F-10, F-01, F-16, F-37 (candidate) |
| UC-08 | Invoice a customer and record payment | Core · P | WF-08a, WF-08b | F-04, F-01, F-12, F-10, F-37 (candidate) |
| UC-09 | Trace a change on the timeline | Core · P | WF-09a, WF-09b | F-11, F-01, F-33 |
| UC-10 | Review the cash forecast and flagged items | Core baseline; enhancements conditional | WF-10a | F-02, F-31 |
| UC-11 | Manage customers | Core | WF-11a | F-12 |
| UC-12 | Manage the chart of accounts | Core | WF-12a | F-18, F-01 |
| UC-13 | View the dashboard | Core | WF-13a | F-15, F-13 |
| UC-14 | View financial reports | Core | WF-14a | F-13, F-01 |
| UC-15 | Reset a forgotten password | Core; delivery method undecided | WF-15a | F-03 |
| UC-16 | Sign in with an external provider | Optional | WF-16a | F-14 |
| UC-17 | Expire an idle session | Core | WF-17a | F-03 |
| UC-18 | Reverse a posted transaction | Core | WF-18a | F-01, F-11 |
| UC-19 | Refresh analytics after the ledger changes | Core baseline; refresh strategy undecided | WF-19a | F-02, F-31 |
| UC-20 | Record a vendor bill and pay it | Core · P | WF-20a, WF-20b | F-17, F-01, F-34 |
| UC-21 | Import transactions from Excel / CSV | Deferred; original ID retained | — | F-30 reserved |
| UC-22 | Close and lock a month | Optional / team decision | WF-22a | F-20 |
| UC-23 | Record direct income or expense | Core | WF-23a | F-35, F-01 |
| UC-24 | Manage vendors | Core | WF-24a | F-34 |
| UC-25 | Export accounting data | Core | WF-25a | F-36, F-13 |
| UC-26 | Read data through MCP | Optional stretch | WF-26a | F-32 |
| UC-27 | Connect a bank account and retrieve transactions | Planned; provider and scope undecided | WF-27a | F-38, F-03, F-06 |

### 2.2 Use case details

#### UC-01: Sign up and create an organization

- **Actor:** Visitor / Owner · **Status:** Core
- **User story:** As Visitor / Owner, I want to create an account and basic organization so I can begin recording activity.
- **Main success scenario:**
  1. Actor opens sign-up.
  2. System shows credentials and organization setup.
  3. Actor submits identity and organization name.
  4. System creates identity, organization, starter chart, owner membership and session atomically.
- **Exceptions and alternatives:** Invalid or duplicate identity: explain and keep non-secret fields. Failure during setup: roll back; retry safely. Invitation acceptance uses UC-05.
- **Touches:** identity, database.
- **Related workflow:** WF-01a. **Features:** F-03, F-06, F-18.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-02: Log in and log out

- **Actor:** Owner, Editor, Viewer · **Status:** Core
- **User story:** As Owner, Editor, Viewer, I want to enter and leave my account safely.
- **Main success scenario:**
  1. Actor opens sign-in.
  2. System shows sign-in form.
  3. Actor submits credentials or chooses sign-out.
  4. System starts or invalidates the session and shows the appropriate destination.
- **Exceptions and alternatives:** Invalid credentials: generic error and throttling. Expired or revoked session: sign in again. Avoid exposing whether an account exists.
- **Touches:** identity, sessions, database.
- **Related workflow:** WF-02a. **Features:** F-03.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-03: Manage my account

- **Actor:** Owner, Editor, Viewer · **Status:** Core
- **User story:** As Owner, Editor, Viewer, I want to maintain my profile and credentials.
- **Main success scenario:**
  1. Actor opens account settings.
  2. System shows profile and credential options.
  3. Actor updates name or changes password with current credential.
  4. System validates, saves, and confirms the change.
- **Exceptions and alternatives:** Invalid or stale credentials: reject without modification. Lost session: preserve safe input and sign in again.
- **Touches:** identity, sessions, database.
- **Related workflow:** WF-03a. **Features:** F-03, F-19.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-04: Change organization settings

- **Actor:** Owner · **Status:** Core
- **User story:** As Owner, I want to configure my organization without changing its history.
- **Main success scenario:**
  1. Actor opens organization settings.
  2. System shows name and default accounts.
  3. Actor updates allowed settings and confirms.
  4. System validates organization scope and persists changes.
- **Exceptions and alternatives:** Non-owner is denied server-side. Do not silently change the meaning of existing postings; invalid accounts are rejected.
- **Touches:** authorization, database.
- **Related workflow:** WF-04a. **Features:** F-06, F-19.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-05: Invite members and assign roles

- **Actor:** Owner · **Status:** Core
- **User story:** As Owner, I want to give teammates appropriate access and remove it when needed.
- **Main success scenario:**
  1. Actor opens members and chooses invite or role change.
  2. System shows current members and allowed roles.
  3. Actor invites a person or updates/removes a member.
  4. System records the change and enforces the new role.
- **Exceptions and alternatives:** Expired/used invitation: reject; reissue through owner. Cannot remove or demote last owner. Revocation ends active streams and affects subsequent operations. Delivery failure does not grant access.
- **Touches:** authorization, identity, sessions, database, invitation delivery.
- **Related workflow:** WF-05a. **Features:** F-03, F-16.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-06: Post a journal entry

- **Actor:** Editor · **Status:** Core · Primary
- **User story:** As Editor, I want to record a balanced financial event so reports include it.
- **Main success scenario:**
  1. Actor opens a new journal draft.
  2. System shows date, description and debit/credit lines with totals.
  3. Actor enters valid lines and posts the displayed version.
  4. System atomically posts balanced entries, marks the document posted and shows the result.
- **Exceptions and alternatives:** Missing or inactive account, invalid date/amount or unbalanced lines: explain and retain draft. Stale version: refresh and review. Double submit or lost response: use the same operation key and return the same result. Transaction failure rolls back. Reversal is UC-18.
- **Touches:** authorization, ledger, database, messaging.
- **Related workflow:** WF-06a, WF-06b. **Features:** F-01, F-18, F-10.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-07: Edit the books together in real time

- **Actor:** Editors A and B · **Status:** Core · Primary
- **User story:** As Editors A and B, I want to work on the same draft and see each other’s changes.
- **Main success scenario:**
  1. Actor both open the same draft invoice or journal entry.
  2. System shows saved state, collaborators and connection status.
  3. Actor A types in a draft text field while B watches or works elsewhere in the same record.
  4. System shares changes and presence with authorized collaborators and indicates when changes are durably saved. Both can review the saved version before posting. Visibility during typing is proposed; the interaction is not yet decided.
- **Exceptions and alternatives:** If two people edit the same field concurrently, the specific interaction remains a team design decision; the first slice must preserve both inputs and offer an understandable resolution rather than silently lose one. Different-field edits must not overwrite each other. While disconnected, show unsaved/disconnected status, preserve local input where feasible, and reconcile on reconnect. Undo of a draft edit is a proposed interaction; it must not silently erase another person’s later work. Posted records become read-only and are corrected through linked entries.
- **Touches:** authorization, database, messaging, live stream.
- **Related workflow:** WF-07a, WF-07b. **Features:** F-10, F-01, F-16, F-37 (Advanced candidate).
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-08: Invoice a customer and record payment

- **Actor:** Editor · **Status:** Core · Primary
- **User story:** As Editor, I want to bill a customer and track what remains owed.
- **Main success scenario:**
  1. Actor creates an invoice draft for a customer.
  2. System shows lines, due date, total and live status.
  3. Actor posts the reviewed invoice, then records a partial or full payment.
  4. System posts debit AR / credit revenue, then debit cash / credit AR, and displays the outstanding amount.
- **Exceptions and alternatives:** Missing customer, account, date or invalid amount: retain and explain. Stale invoice, duplicate post or simultaneous payment: reject or return prior result without duplicate effects. Reject overpayment for this scope. Payment failure is atomic; no external payment is charged. Invoice delivery is a separate decision.
- **Touches:** authorization, ledger, database, messaging.
- **Related workflow:** WF-08a, WF-08b. **Features:** F-04, F-01, F-12, F-10, F-37 (Advanced candidate).
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-09: Trace a change on the timeline

- **Actor:** Owner, Editor, Viewer · **Status:** Core · Primary
- **User story:** As Owner, Editor, Viewer, I want to understand financial activity and corrections over time.
- **Main success scenario:**
  1. Actor opens the timeline.
  2. System shows authorized, dated activity and links to source records.
  3. Actor filters or selects an event.
  4. System shows its available details, actor, time and linked original/correction.
- **Exceptions and alternatives:** No activity or matching filter: explain and clear filters. Missing or unavailable historical detail: label it, never invent it. If live updates stop, show stale status and reload authoritative history. Full replay, diff, branching and undo behavior remain open with Graham.
- **Touches:** authorization, history, database, messaging.
- **Related workflow:** WF-09a, WF-09b. **Features:** F-11, F-01, F-33.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-10: Review the cash forecast and flagged items

- **Actor:** Owner, Editor, Viewer · **Status:** Core baseline; enhancements conditional
- **User story:** As Owner, Editor, Viewer, I want to explore possible cash trends and review suspicious entries.
- **Main success scenario:**
  1. Actor opens analytics.
  2. System shows actuals and, when supported, a clearly labeled estimate.
  3. Actor reviews the forecast and selects a flagged item.
  4. System shows basis and links to the underlying transaction.
- **Exceptions and alternatives:** Insufficient history: explain and show actuals; do not invent a confidence interval. Computation failure or timeout: show unavailable; accounting remains usable. Flag is a suggestion, not a ledger change.
- **Touches:** authorization, database, analytics engine.
- **Related workflow:** WF-10a. **Features:** F-02, F-31.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-11: Manage customers

- **Actor:** Editor · **Status:** Core
- **User story:** As Editor, I want to maintain customer details for invoices.
- **Main success scenario:**
  1. Actor opens customers and chooses add or edit.
  2. System shows customer form.
  3. Actor saves a valid name and optional contact information.
  4. System stores the organization-scoped record and makes it selectable.
- **Exceptions and alternatives:** Reject invalid input; preserve historical invoice references. Archive instead of deleting referenced customers.
- **Touches:** authorization, database.
- **Related workflow:** WF-11a. **Features:** F-12.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-12: Manage the chart of accounts

- **Actor:** Owner, Editor · **Status:** Core
- **User story:** As Owner, Editor, I want to select appropriate accounts for posting.
- **Main success scenario:**
  1. Actor opens accounts.
  2. System shows account names, types and status.
  3. Actor creates or archives an eligible account.
  4. System validates and makes the change available to forms.
- **Exceptions and alternatives:** Prevent deletion or type changes that reinterpret posted history. Reject cross-organization references; report account unavailable on stale forms.
- **Touches:** authorization, database.
- **Related workflow:** WF-12a. **Features:** F-18, F-01.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-13: View the dashboard

- **Actor:** Owner, Editor, Viewer · **Status:** Core
- **User story:** As Owner, Editor, Viewer, I want to understand the organization’s financial position at a glance.
- **Main success scenario:**
  1. Actor opens dashboard.
  2. System shows dated totals and links to their sources.
  3. Actor chooses a summary.
  4. System opens the relevant report or record.
- **Exceptions and alternatives:** Empty books: show a useful empty state. Data failure: identify unavailable figures rather than showing zeros.
- **Touches:** authorization, database, reporting.
- **Related workflow:** WF-13a. **Features:** F-15, F-13.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-14: View financial reports

- **Actor:** Owner, Editor, Viewer · **Status:** Core
- **User story:** As Owner, Editor, Viewer, I want to understand balances and financial activity for a period.
- **Main success scenario:**
  1. Actor opens reports.
  2. System shows report type and period or as-of date.
  3. Actor selects income statement, balance sheet or trial balance.
  4. System calculates from posted entries, shows dates and allows drill-through.
- **Exceptions and alternatives:** Empty data: show a zero report with dates. Invalid date range: explain. Do not include drafts or duplicate reversal effects. Cash-flow statement is separately scoped in §5.
- **Touches:** authorization, database, reporting.
- **Related workflow:** WF-14a. **Features:** F-13, F-01.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-15: Reset a forgotten password

- **Actor:** Visitor · **Status:** Core; delivery method undecided
- **User story:** As Visitor, I want to recover access without an administrator seeing my password.
- **Main success scenario:**
  1. Actor requests account recovery.
  2. System shows a generic acknowledgement.
  3. Actor uses a valid short-lived one-time recovery link and sets a new password.
  4. System consumes the token and invalidates affected sessions.
- **Exceptions and alternatives:** Invalid, expired or used token: refuse and allow a new request. Delivery unavailable: explain recovery is delayed without disclosing account existence.
- **Touches:** identity, database, recovery delivery.
- **Related workflow:** WF-15a. **Features:** F-03.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-16: Sign in with an external provider

- **Actor:** Visitor · **Status:** Optional
- **User story:** As Visitor, I want to use a trusted identity provider to sign in.
- **Main success scenario:**
  1. Actor chooses external sign-in.
  2. System redirects to the configured provider.
  3. Actor authenticates and returns.
  4. System checks verified identity and begins an authorized session.
- **Exceptions and alternatives:** Provider unavailable or identity mismatch: refuse safely and offer configured local sign-in; no automatic cross-tenant linking.
- **Touches:** identity provider, sessions.
- **Related workflow:** WF-16a. **Features:** F-14.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-17: Expire an idle session

- **Actor:** System · **Status:** Core
- **User story:** As System, I want to end an inactive session so unattended access is limited.
- **Main success scenario:**
  1. Actor detects expiry or revocation.
  2. System invalidates the session.
  3. Actor receives another request or active stream heartbeat.
  4. System denies further access and ends the stream.
- **Exceptions and alternatives:** A user editing sees an expiry message; unsaved local input is not claimed saved and is protected from other users on shared devices.
- **Touches:** sessions, authorization.
- **Related workflow:** WF-17a. **Features:** F-03.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-18: Reverse a posted transaction

- **Actor:** Editor · **Status:** Core
- **User story:** As Editor, I want to correct a posted mistake without erasing history.
- **Main success scenario:**
  1. Actor opens a posted entry and selects correction.
  2. System shows source, financial impact and reason field.
  3. Actor confirms an allowed reversal with date and reason.
  4. System posts equal and opposite lines linked to the original, retaining both.
- **Exceptions and alternatives:** Already reversed or concurrent reversal: prevent a duplicate. Paid or allocated source documents: block unsafe reversal and explain required payment correction first. Closed-period behavior awaits UC-22; do not change the original.
- **Touches:** authorization, ledger, database, messaging.
- **Related workflow:** WF-18a. **Features:** F-01, F-11.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-19: Refresh analytics after the ledger changes

- **Actor:** System · **Status:** Core baseline; refresh strategy undecided
- **User story:** As System, I want to keep the analysis reasonably current.
- **Main success scenario:**
  1. Actor detects or requests an analysis refresh.
  2. System reads a consistent authorized snapshot.
  3. Actor computes or retrieves a result.
  4. System shows its as-of time and calculation status.
- **Exceptions and alternatives:** If messaging fails or job retries, stale results are labeled; a later refresh reads the ledger. Duplicate messages do not alter financial records.
- **Touches:** database, analytics engine, messaging.
- **Related workflow:** WF-19a. **Features:** F-02, F-31.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-20: Record a vendor bill and pay it

- **Actor:** Editor · **Status:** Core · Primary
- **User story:** As Editor, I want to track what the business owes and record payment.
- **Main success scenario:**
  1. Actor creates a bill for a vendor.
  2. System shows bill date, expense account, amount and due date.
  3. Actor posts the bill, then records a partial or full payment.
  4. System posts debit expense / credit AP, then debit AP / credit cash, showing remaining payable.
- **Exceptions and alternatives:** Missing vendor, duplicate vendor invoice reference, invalid amount or account: explain and retain draft. Overpayment is rejected for this scope. Simultaneous payments cannot exceed balance. Failed or repeated submission has at most one financial effect. No money is sent externally.
- **Touches:** authorization, ledger, database, messaging.
- **Related workflow:** WF-20a, WF-20b. **Features:** F-17, F-01, F-34.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-21: Import transactions from Excel / CSV

- **Status:** Deferred and not part of the proposed semester commitment. This stable ID is retained from Graham's draft; no workflow, file format, acceptance criteria or owner is prescribed here. If the team later chooses to pursue import, it should define the use case and workflow first. **Feature ID:** F-30 reserved. Basic organization creation and starter accounts remain in UC-01 and UC-12.

#### UC-22: Close and lock a month

- **Actor:** Owner · **Status:** Optional / team decision
- **User story:** As Owner, I want to protect a reviewed period from accidental backdating.
- **Main success scenario:**
  1. Actor opens period controls.
  2. System shows current cutoff and affected period.
  3. Actor confirms a cutoff or an authorized reopening.
  4. System records the action and enforces the chosen policy on all posting paths.
- **Exceptions and alternatives:** Reopening and correction rules require accountant review. Until implemented there is no claim that periods are locked. Reject unauthorized attempts.
- **Touches:** authorization, database, ledger.
- **Related workflow:** WF-22a. **Features:** F-20.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-23: Record direct income or expense

- **Actor:** Editor · **Status:** Core
- **User story:** As Editor, I want to record a cash receipt or expense without creating an invoice or bill.
- **Main success scenario:**
  1. Actor chooses direct income or expense.
  2. System shows date, cash account, category, amount and description.
  3. Actor submits a valid reviewed transaction.
  4. System posts cash/revenue or expense/cash balanced entries and links the source.
- **Exceptions and alternatives:** Invalid or inactive account or zero amount: preserve input. Duplicate retry returns the original result. Transfers and owner contributions are not income or expenses; use a journal entry.
- **Touches:** authorization, ledger, database, messaging.
- **Related workflow:** WF-23a. **Features:** F-35, F-01.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-24: Manage vendors

- **Actor:** Editor · **Status:** Core
- **User story:** As Editor, I want to identify suppliers on bills.
- **Main success scenario:**
  1. Actor opens vendors and chooses add or edit.
  2. System shows vendor name and optional contact fields.
  3. Actor saves a valid vendor.
  4. System stores the scoped record for bill selection.
- **Exceptions and alternatives:** Reject invalid input or cross-organization access. Archive referenced vendors; do not erase bill history.
- **Touches:** authorization, database.
- **Related workflow:** WF-24a. **Features:** F-34.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-25: Export accounting data

- **Actor:** Owner, Editor, Viewer · **Status:** Core
- **User story:** As Owner, Editor, Viewer, I want to take an authorized copy of the books for review or portability.
- **Main success scenario:**
  1. Actor opens export.
  2. System shows report or transaction export and date range.
  3. Actor requests a permitted CSV export.
  4. System returns the scoped file with explicit dates, headers and values.
- **Exceptions and alternatives:** Empty result produces headers with an explanation. Denied access or failure produces no partial leaked file. Escape spreadsheet-formula prefixes in untrusted text; export is not a complete backup.
- **Touches:** authorization, reporting, database.
- **Related workflow:** WF-25a. **Features:** F-36, F-13.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-26: Read data through MCP

- **Actor:** Authorized external client · **Status:** Optional stretch
- **User story:** As Authorized external client, I want to retrieve permitted accounting information with a software client.
- **Main success scenario:**
  1. Actor authenticates to the read-only interface.
  2. System advertises only allowed read operations.
  3. Actor requests bounded organization-scoped posted records or reports.
  4. System returns authorized results with pagination and dates.
- **Exceptions and alternatives:** Invalid/expired credential or wrong tenant: reject. No mutation tools; rate-limit and avoid logging financial payloads. Exact transport and delegated authorization are unresolved.
- **Touches:** identity, authorization, database, MCP adapter.
- **Related workflow:** WF-26a. **Features:** F-32.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

#### UC-27: Connect a bank account and retrieve transactions

- **Actor:** Owner or an authorized Editor; subject to role permissions · **Status:** Planned; provider and scope undecided.
- **User story:** As a business user, I want to connect an account and view its transactions so I can compare bank activity with the books.
- **Main success scenario:**
  1. User opens bank connections and chooses to connect an account.
  2. System starts the selected provider's authorized connection flow.
  3. User completes authorization and selects permitted accounts.
  4. System records the connection for the organization and retrieves available transactions for review.
- **Exceptions and alternatives:** If the user cancels, authorization fails, the connection expires, or the provider is unavailable, show a clear status and allow retry or reconnection. Existing books remain accessible. Avoid duplicate imported records. Imported transactions are not automatically posted to the ledger; matching and reconciliation scope remain open.
- **Touches:** authorization, bank connection provider, database.
- **Related workflow:** WF-27a. **Features:** F-38, F-03, F-06.
- **Prepared by / reviewed by:** Summa team (AI-assisted) / Ryan Phillips, Graham Taggart, Sawyer Evans and David Kendall (team document review).

## 3. Workflows

**Visual screen sketches:** [Open the Summa workflow wireframes PDF](summa-workflow-wireframes-updated.pdf). The PDF illustrates active use cases, two workflows for each of the five primary use cases, and example error, loading, empty, and interrupted states. Screen labels use the same workflow IDs and step numbers as this section. UC-21 remains deferred. WF-27a appears on page 37. The PDF contains AI-assisted workflow sketches; it does not imply that the illustrated screens are already implemented.

### 3.1 Sketch conventions

The visual wireframes linked above and the compact workflow summaries below are design artifacts, not screenshots or claims of implementation. Each column describes a screen or state. Numbers correspond to the numbered steps in §2.2; reads (R) and writes (W) name user-visible data, not implementation calls. Navigation is consistent: **Dashboard · Journal · Invoices · Bills · Accounts · Reports · Timeline · Settings**. Browser Back returns to the previous screen; closing a dirty draft prompts the user. All mutation screens show save/post status. Exact labels are proposals. "Chosen" means recommended for review, not approved.

### 3.2 Primary workflows: alternatives and unhappy paths

#### WF-06a: Recommended · UC-06

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Journal list · New entry | Draft: date, description, account / debit / credit lines; live totals; Save · Post | Posted entry: reference and balanced lines; Reverse |

**Reads/writes:** Read authorized current records and status at steps 1–2; step 3 submits the user action; step 4 reads the accepted result. Only confirmed state-changing actions write. **Unhappy path:** Unbalanced: show difference and preserve lines; missing account: offer account setup without losing form. Concurrent post: show current version. Lost response: show pending/lookup before retry.

#### WF-06b: Alternative · UC-06

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Dashboard · New entry | Guided entry: choose purpose, account and amounts | Preview debits/credits · Post · confirmation |

**Trade-off:** List-to-form is about 3 decisions after navigation; guided form adds a classification step but may help novices. Recommend the direct journal for experienced users, with explanatory preview.

#### WF-07a: Recommended · UC-07

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Draft list · Open | Shared draft: text appears in the other browser while typing; presence badges and saving indicator | Saved state confirmed; Post opens a versioned review |

**Reads/writes:** Steps 1–2 read the current draft and presence. Step 3 streams or frequently autosaves text changes while typing; the interface distinguishes visible in-progress edits from durably saved changes. Step 4 reviews the saved version. **Unhappy path:** Preserve both users’ inputs and surface a same-field collision; exact resolution is open. Different fields do not overwrite each other. Offline: retain input locally when feasible, mark unsaved; reconnect reconciles before retry. Presence is approximate and expires.

#### WF-07b: Alternative · UC-07

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Draft list · Open | Split view: live text while typing, activity and editable field indicators | Review merged changes · Post |

**Trade-off:** In-place editing uses one workspace; split view makes activity more visible but uses space. These are design alternatives, not an agreed interaction. Ryan suggested considering a same-field lock; the team will decide how it behaves.

#### WF-08a: Recommended · UC-08

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Invoices · New | Invoice draft: customer, date, due date, lines, total; collaborators; Save · Post | Posted invoice: balance, payment history · Record payment |

**Reads/writes:** Read authorized current records and status at steps 1–2; step 3 submits the user action; step 4 reads the accepted result. Only confirmed state-changing actions write. **Unhappy path:** Zero total or missing customer: field error; stale draft: review current version. Duplicate post/payment: show existing result. Partial payment updates balance; excess is rejected. Lost response: lookup using the same operation key.

#### WF-08b: Alternative · UC-08

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Customer · New invoice | Guided invoice: customer preselected, lines and review | Post · record payment from customer account |

**Trade-off:** Starting from invoices is discoverable; customer context saves one selection for repeat billing. Recommend both entry points sharing one editor; no duplicate workflow engine.

#### WF-09a: Recommended · UC-09

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Timeline · filters | Activity list: time, actor, record, action; paged | Event detail: available context and linked original/correction |

**Reads/writes:** Read authorized current records and status at steps 1–2; step 3 submits the user action; step 4 reads the accepted result. Only confirmed state-changing actions write. **Unhappy path:** No events or no matches: clear filters. Missing old actor or before-value: say unavailable. Reconnect: fetch current page and deduplicate; never pretend missing history exists.

#### WF-09b: Alternative · UC-09

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Record detail · View history | Record-scoped history with timeline context | Select linked event or compare when supported |

**Trade-off:** Global timeline supports exploration; record history is faster when starting from a specific error. Recommend both access points to a common history. Rich historical comparison remains Graham’s design question.

#### WF-20a: Recommended · UC-20

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Bills · New | Bill draft: vendor, invoice reference, date, due date, expense account, total | Posted bill: payable balance · Record payment |

**Reads/writes:** Read authorized current records and status at steps 1–2; step 3 submits the user action; step 4 reads the accepted result. Only confirmed state-changing actions write. **Unhappy path:** Duplicate reference: warn or reject according to documented policy; concurrent partial payments serialize and cannot exceed remaining payable. Offline, stale, or retry: show status, preserve input, prevent duplicate posting.

#### WF-20b: Alternative · UC-20

| 1–2 · Entry / read | 3 · Edit / action | 4 · Result / read |
|---|---|---|
| Vendor · New bill | Guided bill with vendor preselected and expense line | Post · record payment from vendor account |

**Trade-off:** Bill list gives one common queue; vendor entry saves a selection. Recommend shared editor, one expense line minimum; multi-line support only if capacity permits.

### 3.3 Supporting workflow sketches

Each active supporting sketch is one screen sequence; UC-21 remains a reserved, deferred identifier. Read/write annotations are specific to the associated action in §2; errors retain input where safe and return to the same screen. Optional workflows describe a possible future path, not an implementation commitment.

#### WF-01a: Sign up and create an organization · UC-01

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows credentials and organization setup (R) | Submits identity and organization name | Creates identity, organization, starter chart, owner membership and session atomically (R, W) |

**Failure / alternate:** Invalid or duplicate identity: explain and keep non-secret fields. Failure during setup: roll back; retry safely. Invitation acceptance uses UC-05.

#### WF-02a: Log in and log out · UC-02

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows sign-in form (R) | Submits credentials or chooses sign-out | Starts or invalidates the session and shows the appropriate destination (R, W) |

**Failure / alternate:** Invalid credentials: generic error and throttling. Expired or revoked session: sign in again. Avoid exposing whether an account exists.

#### WF-03a: Manage my account · UC-03

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows profile and credential options (R) | Updates name or changes password with current credential | Validates, saves, and confirms the change (R, W) |

**Failure / alternate:** Invalid or stale credentials: reject without modification. Lost session: preserve safe input and sign in again.

#### WF-04a: Change organization settings · UC-04

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows name and default accounts (R) | Updates allowed settings and confirms | Validates organization scope and persists changes (R, W) |

**Failure / alternate:** Non-owner is denied server-side. Do not silently change the meaning of existing postings; invalid accounts are rejected.

#### WF-05a: Invite members and assign roles · UC-05

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows current members and allowed roles (R) | Invites a person or updates/removes a member | Records the change and enforces the new role (R, W) |

**Failure / alternate:** Expired/used invitation: reject; reissue through owner. Cannot remove or demote last owner. Revocation ends active streams and affects subsequent operations. Delivery failure does not grant access.

#### WF-10a: Review the cash forecast and flagged items · UC-10

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows actuals and, when supported, a clearly labeled estimate (R) | Reviews the forecast and selects a flagged item | Shows basis and links to the underlying transaction (R) |

**Failure / alternate:** Insufficient history: explain and show actuals; do not invent a confidence interval. Computation failure or timeout: show unavailable; accounting remains usable. Flag is a suggestion, not a ledger change.

#### WF-11a: Manage customers · UC-11

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows customer form (R) | Saves a valid name and optional contact information | Stores the organization-scoped record and makes it selectable (R, W) |

**Failure / alternate:** Reject invalid input; preserve historical invoice references. Archive instead of deleting referenced customers.

#### WF-12a: Manage the chart of accounts · UC-12

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows account names, types and status (R) | Creates or archives an eligible account | Validates and makes the change available to forms (R, W) |

**Failure / alternate:** Prevent deletion or type changes that reinterpret posted history. Reject cross-organization references; report account unavailable on stale forms.

#### WF-13a: View the dashboard · UC-13

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows dated totals and links to their sources (R) | Chooses a summary | Opens the relevant report or record (R) |

**Failure / alternate:** Empty books: show a useful empty state. Data failure: identify unavailable figures rather than showing zeros.

#### WF-14a: View financial reports · UC-14

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows report type and period or as-of date (R) | Selects income statement, balance sheet or trial balance | Calculates from posted entries, shows dates and allows drill-through (R) |

**Failure / alternate:** Empty data: show a zero report with dates. Invalid date range: explain. Do not include drafts or duplicate reversal effects. Cash-flow statement is separately scoped in §5.

#### WF-15a: Reset a forgotten password · UC-15

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows a generic acknowledgement (R) | Uses a valid short-lived one-time recovery link and sets a new password | Consumes the token and invalidates affected sessions (R, W) |

**Failure / alternate:** Invalid, expired or used token: refuse and allow a new request. Delivery unavailable: explain recovery is delayed without disclosing account existence.

#### WF-16a: Sign in with an external provider · UC-16

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Redirects to the configured provider (R) | Authenticates and returns | Checks verified identity and begins an authorized session (R) |

**Failure / alternate:** Provider unavailable or identity mismatch: refuse safely and offer configured local sign-in; no automatic cross-tenant linking.

#### WF-17a: Expire an idle session · UC-17

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Invalidates the session (R) | Receives another request or active stream heartbeat | Denies further access and ends the stream (R, W) |

**Failure / alternate:** A user editing sees an expiry message; unsaved local input is not claimed saved and is protected from other users on shared devices.

#### WF-18a: Reverse a posted transaction · UC-18

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows source, financial impact and reason field (R) | Confirms an allowed reversal with date and reason | Posts equal and opposite lines linked to the original, retaining both (R, W) |

**Failure / alternate:** Already reversed or concurrent reversal: prevent a duplicate. Paid or allocated source documents: block unsafe reversal and explain required payment correction first. Closed-period behavior awaits UC-22; do not change the original.

#### WF-19a: Refresh analytics after the ledger changes · UC-19

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Reads a consistent authorized snapshot (R) | Computes or retrieves a result | Shows its as-of time and calculation status (R, W) |

**Failure / alternate:** If messaging fails or job retries, stale results are labeled; a later refresh reads the ledger. Duplicate messages do not alter financial records.

#### WF-21a: Import transactions from Excel / CSV · UC-21

Deferred; this identifier is reserved for a future workflow if UC-21 is brought into scope. No import workflow is required for the proposed core.

#### WF-22a: Close and lock a month · UC-22

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows current cutoff and affected period (R) | Confirms a cutoff or an authorized reopening | Records the action and enforces the chosen policy on all posting paths (R, W) |

**Failure / alternate:** Reopening and correction rules require accountant review. Until implemented there is no claim that periods are locked. Reject unauthorized attempts.

#### WF-23a: Record direct income or expense · UC-23

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows date, cash account, category, amount and description (R) | Submits a valid reviewed transaction | Posts cash/revenue or expense/cash balanced entries and links the source (R, W) |

**Failure / alternate:** Invalid or inactive account or zero amount: preserve input. Duplicate retry returns the original result. Transfers and owner contributions are not income or expenses; use a journal entry.

#### WF-24a: Manage vendors · UC-24

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows vendor name and optional contact fields (R) | Saves a valid vendor | Stores the scoped record for bill selection (R, W) |

**Failure / alternate:** Reject invalid input or cross-organization access. Archive referenced vendors; do not erase bill history.

#### WF-25a: Export accounting data · UC-25

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Shows report or transaction export and date range (R) | Requests a permitted csv export | Returns the scoped file with explicit dates, headers and values (R) |

**Failure / alternate:** Empty result produces headers with an explanation. Denied access or failure produces no partial leaked file. Escape spreadsheet-formula prefixes in untrusted text; export is not a complete backup.

#### WF-26a: Read data through MCP · UC-26

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Advertises only allowed read operations (R) | Requests bounded organization-scoped posted records or reports | Returns authorized results with pagination and dates (R) |

**Failure / alternate:** Invalid/expired credential or wrong tenant: reject. No mutation tools; rate-limit and avoid logging financial payloads. Exact transport and delegated authorization are unresolved.

#### WF-27a: Connect a bank account · UC-27

| 1–2 · Open / read | 3 · Action | 4 · Result |
|---|---|---|
| Settings · Bank connections · Connect; show connection status | Complete provider authorization and select permitted accounts | Show connected accounts, retrieval status and transactions for review |

**Reads/writes:** Read connection status; save authorized connection metadata and imported transactions under the current organization. A bank transaction is not itself a ledger posting. **Failure / alternate:** Show cancellation, an expired connection or provider outage; preserve records and offer retry. The visual sketch is on page 37. Provider selection and reconciliation scope remain open.

## 4. Architecture

### 4.1 Overview

Solid arrows describe the proposed request path. The current demo does not establish that every control below is implemented. The optional MCP adapter uses the same authorization and scoped reads as the web application.

```mermaid
flowchart TD
    Browser["Browser: templ and Datastar"] -->|HTTPS requests and live stream| Edge["HTTPS edge / tunnel"]
    Edge --> App["Go application: routes, identity, authorization, accounting"]
    App --> DB[("SQLite: ledger, drafts, history, outbox")]
    App --> Bus["NATS: live notifications"]
    Bus --> App
    App --> Analytics["Python analytics subprocess"]
    App -.-> Bank["Bank connection provider: planned"]
    Backup["Backup job / object storage"] --> DB
    Client["Optional MCP client"] --> MCP["Read-only MCP adapter"]
    MCP --> App
```

**Browser and edge:** templ renders pages; Datastar is currently part of the stack and can use server-sent events. No decision is made to remove or replace it; client behavior remains a design choice. Cloudflare Tunnel and EC2 are demonstrated deployment candidates, not a guarantee the active GitLab deployment matches this branch. Edge terminates public HTTPS and forwards to the app; protect origin and correctly configure forwarded headers, request size, and long-lived connections.

**Go application:** chi handlers authenticate a session, derive organization and role server-side, enforce permission per operation, validate inputs, execute accounting logic, and render results. Existing ledger/invoicing services are useful atomic boundaries. Repository `AGENTS.md` favors direct SQLC calls in short handlers and avoiding thin wrappers; the team should reconcile that convention with the need for one reusable posting transaction before altering code. The invariant and transaction matter more than a prescribed layer or filename.

**Database:** SQLite holds authoritative posted entries, source documents, users/memberships, draft versions, audit facts and, if chosen, the transactional event outbox. Enable foreign keys on every connection, appropriate busy timeouts and WAL; keep one authoritative database owner initially. Use Goose migrations and sqlc queries. Persist storage outside containers and include WAL state safely in backup. Multiple app instances cannot independently write separate SQLite copies and remain consistent. Organization-scoped constraints and queries must apply to IDs and references, including joins, exports, reports and live subscriptions.

**NATS / live streams:** transient notifications announce committed changes and carry tenant, record ID, version and event ID rather than sensitive financial payloads where possible. The server authorizes every subscription and rechecks revocation, forwarding only authorized events. Event notifications are hints; SQLite remains authoritative. Presence is ephemeral, scoped and expires after disconnect or timeout. A single-server implementation may send after commit and use periodic version checks/reconnect refresh to recover loss; if a durable event is needed, write an outbox row in the *same* database transaction as the record, relay with retries, and deduplicate consumers. Mark delivery only after acknowledgment; an event may be delivered more than once. NATS does not implement transaction isolation, accounting audit, or reliable delivery merely by being present. The history design is open; record posting and correction audit facts in the same database transaction as their financial records so a successful post cannot exist without its minimal history. Richer draft history, retention, and reconstruction remain open design choices.

**Bank connection (planned):** Summa may use Plaid or a similar provider to link authorized accounts and retrieve transactions. Sawyer suggested starting with account linking and transaction retrieval. The provider, sandbox data, reconciliation workflow and production credentials remain to be determined. If the provider is unavailable, show the retrieval failure while keeping existing records and core accounting available.

**Analytics:** Go reads authorized organization-scoped data and may pass a bounded snapshot to the existing Python process. No direct database credentials in Python. Actual financial reports do not depend on forecast success. Data and calculations must identify freshness and insufficient input. **External MCP:** optional adapter authenticates an explicitly scoped client and exposes read-only operations; no bypass of normal role/tenant checks. **Delivery service:** reset and invite links need a real delivery route, or a documented secure administrator-assisted alternative. Delivery service selection remains open; NATS does not itself send email.

### 4.2 Accounting and data invariants

1. **Money and dates:** represent money in integer minor units, with explicit decimal parsing and rounding for quantity × unit price. Never use binary floating point as the ledger authority. Reject overflow and unsupported currencies. Store business effective dates separately from audit timestamps and report the chosen date basis.
2. **Ledger:** each posted transaction has at least two positive, direction-labeled entries, at least one debit and credit, and equal debit and credit totals. Within one transaction write source-document state, journal header, lines, allocation, audit facts and optional outbox; failure rolls back all. Balances derive from posted entries, not editable display cells or a forecast. Opening balances use a balanced opening journal with a documented equity offset and effective date, not invented cash.
3. **AR and AP:** invoice posting debits AR and credits income; bill posting debits expense and credits AP; payment debits cash / credits AR or debits AP / credits cash. These are simple, tax-exclusive examples. A payment is allocated to exactly one posted document in the first slice; partial payments allowed, overpayments rejected. Prepayments, credits and unapplied cash are outside this slice: reject payment dates earlier than the document posting date and do not allow negative outstanding balances. A payment reversal creates opposite cash/control-account lines and a linked negative allocation, restoring the amount due. Keep payment and allocation records and reconcile per-document outstanding balances to AR/AP control accounts. Restrict manual control-account postings or define how they reconcile before allowing them.
4. **Corrections:** posted amounts and financial references are immutable. Correct with a linked balancing reversal or adjustment including actor, date and reason. A fully reversed invoice/bill cannot retain active payment allocations; reverse/unapply related payments through an explicit linked correction first, or block and explain. Do not delete or directly update posted journals. Any replacement is a new transaction. No blanket promise of one-click undo, effective historical replay, or arbitrary period reopening.
5. **Reporting:** trial balance checks debit/credit totals; income statement aggregates income and expense over a range; balance sheet uses assets, liabilities and equity through an as-of date, including cumulative current and prior earnings. Reports use posting dates and explain sign conventions. Opening balances and account classifications matter. Cash-flow statement classification is nontrivial: see F-13 and the unresolved list rather than deriving it by relabeling cash movements.
6. **References and integrity:** transaction, account, customer, vendor, invoice, bill and payment references must all belong to the same organization. Foreign keys, composite constraints or equivalent enforced checks protect this, including direct SQL paths. A source document points to at most one posting; a payment operation has a stable unique key; a posted source cannot be changed by manipulating a child row. Status transitions, authorization, audit and posted-line constraints are tested at both application and database boundaries where feasible.

### 4.3 Concurrency, event and recovery contract

```mermaid
sequenceDiagram
    participant A as Editor A
    participant S as Go server
    participant D as SQLite
    participant B as Editor B
    A->>S: Send typing update, base version, operation ID
    S->>D: Authorize and compare version in transaction
    D-->>S: Commit draft update and version
    S-->>A: Saved version
    S-->>B: Draft update / saved status
    B->>S: Fetch authorized current record
    S-->>B: Current values and version
```

**Typing and persistence:** One proposed interaction shows text changes while the author is typing; the timing is not yet agreed. Ryan also suggested limiting concurrent editing of the same field, subject to team discussion. The team can choose operation streaming or short-interval autosave; input events may be batched. Visible in-progress text may be ahead of the durable version, so the UI marks saving versus saved and posting uses only a confirmed, reviewed version. Numeric and date fields may require different intermediate validation; exact behavior is open. Presence is advisory and does not authorize or lock records.

A different-field update can use per-field revisions or a safe server merge, provided neither update is overwritten. For concurrent same-field edits, a conflict resolution approach is proposed as a safe minimum, but lock, operational transform, CRDT, and conflict UX require an explicit team decision. The system must preserve user input and explain unresolved conflicts. A full-record optimistic compare can protect data but is not by itself sufficient to meet the intended simultaneous editing experience. A user-initiated draft undo is a candidate: define its granularity and behavior with concurrent edits so it does not erase another editor’s work; undo on posted records is a separate accounting correction, not deletion.

Posting compares the last reviewed draft version and checks active allocations in the same write transaction. The review shows the saved version and warns that collaborators may have unsaved work; presence alone cannot prove that their local edits have been saved. Successful posting makes all connected editors read-only, and they can copy any local unsaved text rather than lose it silently. A unique operation ID scoped to organization and operation, plus a request fingerprint and durable result, makes retry safe: same key and payload returns prior outcome; same key with different payload is rejected. Concurrent payments check and decrement remaining amount atomically; at most one result is valid when competing amounts exceed it. If commit succeeds but the response is lost, query by operation ID; if the outcome is unknown, display that status instead of inviting a new key. User-visible guarantees do not depend on delivery order.

When the stream drops, show reconnecting and preserve unsaved input. On reconnect, reauthorize, reload the current version/history, reconcile unsent local changes and resubscribe without a snapshot/subscription gap: subscribe first, then snapshot, then apply only later versioned events, or recheck the version after subscription. Duplicates/out-of-order notifications trigger version comparison and refetch, not blind patch application. If the bus is unavailable, posting may continue only if the database and required audit write are healthy; show live updates degraded and periodically check versions/refetch even when a browser connection still appears open. A later NATS recovery triggers resynchronization. Retain operation IDs/results at least for the retry window defined by the team and enforce their uniqueness durably. If the database is unavailable or disk is full, reject new financial writes and preserve drafts locally where safe; never report success. Automatic retries are bounded.

Use SQLite's supported online backup method or a tested WAL-aware backup tool, encrypted off-host copies, retention and a documented restore into an isolated instance; a raw copy of a live main database file is not sufficient. Restoration tests include database integrity, migrations, representative balances and ledger reconciliation. Asynchronous backups may lose recent writes: record the last verified backup and an achievable recovery-point objective after measurement. Recovery-time and performance targets below are acceptance targets to measure, not claims about the current service.

### 4.4 Deployment and trade-offs

| Decision | Working proposal / alternative / consequence |
|---|---|
| Web stack | Keep current Go, chi, templ, SQLC and Datastar while reviewing issues together. A separate SPA offers client flexibility but creates a larger client state and synchronization surface. A framework choice does not itself guarantee server authority. |
| Persistence | One SQLite database on a persistent disk for the first deployment. It simplifies operation and transactions but has one writer at a time; measure contention and restore. PostgreSQL is a plausible alternative if independent multi-instance writers become a justified requirement; migration is not promised. |
| Messaging and collaboration | NATS and current streaming tools are candidates for notification; compare polling or other streaming approaches using conflict/reconnect tests. Keep database commit and permissions independent of notification delivery. JetStream may help delivery, but is not automatically the audit log. |
| Hosting | Single EC2 instance with persistent encrypted storage, container and HTTPS tunnel is a practical prototype target based on existing deployment work. Compare managed hosting against persistent disk, long-lived streams, cost and operations. A single instance is a single failure domain, not high availability. |
| Scaling | First test 2-user correctness, then measure a repeatable workload with stated data size, user activity, errors and p95 latency. Test 50 concurrent users as an exploratory stretch workload if resources permit; this number was raised as an example, not approved by the team as a delivery target. Separate browser connections from SQLite write throughput. |

### 4.5 External services, cost, latency and outages

Estimates are qualitative, not quotes. Verify pricing, student credits and actual configuration before committing. None is assumed to offer a specific free tier.

| Component or provider | Use / cost driver | Latency / outage behavior |
|---|---|---|
| AWS EC2 and EBS | Instance hours and volume GB; single-region demo target. | Local disk plus network for visitors. Instance failure makes app unavailable; restore a verified backup, not merely the EBS volume. |
| Backup object storage, e.g. S3 | Storage, requests and transfer; choose retention and budget alert. | Async upload; backup can lag or fail. Alert and report last success; restore drill quantifies data-loss window. |
| Image registry, e.g. ECR | Storage and image transfer. | Deploy-time dependency; an existing process may continue while deployments fail. |
| Tunnel / DNS, e.g. Cloudflare | Plan, domain and traffic may cost; confirm. | Adds an edge hop. Tunnel outage makes public UI unavailable; preserve database, alert and reconnect. |
| Bank connection provider, e.g. Plaid | Planned account linking and transaction retrieval; cost depends on provider, products and usage and needs verification. | External calls add latency; a timeout or outage prevents retrieval, while existing records and core accounting remain available. |
| Email provider, if selected | Per-message or plan cost. | Delivery is asynchronous and may fail; invitations/resets remain pending or are reissued; never report delivery as access granted. |
| OIDC identity provider, if UC-16 approved | Provider plan and usage. | Login redirect adds network latency; unavailable provider blocks that login method, not already-authorized local sign-in if configured. |
| Static asset CDN, if retained | Possible plan/traffic cost. | Browser download and cache; serve pinned assets locally or explain loss of enhanced UI when unavailable. |
| Python analytics / NATS | Local processes, no per-call external fee; compute and disk usage. | Time-bound analytics; display unavailable and allow core posting. NATS outage degrades live notification while database-authoritative paths follow the recovery contract. |
| AI / ML API | No external AI service is required for core. | Future integration requires a separate privacy, cost, latency and failure review; local forecasting is not an LLM API. |

Secrets stay out of source and logs; use environment/secret management, TLS, secured cookies, CSRF defenses on cookie-authenticated writes, safe output encoding, parameterized SQL, reasonable request limits and dependency updates. Authorize every object and streaming message; IDs supplied by clients never select a tenant on their own. Test role changes while a stream is open. Restrict operational access and avoid real private financial data in fixtures and logs.

## 5. Features

### 5.1 Scope and ranking

Each feature has a lead who coordinates shared work. Essential and Defining features are built and reviewed as a team; Advanced features have individual owners. Optional and stretch features are identified below. Acceptance criteria describe the planned end state; a feature is complete when its criteria pass.

#### F-01: Double-entry ledger

- **Rank:** Essential · **Use cases:** UC-06, UC-08, UC-12, UC-18, UC-20, UC-23, UC-07, UC-09, UC-14 · **Lead / owner:** Sawyer
- **Dependencies:** F-06.
- **Acceptance criteria:**
  - [ ] In one transaction, reject fewer than two lines, nonpositive amounts, unbalanced totals or cross-organization accounts; create no partial records.
  - [ ] Persist posted source and balanced journal together; prevent mutation or deletion of posted headers and children, including direct SQL tests.
  - [ ] Reverse a posted journal once with linked reason, actor and opposite lines; reject unsafe allocated-document reversal.
  - [ ] An independent fixture recomputes balances, opening entry and reconciled control accounts exactly in minor units.

#### F-02: Analytics baseline

- **Rank:** Defining · **Use cases:** UC-10, UC-19 · **Lead / owner:** David
- **Dependencies:** F-01, F-06.
- **Acceptance criteria:**
  - [ ] Show organization-scoped actual cash movements, calculation date, and an honest empty or insufficient-data state.
  - [ ] If a forecast is offered, label the method, horizon and limitations; engine failure or timeout leaves ledger and reports usable.
  - [ ] On ledger change, refresh on demand or mark results stale; test a missed notification.

#### F-03: Identity, sign-in and sessions

- **Rank:** Essential · **Use cases:** UC-01, UC-02, UC-03, UC-15, UC-17, UC-05 · **Lead / owner:** Graham
- **Dependencies:** F-06.
- **Acceptance criteria:**
  - [ ] Register and sign in with secure password verification and random secure HTTP-only session cookies; sign-out and expiry invalidate access.
  - [ ] Recovery uses an expiring one-use token via a selected delivery method and a generic response; test reuse, expiry and session invalidation.
  - [ ] An invalid, expired or revoked session cannot access protected requests or streams; login is rate-limited.

#### F-04: Invoices and recorded payments

- **Rank:** Defining · **Use cases:** UC-08 · **Lead / owner:** Ryan; invoice UI and review shared
- **Dependencies:** F-01, F-12, F-18.
- **Acceptance criteria:**
  - [ ] Create and edit a scoped draft with customer, lines and due date; posting atomically creates exactly one AR/revenue journal.
  - [ ] A recorded partial or full payment creates exactly one cash/AR journal and allocation; overpayment is rejected.
  - [ ] Concurrent posts, simultaneous payments and retries after a lost response cannot duplicate effects or exceed the balance.
  - [ ] Posted invoice details are immutable; invalid/stale submissions retain input and explain the next action.

#### F-05: Build, test, deploy and recovery

- **Rank:** Essential · **Use cases:** enables all use cases · **Lead / owner:** Ryan
- **Dependencies:** none.
- **Acceptance criteria:**
  - [ ] A documented clean checkout generates code, builds, and runs automated tests; a working CI runner runs those checks on integration.
  - [ ] A tagged deployment preserves a persistent database and supports a documented migration and rollback procedure with backup beforehand.
  - [ ] Restore an encrypted off-host backup in an isolated environment and verify integrity, a posted transaction, reports and recorded recovery time.

#### F-06: Organization-scoped model and migrations

- **Rank:** Essential · **Use cases:** UC-01 and enables all use cases, UC-04 · **Lead / owner:** Sawyer
- **Dependencies:** none.
- **Acceptance criteria:**
  - [ ] Authenticated requests derive organization from server-side membership; an altered tenant or record ID cannot read or mutate another tenant.
  - [ ] Cross-organization foreign references are rejected, and migrations preserve existing data and enable foreign keys per connection.
  - [ ] Test two organizations across reads, writes, reports, exports, streams and direct object references.

#### F-10: Live collaborative draft editing and presence

- **Rank:** Defining · **Use cases:** UC-07, UC-06, UC-08 · **Lead / owner:** Ryan, with Graham available for design review
- **Dependencies:** F-03, F-06, F-01.
- **Acceptance criteria:**
  - [ ] Two authorized browsers can work on the same draft and see changes and scoped presence; show a clear saving/saved indicator. Update timing remains a design decision. Posted records are read-only.
  - [ ] Concurrent distinct-field edits survive, and simultaneous edits to one field do not silently discard either user’s input; a repeatable test demonstrates the selected resolution. The team will agree the exact same-field interaction.
  - [ ] Disconnect and reconnect resynchronize authorized state; revoked users receive no subsequent data or presence after the server has completed the revocation transaction.
  - [ ] A two-browser automated or repeatable test covers the agreed update interaction, presence, same-field conflict, reconnect and posting while another person has unacknowledged local changes.

#### F-11: Ledger timeline and correction history

- **Rank:** Defining · **Use cases:** UC-09, UC-18 · **Lead / owner:** Graham
- **Dependencies:** F-01, F-06.
- **Acceptance criteria:**
  - [ ] Authorized users can inspect a durable, paginated, dated activity list and open linked source or reversal records.
  - [ ] New posting/correction facts identify actor, action and timestamp; unavailable historical detail is labeled rather than fabricated.
  - [ ] The team and Graham specify richer timeline interactions separately; this minimal record does not assert complete replay or before/after coverage.

#### F-12: Customer management

- **Rank:** Defining · **Use cases:** UC-11, UC-08 · **Lead / owner:** Ryan
- **Dependencies:** F-06.
- **Acceptance criteria:**
  - [ ] Create, edit, list and archive scoped customers; an archived customer remains visible on historic invoices.
  - [ ] A customer from another organization cannot be attached to an invoice.

#### F-13: Financial reports

- **Rank:** Defining · **Use cases:** UC-13, UC-14, UC-25 · **Lead / owner:** Graham; David contributes
- **Dependencies:** F-01, F-18.
- **Acceptance criteria:**
  - [ ] Produce a trial balance, accrual income statement for a selected range, and balance sheet as of a date from posted entries; drafts are excluded.
  - [ ] An independent fixture with opening balances, invoice, bill, partial payments and a payment reversal verifies expected account balances, AR/AP subledger reconciliation and statement totals; a second fixture has zero-activity dates and retained earnings.
  - [ ] Report dates, currency and basis are visible; a user can drill from a number to its contributing entries.

#### F-14: External provider login

- **Rank:** Advanced · **Use cases:** UC-16 · **Lead / owner:** Graham; optional candidate
- **Dependencies:** F-03, F-06.
- **Acceptance criteria:**
  - [ ] If selected, an approved OIDC provider signs in a verified identity with state, nonce and redirect checks.
  - [ ] Provider failure does not grant access; cross-organization identity linking requires explicit authorization.
- **Hard part:** Secure identity linking and provider failure handling.

#### F-15: Ledger-backed dashboard

- **Rank:** Defining · **Use cases:** UC-13 · **Lead / owner:** David; Ryan can support the underlying accounting data
- **Dependencies:** F-13.
- **Acceptance criteria:**
  - [ ] Display labeled cash, outstanding AR and AP and period income/expense derived from the same scoped posted facts as reports.
  - [ ] Zero-activity and unavailable data have distinct states; each figure links to a report or underlying record.

#### F-16: Members, roles and revocation

- **Rank:** Essential · **Use cases:** UC-05, UC-07 · **Lead / owner:** Graham
- **Dependencies:** F-03, F-06.
- **Acceptance criteria:**
  - [ ] Owner can issue, revoke and consume a scoped invitation and change or remove member roles; last owner cannot be removed or demoted.
  - [ ] Server denies Viewer writes and Editor membership changes, including forged requests; tests cover route and object permissions.
  - [ ] Role changes and removal take effect on the next request; permission is checked again at the financial transaction boundary so an in-flight request cannot commit after a completed revocation. Close or reauthorize active streams promptly, including buffered events.

#### F-17: Vendor bills and recorded payments

- **Rank:** Defining · **Use cases:** UC-20 · **Lead / owner:** Ryan
- **Dependencies:** F-01, F-34, F-18.
- **Acceptance criteria:**
  - [ ] Create a scoped vendor bill with reference, due date and expense account; posting creates one expense/AP journal atomically.
  - [ ] Record partial or full payment as an AP/cash journal and allocation; concurrent payments cannot exceed the balance.
  - [ ] Duplicate submission or response loss does not create duplicate posting; posted bill content remains immutable.

#### F-18: Chart of accounts and opening balances

- **Rank:** Defining · **Use cases:** UC-01, UC-06, UC-12 · **Lead / owner:** David
- **Dependencies:** F-01, F-06.
- **Acceptance criteria:**
  - [ ] Create and archive accounts with supported types and an initial starter chart; existing postings remain attached to their original classification.
  - [ ] Create a balanced opening journal at a chosen date with an explicit offset and show its effect in reports.
  - [ ] Reject inactive or cross-organization accounts on new postings; prevent changing a used account type or deleting referenced accounts.

#### F-19: Account and organization settings

- **Rank:** Defining · **Use cases:** UC-03, UC-04 · **Lead / owner:** Sawyer
- **Dependencies:** F-03, F-06.
- **Acceptance criteria:**
  - [ ] Users can update their own display name and change credentials after reauthentication.
  - [ ] Only an Owner can change organization name and default accounts; existing postings retain their historical meaning.

#### F-20: Period close and lock

- **Rank:** Advanced · **Use cases:** UC-22 · **Lead / owner:** David; optional candidate
- **Dependencies:** F-01.
- **Acceptance criteria:**
  - [ ] If selected, Owner sets a cutoff and all posting paths reject dates in a locked period, including API, correction and import.
  - [ ] Reopening requires authorization and an audit reason; tests cover concurrent posting and cutoff changes.
- **Hard part:** Race-free cutoff enforcement across all entry points and correction rules.

#### F-30: Reserved import feature

- **Status:** Deferred, not a selected Advanced feature or assigned work. This identifier retains the original draft's potential import slot; its scope, owner and acceptance criteria are not specified. If the team chooses to pursue UC-21 later, it can define this feature at that time.

#### F-31: Forecasting and anomaly analysis

- **Rank:** Advanced · **Use cases:** UC-10, UC-19 · **Lead / owner:** David; refine advanced scope
- **Dependencies:** F-02.
- **Acceptance criteria:**
  - [ ] If selected, evaluate a specified forecasting method against a baseline on held-out or rolling-origin data and show horizon and error.
  - [ ] Flag explainable candidate anomalies with links to source records; review never changes the ledger, and insufficient data yields no unsupported precision.
- **Hard part:** Evaluating predictive usefulness without leaking future data or overstating uncertainty.

#### F-32: Read-only MCP access

- **Rank:** Advanced · **Use cases:** UC-26 · **Lead / owner:** Sawyer; read-only MCP remains a stretch goal
- **Dependencies:** F-03, F-06, F-13.
- **Acceptance criteria:**
  - [ ] If selected, an authenticated scoped client reads bounded posted records or reports, with no mutation tools.
  - [ ] Tests prove invalid, revoked and cross-organization requests fail and returned values agree with authorized reports.
- **Hard part:** Fine-grained credential scope, tenant isolation, safe pagination and data minimization.

#### F-33: Node editor of workflow rules

- **Rank:** Advanced · **Use cases:** UC-09 · **Lead / owner:** Graham
- **Dependencies:** F-11.
- **Acceptance criteria:**
  - [ ] Illustrative candidate only: an authorized Owner can create a small graph of trigger and condition nodes and save/reopen it without losing edges; invalid or cyclic graphs are rejected with an explanation.
  - [ ] A test event can be simulated against the graph with a deterministic explanation of the path taken; simulation cannot write posted accounting records or execute external actions.
- **Hard part:** Defining safe, comprehensible rule semantics and a worthwhile user-facing problem.

#### F-34: Vendor management

- **Rank:** Defining · **Use cases:** UC-24, UC-20 · **Lead / owner:** Ryan
- **Dependencies:** F-06.
- **Acceptance criteria:**
  - [ ] Create, edit, list and archive organization-scoped vendors; historic bills retain their vendor reference.
  - [ ] Reject a bill that references a vendor from another organization.

#### F-35: Direct cash income and expense

- **Rank:** Defining · **Use cases:** UC-23 · **Lead / owner:** Sawyer
- **Dependencies:** F-01, F-18.
- **Acceptance criteria:**
  - [ ] Record a direct receipt as debit cash / credit revenue and an expense as debit expense / credit cash, with date and description.
  - [ ] Reject invalid amounts/accounts and safely deduplicate retry; entries appear exactly once in reports.

#### F-36: Accounting export

- **Rank:** Defining · **Use cases:** UC-25 · **Lead / owner:** Graham
- **Dependencies:** F-01, F-13.
- **Acceptance criteria:**
  - [ ] Export a documented, organization-scoped CSV of posted transactions including date, account, direction, amount and source reference.
  - [ ] An independent fixture agrees with the export; untrusted cells cannot execute spreadsheet formulas, and a Viewer cannot export another organization.

#### F-37: Reliable recovery for collaborative invoice drafts

- **Rank:** Advanced · **Use cases:** UC-07, UC-08 · **Lead / owner:** Ryan
- **Dependencies:** F-03, F-04, F-06 and the core live-editing capability in F-10; collaboration design is coordinated with its team lead.
- **Scope:** Extend F-10's basic reconnect-and-refresh behavior with a robust, testable recovery path for a shared invoice draft. Ryan owns this individual feature; the shared editing UI, presence, ledger and NATS infrastructure remain team work.
- **Acceptance criteria:**
  - [ ] In a repeatable two-browser test, disconnect an editor with an unacknowledged local change while another editor saves a conflicting change. After reconnect, the editor sees the latest authorized saved version and retains their local input for explicit reconciliation; no input is silently overwritten.
  - [ ] With a deliberately dropped, duplicated or reordered change notification during disconnect/reconnect, the client detects version gaps or stale state and converges on the authorized saved draft without duplicating or silently discarding edits.
  - [ ] If the invoice is posted or the user's access is revoked during the interruption, reconnection does not restore editing access; any recoverable local input is handled without changing the posted invoice or leaking it to another user.
  - [ ] A documented test or demo reproduces these failures, explains the recovery decisions and distinguishes visible in-progress edits from durably saved changes.
- **Hard part:** Safely coordinating local unacknowledged input, authoritative versions, asynchronous event delivery and permission changes across a reconnect without confusing draft recovery with financial posting.

#### F-38: Bank account connection and transaction retrieval

- **Rank:** Defining · **Use case:** UC-27 · **Lead / owner:** Sawyer.
- **Dependencies:** F-03, F-06 and a selected provider.
- **Acceptance criteria:**
  - [ ] An authorized user can connect an account using the selected provider's sandbox and see connection status.
  - [ ] The organization can retrieve and review transactions; repeated retrieval does not duplicate imported records.
  - [ ] Cancellation, expired connections or outages are shown clearly; existing accounting records remain usable.
  - [ ] Imported transactions are not silently posted to the ledger; the reconciliation workflow is a separate team decision.
- **Open decisions:** Provider, sandbox, product selection, cost and reconciliation scope.

**Advanced scope:** Graham owns F-33, David owns F-31, Sawyer owns F-32 as a stretch goal, and Ryan owns F-37. F-14 and F-20 are additional optional candidates. F-30 is reserved for deferred import. The F-33 criteria illustrate a limited rule-graph simulation; its relationship to the richer timeline remains an open design question.

**Statement of cash flows:** A proper cash-flow statement requires classification of operating, investing and financing activities and reconciled treatment of non-cash items. F-13 includes trial balance, income statement and balance sheet as the minimum. A true cash-flow statement remains a team/accountant decision; the cash movements view or forecast must not be called one. A full cash-flow statement remains a potential future addition.

### 5.2 Dependency and sequencing map

```mermaid
flowchart TD
    Base["F-05 / F-06: deploy and tenant model"] --> Security["F-03 / F-16: identity and roles"]
    Base --> Ledger["F-01 / F-18: ledger and chart"]
    Ledger --> Docs["F-04 / F-17 / F-35: financial workflows"]
    Security --> Docs
    Docs --> Reports["F-13 / F-15: reports and dashboard"]
    Docs --> Live["F-10: collaborative drafts"]
    Docs --> History["F-11: traceable history"]
    Reports --> Reach["Advanced features after core gates"]
```

Parallelism: agree interfaces and synthetic fixtures first, then split chart/ledger, identity/roles, invoice/bill UI and reporting against shared contracts. Integrate the smallest vertical slice early. Advanced research can proceed in parallel without blocking core, but completion is not a prerequisite for accounting. F-18 both depends on ledger behavior and supplies accounts; deliver a starter chart and posting skeleton together, then expand management. F-05 is bootstrapped early and refined through deployment and restore.

### 5.3 Scope and what is excluded

| Item | Proposal and reason |
|---|---|
| Purchase orders, sales orders, proposals, work orders | Not required for the core accounting workflow; each adds lifecycle and cross-document decisions. Revisit only for a validated user problem. |
| Inventory, cost of goods sold, payroll, fixed-asset depreciation | Excluded specialized subledgers and compliance complexity; general journal allows appropriate manually prepared entries but does not claim those workflows are supported. |
| Tax computation, filings and external payment execution | Excluded from the proposed minimum; recording a payment does not transmit money. A bank connection is planned separately under F-38. |
| Multiple organizations per individual, multi-currency | Not a core requirement; preserve organization isolation for different users and explicitly reject unsupported currencies. |
| Automated bank reconciliation | Not in proposed minimum; manual comparison/export and journal corrections are possible, but no claim that a full reconciliation workflow exists. Decide whether to add a small reconciliation view after core validation. |
| CSV / Excel import and migration | Deferred; revisit the workflow and acceptance criteria if the team brings it into scope. Basic signup, organization and starter chart remain core. |
| Offline-first editing, automatic conflict merging of the same field | Excluded. Reconnect and preserve unsaved input where safe; ask a person to resolve same-field conflicts. |
| External invoice emailing/PDF delivery | Not assumed; user can track the receivable in Summa. Decide whether a printable invoice is needed for the intended demonstration. |
| MCP / external login / period lock / advanced timeline | MCP remains a stretch; Graham is exploring external login and David tentatively volunteered for a period lock. Timing and final ranks remain team decisions. |

### 5.4 Feasibility and risks

The feature plan spans security, accounting, reporting, collaboration and integrations. Each area requires implementation, review and end-to-end testing. Existing work may reduce the remaining effort; availability and feature scope should guide scheduling. The team will prioritize a reliable core workflow and adjust optional work as the project progresses.

**Development gates:** (1) early weeks: tenant/session/ledger fixtures and a single invoice-to-payment-to-report path; (2) middle: simple bill/payment, corrections and two-person draft editing; (3) later: reports, timeline, recovery, user testing and selected individual work; (4) final weeks: integration freeze, end-to-end tests and demo rehearsal. Gate 1 must prove authentication, tenant isolation and accounting invariants, not just UI. Track burn-up against acceptance tests and reassess at least every two weeks.

If work slips, revisit the scope and timing of F-14/F-20/F-30–F-33 with their owners, along with richer analytics and nonessential dashboard polish; reassess the individually owned scope of F-37 with the team and staff without weakening F-10’s core recovery requirements; narrow F-10 to one shared draft type while still demonstrating true collaboration and presence, keep F-11's minimal traceable record, and restrict bills/invoices to one simple currency and narrow payment cases. Never drop authorization, balanced posting, safe retries, correction traceability or restore testing to claim completion. If even that slice is too large, negotiate a smaller graded scope openly rather than silently downgrade promised AR/AP or collaboration.

## 6. Personnel

### 6.1 Ownership and balance

The following leads coordinate shared work; individual tasks and reviews can be distributed. Sawyer confirmed interest in the features assigned to him.

| Person | Essential / defining features and responsibilities | Advanced work |
|---|---|---|
| **Ryan** | F-05 build, deploy and recovery; F-04 invoices and payments; F-10 collaboration, with Graham’s input; F-12 customers; F-17 vendor bills; F-34 vendors. | F-37 collaborative invoice draft recovery. |
| **Graham** | F-03 identity and sessions; F-11 timeline; F-13 financial reports, with David contributing; F-16 members and roles; F-36 export. | F-33 node editor; F-14 external-provider login is an additional candidate. |
| **David** | F-02 analytics baseline; F-15 ledger-backed dashboard; F-18 chart of accounts and opening balances. Contributes to F-13 reports; Ryan can support the dashboard’s accounting data. | F-31 forecasting and anomaly analysis; F-20 period close is an additional candidate. |
| **Sawyer** | F-01 ledger; F-06 organization-scoped model; F-19 account and organization settings; F-35 direct income and expenses; F-38 bank connection. Leads onboarding planning across the relevant features. | F-32 read-only MCP, a stretch goal. F-30 CSV/Excel import is deferred. |

**Work division:** Features have a lead so requirements, implementation and integration have a clear owner. Teammates collaborate across database, UI, review and testing. This allows each feature to be developed as a coherent user workflow while sharing knowledge and avoiding bottlenecks.

**Balance check:** The counts below describe leads, not estimates of work. Shared contributions are listed above. Advanced counts include optional candidates, and F-32 is a stretch rather than a guaranteed delivery.

| Person | Essential leads | Defining leads | Advanced leads |
|---|---:|---:|---:|
| Ryan | 1 | 5 | 1 |
| Graham | 2 | 3 | 2 |
| David | 0 | 3 | 2 |
| Sawyer | 2 | 3 | 1 |

Ryan has several defining leads. Split implementation and review into smaller tasks and revisit workloads during planning rather than assuming feature counts measure equal effort.

**Near-term versus longer-term:** For the upcoming demo, the team discussed polishing the existing product first, with new features pursued according to available time. David plans analytics and front-end improvements; Sawyer discussed onboarding and connectors; Ryan hopes to work on customer and invoice collaboration. These are intentions, not guarantees for demo day. The broader feature plan addresses the longer capstone.

### 6.2 Verification matrix

| Risk | Evidence before claiming done |
|---|---|
| Accounting | Golden fixtures for opening balances, direct cash, AR/AP, partial payments, reversal, trial balance and statements; accountant reviews definitions. |
| Security | Cross-tenant ID substitution on reads/writes/export/streams; role matrix, CSRF, session expiry and revocation while watching. |
| Concurrency | Two-client different-field and same-field edits; simultaneous post and competing payments; one financial effect after timeout/retry. |
| Messaging | Duplicate, reordered, dropped notifications; subscribe/snapshot race; NATS outage and reconnect; authorization recheck. |
| Operations | Kill/restart during writes and relay, disk failure, migration from old data, backup/restore and measured recovery point. |
| UX | Task-based tests with realistic synthetic records; report task completion, errors, confusion and accessibility/keyboard issues. |
| Performance | Repeatable data size, concurrency, operation mix, p50/p95, error rate, environment and baseline; isolate connection vs write bottlenecks. |

## 7. Development process

- **Planning:** Mirror major features in GitLab with feature ID, rank, use-case labels, acceptance criteria, named lead and dependencies. Reuse matching issues and keep issue details aligned with this plan.
- **Integration:** Use small branches and merge requests against the team's integration branch. Use teammate review, available CI, migration review and end-to-end demonstrations for affected workflows. Repository configuration alone does not establish runner availability.
- **Definition of done:** Criteria pass; negative and tenant tests exist where relevant; accessible error/empty/loading states are reviewed; migrations and rollback notes are included; docs and linked issue are updated; a reviewer can explain behavior and the owner demonstrates the feature. Financial changes include independently calculated expected values, not only tests that repeat implementation logic.
- **AI-assisted work:** Identify AI-generated material in the merge request or team-agreed location; an owner reads and can explain every change, verifies sources and tests security, correctness and failure modes. Do not send private records or secrets to an external model without authorization. Follow repository instructions unless the team consciously changes them.
- **Cadence:** Review status, risks, dependencies and capacity in regular team meetings; assign next actions and make early interface agreements to avoid one-person bottlenecks. Gather real user and accountant feedback using synthetic data and revise use cases and issues together. Record real feedback, dates and decisions rather than inventing them.
- **Release:** Run end-to-end checks in a staging environment, take and verify a backup before migrations, deploy a tagged version, smoke-test representative workflows, monitor errors and latency, and document rollback/restore. Backward-incompatible migrations may require restoring a database, not simply deploying an older binary.

## 8. Changes since week 12 feedback

The team recalled Luis’s week 12 feedback as emphasizing improvements to the user interface and a feature-driven approach. The items below describe how the plan responds to that guidance; the wording is a paraphrase of the team’s recollection.

| Date | Source / topic | Change | Verified by team |
|---|---|---|---|
| 16–20 Nov 2026 | Luis: improve the user interface and make workflows easier to use | Added workflow sketches, alternatives, and error and empty states; the team also discussed reducing unnecessary navigation, such as keeping customer creation in context. | Team recollection |
| 16–20 Nov 2026 | Luis: use a feature-driven approach | Organized the plan around user goals and ranked features, linked use cases to workflows and features, and recorded feature leads. | Team recollection |
| 29 Nov 2026 | Design planning | Added AP, direct cash activity, draft collaboration safety, dependencies, recovery and design decisions. | Draft updated |
| 30 Nov 2026 | Team planning meeting and review | Recorded feature leads, onboarding, bank connection, role direction and demo priorities. | Reviewed by the team |

## 9. Open decisions and evidence

1. Review workload and estimates, including Ryan’s number of defining leads; refine the scope and course eligibility of individually owned Advanced features.
2. Graham: What does the historical timeline mean to users: immutable activity list, state at a point in time, diffs, branching, replay, rules editor, or another concept? Which events, retention, authorship, filters and correction interactions are required? Is F-33 relevant?
3. Ryan favors Google Docs-style edits visible during typing and presence; the team must decide draft-editing mechanics, simultaneous same-field conflict behavior, draft undo, presence precision and Datastar’s role. Test with two browsers. Do not decide replacement by this document.
4. Decide account recovery/invite delivery, actual permission matrix, the service/provider and cost, and how revoked streams terminate.
5. With accounting input, settle opening balances, source-document reversals with allocations, control-account restrictions, fiscal dates, tax exclusion, and whether period locks and a real cash-flow statement are needed.
6. David owns F-31, Graham owns F-33, Ryan owns F-37, and Sawyer owns F-32 as a stretch goal. Each feature’s scope and course eligibility can be refined with staff; if an optional goal is not pursued, a substitute can be selected.
7. David: define forecast value, confidence/validation, minimum data and how much model work fits after correct reports.
8. Decide invoice presentation/delivery, the bank provider, sandbox and reconciliation scope, and whether data export is enough for the intended demo. Do not claim CSV export is complete disaster recovery.
9. Verify hosting costs, running CI and runner availability, operational access, backup policy, actual recovery objectives and staff guidance on labels, feedback and advanced-feature ranks.

**Meeting and feedback sources:** The ownership notes draw on the 30 November meeting and Sawyer’s follow-up. The week 12 feedback reflects the team’s recollection. GitLab issue state has not been independently verified.

**Implementation baseline:** The GitHub mirror was inspected at commit `16e00c5`; the authoritative GitLab state or other branches may differ. Features and wireframes in this plan are not evidence that corresponding workflows are implemented.
