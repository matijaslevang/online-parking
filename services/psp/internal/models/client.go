package models

import "time"

type Client struct {
	ID                      uint      `gorm:"primaryKey" json:"id"`
	MerchantID              string    `gorm:"not null;uniqueIndex" json:"merchantId"`
	Name                    string    `gorm:"not null;uniqueIndex" json:"name"`
	Email                   string    `gorm:"not null;uniqueIndex" json:"email"`
	ContactFirstName        string    `gorm:"not null" json:"contactFirstName"`
	ContactLastName         string    `gorm:"not null" json:"contactLastName"`
	SuccessURL              string    `json:"successUrl"`
	FailedURL               string    `json:"failedUrl"`
	ErrorURL                string    `json:"errorUrl"`
	CallbackURL             string    `json:"callbackUrl"`
	BankMerchantID          string    `json:"bankMerchantId"`
	CallbackSecretEncrypted string    `gorm:"not null;default:''" json:"-"`
	Active                  bool      `gorm:"not null;default:true" json:"active"`
	KeycloakUserID          string    `gorm:"not null;uniqueIndex" json:"-"`
	CreatedByUserID         string    `gorm:"not null" json:"-"`
	CreatedAt               time.Time `json:"createdAt"`
}
