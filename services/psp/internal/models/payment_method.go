package models

type PaymentMethod struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"not null;uniqueIndex" json:"code"`
	DisplayName string `gorm:"not null" json:"displayName"`
	Active      bool   `gorm:"not null;default:true" json:"active"`
}
