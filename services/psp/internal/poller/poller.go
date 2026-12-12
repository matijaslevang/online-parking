package poller

import (
	"context"
	"errors"
	"log"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/models"
	"psp/internal/payment"
	"psp/internal/plugin"
	"psp/internal/refund"
	"psp/internal/transition"
)

const (
	pollInterval  = 30 * time.Second
	minAttemptAge = 2 * time.Minute
	minRefundAge  = time.Minute
	batchSize     = 20
	checkTimeout  = 30 * time.Second
	pollerSource  = "status-poller"
)

// Poller finishes payments whose result never reached the PSP (closed tab, lost connection, provider down)
// and refunds whose provider answer is still unknown.
// It runs in every PSP instance. SKIP LOCKED makes instances take different attempts and refunds.
type Poller struct {
	DB       *gorm.DB
	Registry *plugin.Registry
}

func (p Poller) Run(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.expireUnstartedTransactions()
			p.checkPendingAttempts(ctx)
			p.checkPendingRefunds(ctx)
		}
	}
}

// expireUnstartedTransactions expires transactions where the customer never chose a payment method.
func (p Poller) expireUnstartedTransactions() {
	var ids []string
	err := p.DB.Model(&models.PspTransaction{}).
		Where("status = ? AND expires_at < ?", models.TransactionCreated, time.Now()).
		Limit(batchSize).Pluck("id", &ids).Error
	if err != nil {
		log.Printf("poller: find unstarted transactions: %v", err)
		return
	}
	for _, id := range ids {
		err := transition.Apply(p.DB, id, models.TransactionExpired, pollerSource)
		if err != nil && !errors.Is(err, transition.ErrConcurrentUpdate) {
			log.Printf("poller: expire transaction %s: %v", id, err)
		}
	}
}

// checkPendingAttempts keeps the row locks until the batch is done, so attempt updates must use tx.
func (p Poller) checkPendingAttempts(ctx context.Context) {
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		var attempts []models.PaymentAttempt
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND created_at < ?", plugin.AttemptPending, time.Now().Add(-minAttemptAge)).
			Order("created_at").Limit(batchSize).Find(&attempts).Error
		if err != nil {
			return err
		}
		for _, attempt := range attempts {
			p.checkAttempt(ctx, tx, attempt)
		}
		return nil
	})
	if err != nil {
		log.Printf("poller: check pending attempts: %v", err)
	}
}

func (p Poller) checkAttempt(ctx context.Context, tx *gorm.DB, attempt models.PaymentAttempt) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	var transaction models.PspTransaction
	var method models.PaymentMethod
	if err := tx.First(&transaction, "id = ?", attempt.TransactionID).Error; err != nil {
		log.Printf("poller: load transaction %s: %v", attempt.TransactionID, err)
		return
	}
	if err := tx.First(&method, attempt.PaymentMethodID).Error; err != nil {
		log.Printf("poller: load method %d: %v", attempt.PaymentMethodID, err)
		return
	}
	paymentPlugin, err := p.Registry.Get(method.Code)
	if err != nil {
		log.Printf("poller: %v", err)
		return
	}
	var client models.Client
	if err := tx.First(&client, transaction.ClientID).Error; err != nil {
		log.Printf("poller: load client %d: %v", transaction.ClientID, err)
		return
	}

	amount := transaction.Amount.StringFixed(2)
	deadlinePassed := time.Now().After(attempt.ExpiresAt)

	result, err := paymentPlugin.CheckStatus(ctx, plugin.StatusRequest{
		AttemptID:      attempt.ID,
		ExternalID:     attempt.ExternalID,
		Amount:         amount,
		Currency:       transaction.Currency,
		BankMerchantID: client.BankMerchantID,
		STAN:           attempt.STAN,
		PSPTimestamp:   attempt.CreatedAt,
	})
	if err != nil {
		log.Printf("poller: check attempt %s: %v", attempt.ID, err)
		return
	}

	// The customer approved the payment but never came back, so the capture was not done yet.
	finalizer, canFinalize := paymentPlugin.(plugin.Finalizer)
	if result.ReadyToFinalize && canFinalize && !deadlinePassed {
		finalized, err := finalizer.Finalize(ctx, plugin.FinalizeRequest{
			AttemptID:  attempt.ID,
			ExternalID: attempt.ExternalID,
			Amount:     amount,
			Currency:   transaction.Currency,
		})
		if err != nil {
			log.Printf("poller: finalize attempt %s: %v", attempt.ID, err)
			return
		}
		result = plugin.StatusResult{
			Status:            finalized.Status,
			ExternalReference: finalized.ExternalReference,
			FailureReason:     finalized.FailureReason,
			ChargedAmount:     finalized.ChargedAmount,
			ChargedCurrency:   finalized.ChargedCurrency,
		}
	}

	switch {
	case result.Status == plugin.AttemptSuccess:
		booked := payment.FinishAttempt(tx, attempt.ID, plugin.AttemptSuccess, result.ExternalReference, "") &&
			payment.MoveTransaction(p.DB, transaction.ID, models.TransactionSuccess, pollerSource)
		if !booked {
			payment.RefundIfUnbooked(tx, attempt.ID, result.ExternalReference, paymentPlugin.RefundType())
		}
	case result.Status == plugin.AttemptFailed:
		payment.FinishAttempt(tx, attempt.ID, plugin.AttemptFailed, result.ExternalReference, result.FailureReason)
		payment.MoveTransaction(p.DB, transaction.ID, models.TransactionFailed, pollerSource)
		if result.ChargedAmount != "" {
			payment.RefundWrongCharge(tx, attempt.ID, result.ExternalReference, paymentPlugin.RefundType(), result.ChargedAmount, result.ChargedCurrency)
		}
	case result.Status == plugin.AttemptExpired:
		payment.FinishAttempt(tx, attempt.ID, plugin.AttemptExpired, "", result.FailureReason)
		payment.MoveTransaction(p.DB, transaction.ID, models.TransactionExpired, pollerSource)
	case deadlinePassed:
		payment.FinishAttempt(tx, attempt.ID, plugin.AttemptExpired, "", "not paid before the deadline")
		payment.MoveTransaction(p.DB, transaction.ID, models.TransactionExpired, pollerSource)
	}
}

// checkPendingRefunds repeats refunds whose provider answer is unknown. A failed refund is not repeated:
// the transaction stays REFUND_PENDING and is resolved by hand.
func (p Poller) checkPendingRefunds(ctx context.Context) {
	ids, err := p.claimPendingRefunds()
	if err != nil {
		log.Printf("poller: claim pending refunds: %v", err)
		return
	}

	processor := refund.Processor{DB: p.DB, Registry: p.Registry}
	for _, id := range ids {
		p.processRefund(ctx, processor, id)
	}
}

// claimPendingRefunds moves updated_at forward, so no other instance takes the same refunds
// while they are being processed.
func (p Poller) claimPendingRefunds() ([]string, error) {
	var ids []string
	err := p.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.RefundRecord{}).
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND updated_at < ?", plugin.RefundPending, time.Now().Add(-minRefundAge)).
			Order("updated_at").Limit(batchSize).Pluck("id", &ids).Error
		if err != nil || len(ids) == 0 {
			return err
		}
		return tx.Model(&models.RefundRecord{}).Where("id IN ?", ids).Update("updated_at", time.Now()).Error
	})
	return ids, err
}

func (p Poller) processRefund(ctx context.Context, processor refund.Processor, refundID string) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	if err := processor.Process(ctx, refundID); err != nil {
		log.Printf("poller: process refund %s: %v", refundID, err)
	}
}
