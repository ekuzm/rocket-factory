package entity

import (
	"github.com/google/uuid"
)

type OrderRow struct {
	ID            uuid.UUID     `db:"id"`
	UserID        uuid.UUID     `db:"user_id"`
	TotalPrice    float64       `db:"total_price"`
	TransactionID uuid.NullUUID `db:"transaction_id"`
	PaymentMethod PaymentMethod `db:"payment_method"`
	Status        Status        `db:"status"`
}

type OrderPartsRow struct {
	ID      uuid.UUID `db:"id"`
	OrderID uuid.UUID `db:"order_id"`
}

type OrderWithOrderPartsRow struct {
	ID            uuid.UUID     `db:"id"`
	UserID        uuid.UUID     `db:"user_id"`
	TotalPrice    float64       `db:"total_price"`
	TransactionID uuid.NullUUID `db:"transaction_id"`
	Status        Status        `db:"status"`
	PaymentMethod PaymentMethod `db:"payment_method"`

	PartID uuid.UUID `db:"part_id"`
}

func (or OrderRow) Values() []any {
	return []any{or.ID, or.UserID, or.TotalPrice, or.TransactionID, or.Status, or.PaymentMethod}
}

const OrdersTable = "orders"

const (
	OrdersTableColumnID            = "id"
	OrdersTableColumnUserID        = "user_id"
	OrdersTableColumnTotalPrice    = "total_price"
	OrdersTableColumnTransactionID = "transaction_id"
	OrdersTableColumnStatus        = "status"
	OrdersTableColumnPaymentMethod = "payment_method"
)

var OrdersTableColumns = []string{
	OrdersTableColumnID,
	OrdersTableColumnUserID,
	OrdersTableColumnTotalPrice,
	OrdersTableColumnTransactionID,
	OrdersTableColumnStatus,
	OrdersTableColumnPaymentMethod,
}

func (opr OrderPartsRow) Values() []any {
	return []any{opr.ID, opr.OrderID}
}

const OrderPartsTable = "order_parts"

const (
	OrderPartsTableColumnID      = "id"
	OrderPartsTableColumnOrderID = "order_id"
)

var OrderPartsTableColumns = []string{
	OrderPartsTableColumnID,
	OrderPartsTableColumnOrderID,
}

type Status string

const (
	StatusPendingPayment Status = "pending_payment"
	StatusPaid           Status = "paid"
	StatusCanceled       Status = "canceled"
)

type PaymentMethod string

const (
	PaymentMethodUnknown       PaymentMethod = "unknown"
	PaymentMethodCard          PaymentMethod = "card"
	PaymentMethodSBP           PaymentMethod = "sbp"
	PaymentMethodCreditCard    PaymentMethod = "credit_card"
	PaymentMethodInvestorMoney PaymentMethod = "investor_money"
)
