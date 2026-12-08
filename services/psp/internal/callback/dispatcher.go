package callback

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"psp/internal/models"
)

const (
	tickInterval   = 2 * time.Second
	batchSize      = 100
	claimLease     = time.Minute
	requestTimeout = 5 * time.Second
	maxAttempts    = 8
	baseDelay      = 10 * time.Second
	maxBackoffStep = 5
)

// Dispatcher sends status callbacks to clients and retries failed ones.
// It runs in every PSP instance. SKIP LOCKED makes instances take different deliveries.
type Dispatcher struct {
	DB            *gorm.DB
	EncryptionKey []byte
}

type callbackPayload struct {
	PspTransactionID string `json:"pspTransactionId"`
	MerchantOrderID  string `json:"merchantOrderId"`
	Status           string `json:"status"`
	Amount           string `json:"amount"`
	Currency         string `json:"currency"`
	Timestamp        string `json:"timestamp"`
}

func (d Dispatcher) Run(ctx context.Context) {
	httpClient := &http.Client{Timeout: requestTimeout}
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.deliverAllDue(ctx, httpClient)
		}
	}
}

func (d Dispatcher) deliverAllDue(ctx context.Context, httpClient *http.Client) {
	for {
		due, err := d.claimDue()
		if err != nil {
			log.Printf("callback: claim deliveries: %v", err)
			return
		}

		var group sync.WaitGroup
		for _, delivery := range due {
			group.Add(1)
			go func() {
				defer group.Done()
				d.deliver(ctx, httpClient, delivery)
			}()
		}
		group.Wait()

		if len(due) < batchSize {
			return
		}
	}
}

// claimDue takes due deliveries and pushes their next attempt forward, so no other instance takes them
// while they are being sent. If this instance dies, they become due again after the lease.
func (d Dispatcher) claimDue() ([]models.CallbackDelivery, error) {
	var due []models.CallbackDelivery
	err := d.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("state = ? AND next_attempt_at <= ?", models.DeliveryPending, now).
			Order("next_attempt_at").Limit(batchSize).Find(&due).Error
		if err != nil || len(due) == 0 {
			return err
		}

		ids := make([]uint, len(due))
		for index, delivery := range due {
			ids[index] = delivery.ID
		}
		return tx.Model(&models.CallbackDelivery{}).Where("id IN ?", ids).
			Update("next_attempt_at", now.Add(claimLease)).Error
	})
	return due, err
}

func (d Dispatcher) deliver(ctx context.Context, httpClient *http.Client, delivery models.CallbackDelivery) {
	var transaction models.PspTransaction
	var client models.Client
	err := d.DB.First(&transaction, "id = ?", delivery.TransactionID).Error
	if err == nil {
		err = d.DB.First(&client, transaction.ClientID).Error
	}
	if err != nil {
		log.Printf("callback: load data for delivery %d: %v", delivery.ID, err)
		return
	}

	if client.CallbackURL == "" || client.CallbackSecretEncrypted == "" {
		d.skip(delivery, "client has no callback URL or callback secret")
		return
	}
	secret, err := Decrypt(d.EncryptionKey, client.CallbackSecretEncrypted)
	if err != nil {
		log.Printf("callback: decrypt secret of client %d: %v", client.ID, err)
		d.recordFailure(delivery, "could not read callback secret")
		return
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	body, err := json.Marshal(callbackPayload{
		PspTransactionID: transaction.ID,
		MerchantOrderID:  transaction.MerchantOrderID,
		Status:           delivery.Status,
		Amount:           transaction.Amount.StringFixed(2),
		Currency:         transaction.Currency,
		Timestamp:        timestamp,
	})
	if err != nil {
		d.recordFailure(delivery, err.Error())
		return
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.CallbackURL, bytes.NewReader(body))
	if err != nil {
		d.recordFailure(delivery, err.Error())
		return
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-PSP-Timestamp", timestamp)
	request.Header.Set("X-PSP-Signature", Sign(secret, timestamp, body))

	response, err := httpClient.Do(request)
	if err != nil {
		d.recordFailure(delivery, err.Error())
		return
	}
	response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode > 299 {
		d.recordFailure(delivery, fmt.Sprintf("client answered with status %d", response.StatusCode))
		return
	}
	d.recordSuccess(delivery)
}

func (d Dispatcher) recordSuccess(delivery models.CallbackDelivery) {
	err := d.DB.Model(&models.CallbackDelivery{}).Where("id = ?", delivery.ID).Updates(map[string]any{
		"state":        models.DeliveryDelivered,
		"attempts":     delivery.Attempts + 1,
		"last_error":   "",
		"delivered_at": time.Now().UTC(),
	}).Error
	if err != nil {
		log.Printf("callback: save delivery %d: %v", delivery.ID, err)
	}
}

func (d Dispatcher) recordFailure(delivery models.CallbackDelivery, reason string) {
	attempts := delivery.Attempts + 1
	updates := map[string]any{"attempts": attempts, "last_error": reason}

	if attempts >= maxAttempts {
		updates["state"] = models.DeliveryGaveUp
		log.Printf("callback: giving up on delivery %d after %d attempts: %s", delivery.ID, attempts, reason)
	} else {
		delay := baseDelay * time.Duration(1<<min(attempts-1, maxBackoffStep))
		updates["next_attempt_at"] = time.Now().Add(delay)
	}

	if err := d.DB.Model(&models.CallbackDelivery{}).Where("id = ?", delivery.ID).Updates(updates).Error; err != nil {
		log.Printf("callback: save delivery %d: %v", delivery.ID, err)
	}
}

func (d Dispatcher) skip(delivery models.CallbackDelivery, reason string) {
	err := d.DB.Model(&models.CallbackDelivery{}).Where("id = ?", delivery.ID).Updates(map[string]any{
		"state":      models.DeliverySkipped,
		"last_error": reason,
	}).Error
	if err != nil {
		log.Printf("callback: save delivery %d: %v", delivery.ID, err)
	}
}
