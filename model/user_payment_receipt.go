// user_payment_receipt.go

package model

import (
	"gorm.io/gorm"
)

// UserPaymentReceipt struct
type UserPaymentReceipt struct {
	gorm.Model
	FullName         string
	Address          string
	PinCode          string `gorm:"not null" json:"pinCode"`
	WhatsappMobileNo string `gorm:"not null" json:"whatsappMobileNo"`
	Age              int    `gorm:"not null" json:"age"`
	Email            string `gorm:"not null" json:"email"`
	Education        string `gorm:"not null" json:"education"`
	Profession       string `gorm:"not null" json:"profession"`
	Organizations    string `gorm:"not null" json:"organizations"`
	AdharCardNumber  string `gorm:"not null" json:"adharCardNumber"`
	PaymentMethod    string `gorm:"not null;default:'UPI'" json:"paymentMethod"`
	Screenshot       string `gorm:"not null" json:"screenshot"`
}

type APIUserPaymentReceipt struct {
	ID               uint
	FullName         string
	Address          string
	PinCode          string
	WhatsappMobileNo string
	Age              int
	Email            string
	Education        string
	Profession       string
	Organizations    string
	PaymentMethod    string
	Screenshot       string
}
