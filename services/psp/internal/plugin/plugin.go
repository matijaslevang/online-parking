package plugin

import "context"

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
	Init(ctx context.Context, request InitRequest) (InitResult, error)
	CheckStatus(ctx context.Context, request StatusRequest) (StatusResult, error)
	RefundType() string
	Refund(ctx context.Context, request RefundRequest) (RefundResult, error)
}

type InitRequest struct {
	AttemptID       string
	TransactionID   string
	MerchantOrderID string
	Amount          string
	Currency        string
	ReturnURL       string
	CancelURL       string
}

// InitResult.RedirectURL is where the customer is sent next (for example the PayPal approval page).
// ExternalID is the identifier at the external service (for example the PayPal order id).
type InitResult struct {
	ExternalID  string
	RedirectURL string
}

type StatusRequest struct {
	AttemptID  string
	ExternalID string
}

type StatusResult struct {
	Status            string
	ExternalReference string
	FailureReason     string
}

type RefundRequest struct {
	AttemptID         string
	ExternalReference string
	Amount            string
	Currency          string
	Reason            string
}

type RefundResult struct {
	Status            string
	ExternalReference string
}
