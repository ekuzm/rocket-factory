package payment

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	errs "github.com/ekuzm/rocket-factory/order/internal/error"
	"github.com/ekuzm/rocket-factory/order/internal/model"
	apierrs "github.com/ekuzm/rocket-factory/platform/pkg/error"
	paymentV1 "github.com/ekuzm/rocket-factory/shared/pkg/proto/payment/v1"
)

type adapter struct {
	grpcClient paymentV1.PaymentServiceClient
}

func New(grpcClient paymentV1.PaymentServiceClient) *adapter {
	return &adapter{
		grpcClient: grpcClient,
	}
}

func (a *adapter) PayOrder(ctx context.Context, orderID uuid.UUID, paymentMethod model.PaymentMethod) (uuid.UUID, error) {
	req := &paymentV1.PayOrderRequest{
		Id:            orderID.String(),
		PaymentMethod: paymentMethodToGRPC[paymentMethod],
	}

	resp, err := a.grpcClient.PayOrder(ctx, req)
	if err != nil {
		return uuid.Nil, fmt.Errorf("pay order: %w", apierrs.FromGRPCError(err))
	}

	transactionID, err := uuid.Parse(resp.TransactionId)
	if err != nil {
		return uuid.Nil, fmt.Errorf("transaction ID: %w", errs.ErrInvalidTransactionID)
	}

	return transactionID, nil
}
