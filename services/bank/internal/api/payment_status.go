package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"bank/internal/models"
	"bank/internal/pspnotify"
	"bank/internal/signature"
)

type paymentStatusRequest struct {
	MerchantID   string `json:"merchantId"`
	STAN         string `json:"stan"`
	PSPTimestamp string `json:"pspTimestamp"`
}

// Status lets the PSP find a payment by merchantId + stan + pspTimestamp (spec, table 2), for example when
// the bank's answer or notification never reached the PSP. It is a signed POST, so the query cannot be changed.
func (h PaymentHandler) Status(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	err = signature.Verify(h.PSPSecret, r.Header.Get("X-PSP-Timestamp"), body, r.Header.Get("X-PSP-Signature"), time.Now())
	if err != nil {
		log.Printf("status request rejected: invalid PSP signature from %s", r.RemoteAddr)
		writeError(w, http.StatusUnauthorized, "invalid signature")
		return
	}

	var request paymentStatusRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	pspTimestamp, err := time.Parse(time.RFC3339, request.PSPTimestamp)
	if err != nil {
		writeError(w, http.StatusBadRequest, "pspTimestamp must be an RFC 3339 timestamp")
		return
	}

	if err := pspnotify.ExpireOverdue(h.DB); err != nil {
		log.Printf("expire overdue payments: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load payment")
		return
	}

	var payment models.Payment
	err = h.DB.Preload("Merchant").
		Joins("JOIN merchants ON merchants.id = payments.merchant_id").
		Where("merchants.merchant_id = ? AND payments.stan = ? AND payments.psp_timestamp = ?", request.MerchantID, request.STAN, pspTimestamp.UTC()).
		First(&payment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}
	if err != nil {
		log.Printf("load payment for merchant %s, stan %s: %v", request.MerchantID, request.STAN, err)
		writeError(w, http.StatusInternalServerError, "could not load payment")
		return
	}
	writeJSON(w, http.StatusOK, pspnotify.NewStatusMessage(payment))
}
