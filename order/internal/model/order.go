package model

import (
	"github.com/google/uuid"
)

type Order struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	PartIDs       uuid.UUIDs
	TotalPrice    float64
	TransactionID uuid.UUID
	PaymentMethod PaymentMethod
	Status        Status
}

type PaymentMethod int

const (
	PaymentMethodUnknown PaymentMethod = iota
	PaymentMethodCard
	PaymentMethodSBP
	PaymentMethodCreditCard
	PaymentMethodInvestorMoney
)

type Status int

const (
	StatusPendingPayment Status = iota
	StatusPaid
	StatusCanceled
)
