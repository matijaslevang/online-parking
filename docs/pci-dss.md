# PCI DSS v4.0.1 Decisions

Requirements the project must cover (from the project specification): 3, 4, 7, 8 (MFA with Google or Microsoft Authenticator) and 10.

Status: **Planned** = decided, not implemented yet. **Done** = implemented.

Requirement numbers must match the official PCI DSS v4.0.1 document. Check each new entry against it.

## Requirement 3 — Protect stored account data

| Requirement | Decision | Status |
| --- | --- | --- |
| 3.2.1 | The PSP stores no cardholder data. The card form is shown by the bank, so the PAN, expiry date and holder name never reach the PSP. The PSP keeps only the bank's payment id, STAN and global transaction id. | Done |
| 3.3.1 | The PSP never receives or stores sensitive authentication data (security code, PIN). | Done |
| 3.3.1 | The bank never stores the security code. Like real issuers, it derives the code from the PAN and expiry date with its secret key (`BANK_CARD_DATA_KEY`), compares it with the code from the form and discards the entered code. | Done |
| 3.4.1 | Card numbers are shown and logged only masked: BIN and last 4 digits. | Done |
| 3.5.1, 3.5.1.1 | The bank does not store the PAN at all. Cards are found by a keyed hash of the PAN (HMAC-SHA256, key in `BANK_CARD_DATA_KEY`, environment, not in git); only BIN and last 4 digits are kept for display. | Done |
| 3.6.1, 3.7.1 | Client callback secrets are stored encrypted with AES-256-GCM. The key is read from `CALLBACK_ENCRYPTION_KEY` (environment, not in git) and is separate from the data. API keys are stored only as SHA-256 hashes. | Done |
| 3.7.4 | A client can replace its API key and callback secret in the PSP client portal at any time. The old API key is revoked at once. | Done |

## Requirement 4 — Protect cardholder data with strong cryptography during transmission

| Requirement | Decision | Status |
| --- | --- | --- |
| 4.2.1 | All browser traffic goes over HTTPS through Traefik. HTTP is redirected to HTTPS. | Done |
| 4.2.1 | All calls from the PSP to PayPal use HTTPS. | Done |
| 4.2.1 | The PSP signs every request to the bank and every callback to the client with HMAC-SHA256 over timestamp and body. Messages older than 5 minutes are rejected, so they cannot be replayed. The signature protects integrity, not confidentiality. | Done |
| 4.2.1 | PSP, bank and parking talk over plain HTTP inside the private Docker network, which is not reachable from outside. This is a development setup. When the system runs on two computers, this traffic must go over TLS (HTTPS between services), because it then crosses a real network. | Planned |
| 4.2.1 | The PSP accepts `http` client URLs (callback, success, failed, error) so the parking container can be reached inside the Docker network. Production would allow only `https`. | Done (development exception) |

## Requirement 7 — Restrict access by business need to know

| Requirement | Decision | Status |
| --- | --- | --- |
| 7.2.1 | Each system has its own Keycloak realm with its own roles. | Done |
| 7.2.2 | Users get only the role they need (`user`, `merchant`, `super-admin`, `customer`). Backends check the role on every protected endpoint. | Done |
| 7.2.2 | A merchant sees only its own transactions and status history. Another client's transaction is reported as not found. | Done |

## Requirement 8 — Identify users and authenticate access

| Requirement | Decision | Status |
| --- | --- | --- |
| 8.2.1 | Every user has a unique Keycloak account. No shared accounts. | Done |
| 8.2.8 | Users must log in again after 15 minutes of inactivity. | Done |
| 8.3.1 | Every request to a protected endpoint needs a valid access token. Backends check its signature, issuer, audience and expiry. | Done |
| 8.3.2 | Passwords are hashed by Keycloak and sent only over HTTPS. | Done |
| 8.3.4 | The account is locked after 10 failed logins, for 30 minutes. | Done |
| 8.3.5 | New PSP merchants get a unique random temporary password and must change it on first login. The PSP does not store it. | Done |
| 8.3.6 | Passwords have at least 12 characters, with letters and digits. | Done |
| 8.3.7 | A new password cannot be one of the last 4 passwords. | Done |
| 8.4.1, 8.4.2 | PSP users must use TOTP (Google or Microsoft Authenticator) in addition to the password. New merchants must set it up on first login. | Done |
| 8.5.1 | A TOTP code can be used only once, so a stolen code cannot be replayed. | Done |
| 8.6.2 | The parking system's PSP api key and callback secret are read from environment variables (`.env`, not in git). They are not written in code or committed configuration. | Done |
| 8.6.3 | The PSP api key and callback secret are long random values. The client can regenerate them in the PSP client portal if they leak. | Done |

## Requirement 10 — Log and monitor all access

| Requirement | Decision | Status |
| --- | --- | --- |
| 10.2.1 | Keycloak login and admin events are enabled in all realms. | Done |
| 10.2.1.1 | The PSP never stores card data (the card form is at the bank), so what it records is access to transactions: every transaction creation and every status change. | Done |
| 10.2.1.2 | Admin actions (client registration, activation and deactivation, reading the audit log) are recorded in the PSP `audit_events` table with the super admin's Keycloak user id. | Done |
| 10.2.1.3 | Every read of the PSP audit log through `GET /api/audit-events` (super admin only) is itself recorded. The super admin reads it on the "Audit log" page of the PSP dashboard. | Done |
| 10.2.1.4 | Failed login attempts are recorded as Keycloak events. | Done |
| 10.2.1.4 | Failed merchant API authentication (missing, unknown, wrong, revoked or expired key, deactivated client) and bank notifications with an invalid signature are recorded in `audit_events` with the origin address. | Done |
| 10.2.1.5 | Password and MFA changes are recorded as Keycloak events. | Done |
| 10.2.1.5 | Regenerating the PSP api key or callback secret and changing client settings are recorded in `audit_events` with the merchant's Keycloak user id. Secret values are never written to the log. | Done |
| 10.2.2 | Every PSP audit row has the actor (type and id), event type, time (UTC), outcome (success or failure), origin and affected entity (type and id). | Done |
| 10.2.2 | Every transaction status change is written in the same database transaction as the change, so a change without an audit row is not possible. The source (customer return, status poller, bank notification, merchant refund) is the actor. | Done |
| 10.2.2 | Refunds are recorded in `audit_events`: completed (`REFUND_COMPLETED`), failed (`REFUND_FAILED`) and automatic refunds of payments the PSP could not book or that were charged with a wrong amount (`UNBOOKED_REFUND_CREATED`). The refund result is written in the same database transaction as the refund record. | Done |
| 10.2.2 | Every PSP callback is recorded in the parking audit log with the actor (`psp`), event type (status), time, affected order and merchant order id. Callbacks with an invalid signature are logged with their origin. | Done |
| 10.2.2 | Merchant registration records which super admin created the merchant (in the PSP database and log), because Keycloak only sees the PSP service account. | Done |
| 10.2.2 | Every QR payment stores the payer account, global transaction id and time in the bank database and is logged with the Keycloak username. Failed attempts (insufficient funds) are logged too. | Done |
| 10.2.2 | Every card payment stores the payer account, global transaction id, time and the decline reason in the bank database, and is logged with the masked card number. | Done |
| 10.3.2 | `audit_events` is append-only: a database trigger rejects every UPDATE and DELETE. This protects the log from application bugs and SQL injection. It does not protect from someone with database owner rights. | Done |
| 10.3.3 | Backup of audit logs to a separate system. | Planned |
| 10.5.1 | Keycloak events are kept for 12 months. | Done |
| 10.5.1 | The PSP never deletes audit rows (the trigger forbids it), so they are kept at least 12 months. Old rows are not archived yet. | Done |