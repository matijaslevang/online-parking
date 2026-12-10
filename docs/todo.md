# TODO

Postponed work, to be done later.

## Authentication

- [ ] **Access token renewal in web apps** (`parking-web`, `psp-web`)
  - Now: access tokens expire after 5 minutes. `apiFetch` then redirects to Keycloak, which logs the user back in without the form while the Keycloak session is active. The page reloads and its state is lost.
  - Plan: in `apiFetch`, renew an expired token with the refresh token (`userManager.signinSilent()`) before the request. Redirect to login only if renewal fails.
  - Keep `automaticSilentRenew: false`. Background renewal would keep the session alive while the user is idle and break the 15-minute idle timeout (PCI DSS 8.2.8). Renewing only on API calls means only real activity keeps the session alive.


An order without a PSP transaction never expires. If the order is created but `POST /api/orders/{id}/payment` never succeeds (PSP down, user closes the window), the order stays AWAITING_PAYMENT. For an extension, CreateExtension then refuses every later extension for that session. Orders with a PSP transaction are fine: the PSP expires them and its `EXPIRED` callback marks the order FAILED.

merchantOrderId is always empty in order responses. toOrderResponse never fills it, because the value is stored on the payment attempt.

Vehicles can’t be deleted once used. A vehicle with any past session or order can never be deleted or have its plate changed. Sessions already store a copy of the plate, so this is stricter than it needs to be.

Slow geocoder lock. The geocoder holds a single lock during network calls and pauses 1s between them, so one lookup can take about 3 seconds while every other map request waits.
