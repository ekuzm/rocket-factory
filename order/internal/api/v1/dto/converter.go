package dto

import (
	"github.com/ekuzm/rocket-factory/order/internal/model"
	orderV1 "github.com/ekuzm/rocket-factory/shared/pkg/openapi/order/v1"
)

func OrderToAPI(order model.Order) *orderV1.Order {
	return &orderV1.Order{
		ID:            order.ID,
		UserID:        order.UserID,
		PartIds:       order.PartIDs,
		TotalPrice:    float64(order.TotalPrice),
		TransactionID: orderV1.NewOptUUID(order.TransactionID),
		PaymentMethod: orderV1.NewOptPaymentMethod(paymentMethodToAPI(order.PaymentMethod)),
		Status:        statusToAPI(order.Status),
	}
}

func paymentMethodToAPI(paymentMethod model.PaymentMethod) orderV1.PaymentMethod {
	switch paymentMethod {
	case model.PaymentMethodSBP:
		return orderV1.PaymentMethodSBP
	case model.PaymentMethodCard:
		return orderV1.PaymentMethodCARD
	case model.PaymentMethodCreditCard:
		return orderV1.PaymentMethodCREDITCARD
	case model.PaymentMethodInvestorMoney:
		return orderV1.PaymentMethodINVESTORMONEY
	default:
		return orderV1.PaymentMethodUNKNOWN
	}
}

func statusToAPI(status model.Status) orderV1.OrderStatus {
	switch status {
	case model.StatusPaid:
		return orderV1.OrderStatusPAID
	case model.StatusCanceled:
		return orderV1.OrderStatusCANCELED
	case model.StatusPendingPayment:
		return orderV1.OrderStatusPENDINGPAYMENT
	default:
		return orderV1.OrderStatusPENDINGPAYMENT
	}
}

func PaymentMethodToModel(paymentMethod orderV1.PaymentMethod) model.PaymentMethod {
	switch paymentMethod {
	case orderV1.PaymentMethodSBP:
		return model.PaymentMethodSBP
	case orderV1.PaymentMethodCARD:
		return model.PaymentMethodCard
	case orderV1.PaymentMethodCREDITCARD:
		return model.PaymentMethodCreditCard
	case orderV1.PaymentMethodINVESTORMONEY:
		return model.PaymentMethodInvestorMoney
	default:
		return model.PaymentMethodUnknown
	}
}
