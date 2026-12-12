package plugin

import (
	"context"
	"time"
)

const (
	AttemptInitiated = "INITIATED"
	AttemptPending   = "PENDING"
	AttemptSuccess   = "SUCCESS"
	AttemptFailed    = "FAILED"
	AttemptExpired   = "EXPIRED"
	AttemptCancelled = "CANCELLED"
)

const (
	RefundTypeReversal            = "REVERSAL"
	RefundTypeCompensatingPayment = "COMPENSATING_PAYMENT"
)

const (
	RefundPending = "PENDING"
	RefundDone    = "DONE"
	RefundFailed  = "FAILED"
)

// PaymentPlugin is implemented once per payment method (card, QR, PayPal, crypto).
// Plugins receive plain structs so they do not depend on database models.
type PaymentPlugin interface {
	MethodCode() string
	DisplayName() string
	Init(ctx context.Context, request InitRequest) (InitResult, error)
	CheckStatus(ctx context.Context, request StatusRequest) (StatusResult, error)
	RefundType() string
	Refund(ctx context.Context, request RefundRequest) (RefundResult, error)
}

// Finalizer is implemented by plugins where the customer comes back from the provider
// and the PSP must complete the payment (for example the PayPal capture).
type Finalizer interface {
	Finalize(ctx context.Context, request FinalizeRequest) (FinalizeResult, error)
}

// BankMerchantID, STAN and PSPTimestamp are used only by bank plugins (card and QR).
// The bank identifies a PSP request by BankMerchantID + STAN + PSPTimestamp.
type InitRequest struct {
	AttemptID       string
	TransactionID   string
	MerchantOrderID string
	Amount          string
	Currency        string
	ReturnURL       string
	CancelURL       string
	BankMerchantID  string
	STAN            string
	PSPTimestamp    time.Time
}

// InitResult.RedirectURL is where the customer is sent next (for example the PayPal approval page).
// ExternalID is the identifier at the external service (for example the PayPal order id).
type InitResult struct {
	ExternalID  string
	RedirectURL string
}

// StatusRequest carries the expected amount and currency, so the plugin can check what was really charged.
// BankMerchantID, STAN and PSPTimestamp are used only by bank plugins (see InitRequest).
type StatusRequest struct {
	AttemptID      string
	ExternalID     string
	Amount         string
	Currency       string
	BankMerchantID string
	STAN           string
	PSPTimestamp   time.Time
}

// StatusResult.Status is AttemptSuccess, AttemptFailed, AttemptExpired or AttemptPending (not final yet).
// ReadyToFinalize means the customer approved the payment but it was not completed yet (see Finalizer).
// ChargedAmount and ChargedCurrency are set only when money was taken but it is not the expected payment
// (for example a wrong amount). The PSP then refunds exactly that money.
type StatusResult struct {
	Status            string
	ExternalReference string
	FailureReason     string
	ReadyToFinalize   bool
	ChargedAmount     string
	ChargedCurrency   string
}

// FinalizeRequest carries the expected amount and currency, so the plugin can check what was really charged.
type FinalizeRequest struct {
	AttemptID  string
	ExternalID string
	Amount     string
	Currency   string
}

// FinalizeResult.Status is AttemptSuccess, AttemptFailed or AttemptPending (not final yet).
// ExternalReference is the provider's payment id (for example the PayPal capture id).
// ChargedAmount and ChargedCurrency are set only when money was taken but it is not the expected payment.
type FinalizeResult struct {
	Status            string
	ExternalReference string
	FailureReason     string
	ChargedAmount     string
	ChargedCurrency   string
}

// RefundRequest refunds the whole payment. RefundID is stable for one refund, so plugins use it to make
// a repeated call safe. ExternalReference is the provider's payment id (for example the PayPal capture id).
// ProviderRefundID is set when the provider already accepted the refund and only its status is needed.
type RefundRequest struct {
	RefundID          string
	AttemptID         string
	ExternalReference string
	ProviderRefundID  string
	Amount            string
	Currency          string
	Reason            string
}

// RefundResult.Status is RefundDone, RefundFailed or RefundPending (not final yet).
// A returned error means the result is unknown, so the refund stays pending and is repeated later.
// ExternalReference is the provider's refund id.
type RefundResult struct {
	Status            string
	ExternalReference string
	FailureReason     string
}
