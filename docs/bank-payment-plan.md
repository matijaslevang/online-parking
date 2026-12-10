# Bank Payment Plan (Card and QR)

Card and QR differ only in step 4, the bank page (spec, "Plaćanje putem banke").

## Flow

```text
parking-web -> parking -> PSP -> psp-web (choose method) -> PSP -> bank -> bank-web (card form | QR) -> bank -> PSP -> parking
```

| # | From -> To | Request | Response |
| --- | --- | --- | --- |
| 1 | parking -> PSP `POST /api/transactions` (exists) | header `X-API-Key`; `merchantOrderId, amount, currency, merchantTimestamp, expiresAt` | `pspTransactionId, redirectUrl` |
| 2 | parking-web -> psp-web `/pay/{pspTransactionId}` (exists) | user picks CARD or QR | - |
| 3 | PSP -> bank `POST /api/payments` | HMAC headers `X-PSP-Signature, X-PSP-Timestamp`; `merchantId, amount, currency, stan, pspTimestamp, method, returnUrl` | `paymentId, paymentUrl, expiresAt` |
| 4 | user -> bank-web `/pay/{paymentId}` | CARD: card form. QR: QR image, paid from bank-mobile | - |
| 5 | bank -> PSP `POST /api/bank/notifications` | HMAC headers; `paymentId, stan, status, globalTransactionId, acquirerTimestamp` | `204` |
| 6 | bank-web -> PSP `returnUrl` (exists) | - | redirect to parking success/failed/error URL |
| 7 | PSP -> parking `POST /api/psp/callback` (PSP side exists) | signed; `pspTransactionId, merchantOrderId, status, amount, currency, timestamp` | `204`, order PAID, session active |

Notes:
- Success, failed and error URLs and the PSP's bank `merchantId` are stored per client, not sent per request.
- `stan`: 6-digit number from a PSP sequence. `merchantId + stan + pspTimestamp` is unique in the bank (idempotent init).
- `paymentId`: 20 random digits, single use, expires with the transaction.
- If step 5 or 6 is lost, the PSP poller calls `GET /api/payments/status?merchantId&stan&pspTimestamp`.

## QR (step 4)

- Bank converts the amount to RSD at payment init (exchange-rate API) and stores `amountRsd, rate`.
- IPS NBS payload: `K:PR|V:01|C:1|R:<merchant account>|N:<merchant name>|I:RSD<amount>|SF:289|S:Parking|RO:00<paymentId>`.
- bank-web shows the QR and polls `GET /api/payments/{paymentId}` until final, then goes to `returnUrl`.
- bank-mobile: Keycloak login (`customer`) -> scan -> `POST /api/qr/validate` -> confirm -> `POST /api/qr/pay` (pays from the logged-in user's account).

## Bank model (minimal)

- `Account`: ownerUserId, number (18 digits), holderName, balance, currency.
- `Merchant`: merchantId, accountId, name.
- `Payment`: paymentId, merchantId, stan, pspTimestamp, amount, currency, amountRsd, method, status, expiresAt, returnUrl, globalTransactionId, acquirerTimestamp, payerAccountId.

## Who does what

| Work | Owner |
| --- | --- |
| Parking: call PSP (step 1), redirect, callback receiver (step 7), result pages | QR (shared prerequisite) |
| PSP: `CARD` and `QR` plugins (step 3, poller), notification endpoint (step 5) | QR (shared prerequisite) |
| PSP: return handler without `Finalizer` uses `CheckStatus` | QR (shared prerequisite) |
| Bank: Account, Merchant, Payment, `POST /api/payments`, status, HMAC check, notify PSP | QR (shared prerequisite) |
| Bank: QR generator, validator, RSD conversion, bank-web QR page, bank-mobile | QR |
| Bank: `Card` model, card form with logos, Luhn, MM/YY, CVV, one attempt per form, card check and fund reservation | Student 2 |

## PSP method page

Already exists (`apps/psp-web/src/pay/PayPage.tsx`, `POST /api/pay/{id}/select-method`). It lists the client's active methods. CARD and QR return `501` until their plugins are registered.
