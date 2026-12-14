# Card Payment

The bank page `https://bank.localhost/pay/{paymentId}` shows the card form for `CARD` payments
(flow: `docs/bank-payment-plan.md`). The form sends the card data only to the bank:
`POST /api/payments/{paymentId}/card` with `pan`, `expiryDate` (MM/YY), `securityCode` and `cardHolderName`.

## Rules

- Checked in the browser and again by the bank: Luhn, accepted brand (Visa, Mastercard, DinaCard), MM/YY not expired,
  3-digit security code, holder name of 2 to 26 letters.
- The amount is not part of the request, so it cannot be changed.
- One attempt per form. Format errors (`400` with `fields`) do not use it up. After the card check the payment is
  final: `SUCCESS`, or `FAILED` (unknown card, wrong expiry date, security code or name, insufficient funds).
  The reason is stored in `failure_reason`; the customer sees only that the payment failed.
- Money moves like a QR payment: the RSD amount leaves the customer's account and goes to the merchant's account in
  one database transaction. A second submit of the same form gets `409`.
- The bank stores no PAN and no security code. Cards are found by a keyed hash of the PAN, and the security code is
  derived from the PAN and expiry date with the bank key, like real issuers do (key `BANK_CARD_DATA_KEY` in `.env`).

## Test cards

Created at bank startup for the seeded customers. The security code depends on your `BANK_CARD_DATA_KEY`,
so everyone has different codes. Show them with:

```sh
docker compose exec bank service test-cards
```

| Card | Number | Expiry | Holder name | Account |
| --- | --- | --- | --- | --- |
| Visa | 4111 1111 1111 1111 | 12/29 | Ana Anic | customer1, 50,000.00 RSD |
| Mastercard | 5555 5555 5555 4444 | 06/28 | Ana Anic | customer1, 50,000.00 RSD |
| DinaCard | 9891 0000 0000 0003 | 03/30 | Marko Markovic | customer2, 1,000.00 RSD |

Changing `BANK_CARD_DATA_KEY` after the first start makes these cards unknown. Then delete the `cards` table rows
and restart the bank.
