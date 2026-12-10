package pspnotify

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"bank/internal/models"
)

// StatusMessage is the payment status the bank sends to the PSP, both as a notification and as a status answer.
type StatusMessage struct {
	PaymentID           string `json:"paymentId"`
	MerchantID          string `json:"merchantId"`
	STAN                string `json:"stan"`
	PSPTimestamp        string `json:"pspTimestamp"`
	Status              string `json:"status"`
	Amount              string `json:"amount"`
	Currency            string `json:"currency"`
	GlobalTransactionID string `json:"globalTransactionId"`
	AcquirerTimestamp   string `json:"acquirerTimestamp"`
}

// NewStatusMessage needs the payment with its Merchant loaded.
func NewStatusMessage(payment models.Payment) StatusMessage {
	acquirerTimestamp := ""
	if payment.AcquirerTimestamp != nil {
		acquirerTimestamp = payment.AcquirerTimestamp.UTC().Format(time.RFC3339)
	}
	return StatusMessage{
		PaymentID:           payment.PaymentID,
		MerchantID:          payment.Merchant.MerchantID,
		STAN:                payment.STAN,
		PSPTimestamp:        payment.PSPTimestamp.UTC().Format(time.RFC3339),
		Status:              payment.Status,
		Amount:              fmt.Sprintf("%d.%02d", payment.AmountMinor/100, payment.AmountMinor%100),
		Currency:            payment.Currency,
		GlobalTransactionID: payment.GlobalTransactionID,
		AcquirerTimestamp:   acquirerTimestamp,
	}
}

// ExpireOverdue closes payments that were not paid before their deadline, so the form cannot be used any more.
func ExpireOverdue(db *gorm.DB) error {
	return db.Model(&models.Payment{}).
		Where("status = ? AND expires_at < ?", models.PaymentCreated, time.Now()).
		Updates(map[string]any{"status": models.PaymentExpired, "failure_reason": "not paid before the deadline"}).Error
}
