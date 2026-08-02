package entity

import (
	"github.com/google/uuid"

	"github.com/ekuzm/rocket-factory/order/internal/model"
)

func OrderToSchema(order model.Order) OrderRow {
	return OrderRow{
		ID:            order.ID,
		UserID:        order.UserID,
		TotalPrice:    order.TotalPrice,
		TransactionID: uuid.NullUUID{UUID: order.TransactionID, Valid: order.TransactionID != uuid.Nil},
		PaymentMethod: PaymentMethodToSchema(order.PaymentMethod),
		Status:        StatusToSchema(order.Status),
	}
}

func OrderToModel(order OrderRow, parts []OrderPartsRow) model.Order {
	var transactionID uuid.UUID
	if order.TransactionID.Valid {
		transactionID = order.TransactionID.UUID
	}

	partIDs := make([]uuid.UUID, 0, len(parts))
	for _, part := range parts {
		partIDs = append(partIDs, part.ID)
	}

	return model.Order{
		ID:            order.ID,
		UserID:        order.UserID,
		PartIDs:       partIDs,
		TotalPrice:    order.TotalPrice,
		TransactionID: transactionID,
		PaymentMethod: paymentMethodToModel(order.PaymentMethod),
		Status:        statusToModel(order.Status),
	}
}

func OrderToModelWithPartIDs(order OrderRow, partIDs uuid.UUIDs) model.Order {
	var transactionID uuid.UUID
	if order.TransactionID.Valid {
		transactionID = order.TransactionID.UUID
	}

	return model.Order{
		ID:            order.ID,
		UserID:        order.UserID,
		PartIDs:       partIDs,
		TotalPrice:    order.TotalPrice,
		TransactionID: transactionID,
		PaymentMethod: paymentMethodToModel(order.PaymentMethod),
		Status:        statusToModel(order.Status),
	}
}

func OrderWithOrderPartsToModel(rows []OrderWithOrderPartsRow) model.Order {
	if len(rows) == 0 {
		return model.Order{}
	}

	partIDs := make(uuid.UUIDs, 0, len(rows))
	for _, order := range rows {
		partIDs = append(partIDs, order.PartID)
	}

	row := rows[0]

	var transactionID uuid.UUID
	if row.TransactionID.Valid {
		transactionID = row.TransactionID.UUID
	}

	return model.Order{
		ID:            row.ID,
		UserID:        row.UserID,
		PartIDs:       partIDs,
		TotalPrice:    row.TotalPrice,
		TransactionID: transactionID,
		PaymentMethod: paymentMethodToModel(row.PaymentMethod),
		Status:        statusToModel(row.Status),
	}
}

func PaymentMethodToSchema(paymentMethod model.PaymentMethod) PaymentMethod {
	switch paymentMethod {
	case model.PaymentMethodCard:
		return PaymentMethodCard
	case model.PaymentMethodSBP:
		return PaymentMethodSBP
	case model.PaymentMethodCreditCard:
		return PaymentMethodCreditCard
	case model.PaymentMethodInvestorMoney:
		return PaymentMethodInvestorMoney
	default:
		return PaymentMethodUnknown
	}
}

func paymentMethodToModel(paymentMethod PaymentMethod) model.PaymentMethod {
	switch paymentMethod {
	case PaymentMethodCard:
		return model.PaymentMethodCard
	case PaymentMethodSBP:
		return model.PaymentMethodSBP
	case PaymentMethodCreditCard:
		return model.PaymentMethodCreditCard
	case PaymentMethodInvestorMoney:
		return model.PaymentMethodInvestorMoney
	default:
		return model.PaymentMethodUnknown
	}
}

func StatusToSchema(status model.Status) Status {
	switch status {
	case model.StatusPaid:
		return StatusPaid
	case model.StatusCanceled:
		return StatusCanceled
	default:
		return StatusPendingPayment
	}
}

func statusToModel(status Status) model.Status {
	switch status {
	case StatusPaid:
		return model.StatusPaid
	case StatusCanceled:
		return model.StatusCanceled
	default:
		return model.StatusPendingPayment
	}
}
