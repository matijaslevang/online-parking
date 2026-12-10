package pspnotify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"bank/internal/models"
	"bank/internal/signature"
)

const (
	tickInterval   = 5 * time.Second
	batchSize      = 50
	requestTimeout = 5 * time.Second
)

// Notifier tells the PSP the final status of every payment (spec step 6). A payment is sent again on
// every tick until the PSP accepts it. The PSP ignores repeated notifications, so two bank instances
// sending the same one is not a problem. If the bank cannot reach the PSP, the PSP poller asks the bank instead.
type Notifier struct {
	DB     *gorm.DB
	PSPURL string
	Secret string
}

func (n Notifier) Run(ctx context.Context) {
	httpClient := &http.Client{Timeout: requestTimeout}
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := ExpireOverdue(n.DB); err != nil {
				log.Printf("notifier: expire overdue payments: %v", err)
			}
			n.notifyFinished(ctx, httpClient)
		}
	}
}

func (n Notifier) notifyFinished(ctx context.Context, httpClient *http.Client) {
	var payments []models.Payment
	err := n.DB.Preload("Merchant").
		Where("status <> ? AND psp_notified_at IS NULL", models.PaymentCreated).
		Order("updated_at").Limit(batchSize).Find(&payments).Error
	if err != nil {
		log.Printf("notifier: load finished payments: %v", err)
		return
	}

	for _, payment := range payments {
		if err := n.send(ctx, httpClient, payment); err != nil {
			log.Printf("notifier: payment %s: %v", payment.PaymentID, err)
			continue
		}
		now := time.Now().UTC()
		if err := n.DB.Model(&models.Payment{}).Where("id = ?", payment.ID).Update("psp_notified_at", now).Error; err != nil {
			log.Printf("notifier: save payment %s: %v", payment.PaymentID, err)
		}
	}
}

func (n Notifier) send(ctx context.Context, httpClient *http.Client, payment models.Payment) error {
	body, err := json.Marshal(NewStatusMessage(payment))
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, n.PSPURL+"/api/bank/notifications", bytes.NewReader(body))
	if err != nil {
		return err
	}
	timestamp := time.Now().UTC().Format(time.RFC3339)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Bank-Timestamp", timestamp)
	request.Header.Set("X-Bank-Signature", signature.Sign(n.Secret, timestamp, body))

	response, err := httpClient.Do(request)
	if err != nil {
		return err
	}
	response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("PSP answered with status %d", response.StatusCode)
	}
	log.Printf("notifier: PSP accepted %s for payment %s", payment.Status, payment.PaymentID)
	return nil
}
