package v1

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/ekuzm/rocket-factory/order/internal/api/v1/dto"
	"github.com/ekuzm/rocket-factory/order/internal/model"
	orderDto "github.com/ekuzm/rocket-factory/order/internal/service/dto"
	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
	orderV1 "github.com/ekuzm/rocket-factory/shared/pkg/openapi/order/v1"
)

type OrderService interface {
	CreateOrder(ctx context.Context, userUUID uuid.UUID, partUUIDs uuid.UUIDs) (orderDto.Summary, error)
	GetOrder(ctx context.Context, uuid uuid.UUID) (model.Order, error)
	CancelOrder(ctx context.Context, uuid uuid.UUID) error
	PayOrder(ctx context.Context, uuid uuid.UUID, paymentMethod model.PaymentMethod) (uuid.UUID, error)
}

type api struct {
	service OrderService
	orderV1.UnimplementedHandler
}

func New(service OrderService) *api {
	return &api{
		service: service,
	}
}

func (a *api) CreateOrder(ctx context.Context, req *orderV1.CreateOrderRequest) (*orderV1.CreateOrderResponse, error) {
	summary, err := a.service.CreateOrder(ctx, req.UserUUID, req.PartUuids)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return &orderV1.CreateOrderResponse{UUID: summary.OrderUUID, TotalPrice: summary.TotalPrice}, nil
}

func (a *api) GetOrder(ctx context.Context, params orderV1.GetOrderParams) (*orderV1.Order, error) {
	order, err := a.service.GetOrder(ctx, params.OrderUUID)
	if err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}

	return dto.OrderToAPI(order), nil
}

func (a *api) CancelOrder(ctx context.Context, params orderV1.CancelOrderParams) (*orderV1.NoContent, error) {
	err := a.service.CancelOrder(ctx, params.OrderUUID)
	if err != nil {
		return nil, fmt.Errorf("cancel order: %w", err)
	}

	return &orderV1.NoContent{Code: http.StatusNoContent, Message: "order successfully cancelled"}, nil
}

func (a *api) PayOrder(ctx context.Context, req *orderV1.PayOrderRequest, params orderV1.PayOrderParams) (*orderV1.PayOrderResponse, error) {
	transactionUUID, err := a.service.PayOrder(ctx, params.OrderUUID, dto.PaymentMethodToModel[req.PaymentMethod])
	if err != nil {
		return nil, fmt.Errorf("pay order: %w", err)
	}

	return &orderV1.PayOrderResponse{TransactionUUID: transactionUUID}, nil
}

func (a *api) Ping(ctx context.Context) error {
	return nil
}

func (a *api) NewError(ctx context.Context, err error) *orderV1.GenericErrorStatusCode {
	var apiError *errs.APIError
	if errors.As(err, &apiError) {
		return &orderV1.GenericErrorStatusCode{
			StatusCode: apiError.Code,
			Response: orderV1.GenericError{
				Code:    orderV1.NewOptInt(apiError.Code),
				Message: orderV1.NewOptString(apiError.Msg),
			},
		}
	}

	return &orderV1.GenericErrorStatusCode{
		StatusCode: http.StatusInternalServerError,
		Response: orderV1.GenericError{
			Code:    orderV1.NewOptInt(http.StatusInternalServerError),
			Message: orderV1.NewOptString("internal server error"),
		},
	}
}
