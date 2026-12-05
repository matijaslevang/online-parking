package models

type ClientPaymentMethod struct {
	ID              uint   `gorm:"primaryKey" json:"id"`
	ClientID        uint   `gorm:"not null;uniqueIndex:idx_client_method" json:"clientId"`
	PaymentMethodID uint   `gorm:"not null;uniqueIndex:idx_client_method" json:"paymentMethodId"`
	Active          bool   `gorm:"not null" json:"active"`
	Config          string `json:"-"`
}
