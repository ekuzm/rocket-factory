package v1

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/ekuzm/rocket-factory/order/internal/api/v1/dto"
	"github.com/ekuzm/rocket-factory/order/internal/model"
	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
	orderV1 "github.com/ekuzm/rocket-factory/shared/pkg/openapi/order/v1"
)

type OrderService interface {
	CreateOrder(ctx context.Context, userID uuid.UUID, partIDs uuid.UUIDs) (model.Order, error)
	GetOrder(ctx context.Context, id uuid.UUID) (model.Order, error)
	CancelOrder(ctx context.Context, id uuid.UUID) (model.Order, error)
	PayOrder(ctx context.Context, id uuid.UUID, paymentMethod model.PaymentMethod) (model.Order, error)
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

func (a *api) CreateOrder(ctx context.Context, req *orderV1.CreateOrderRequest) (*orderV1.Order, error) {
	order, err := a.service.CreateOrder(ctx, req.UserID, req.PartIds)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return dto.OrderToAPI(order), nil
}

func (a *api) GetOrder(ctx context.Context, params orderV1.GetOrderParams) (*orderV1.Order, error) {
	order, err := a.service.GetOrder(ctx, params.OrderUUID)
	if err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}

	return dto.OrderToAPI(order), nil
}

func (a *api) CancelOrder(ctx context.Context, params orderV1.CancelOrderParams) (*orderV1.Order, error) {
	order, err := a.service.CancelOrder(ctx, params.OrderUUID)
	if err != nil {
		return nil, fmt.Errorf("cancel order: %w", err)
	}

	return dto.OrderToAPI(order), nil
}

func (a *api) PayOrder(ctx context.Context, req *orderV1.PayOrderRequest, params orderV1.PayOrderParams) (*orderV1.Order, error) {
	order, err := a.service.PayOrder(ctx, params.OrderUUID, dto.PaymentMethodToModel(req.PaymentMethod))
	if err != nil {
		return nil, fmt.Errorf("pay order: %w", err)
	}

	return dto.OrderToAPI(order), nil
}

func (a *api) Ping(ctx context.Context) error {
	return nil
}

func (a *api) NewError(ctx context.Context, err error) *orderV1.GenericErrorStatusCode {
	var apiError errs.APIError

	if errors.As(err, &apiError) {
		slog.Warn("Request failed", slog.Any("error", err))
		return &orderV1.GenericErrorStatusCode{
			StatusCode: apiError.HTTPStatus(),
			Response: orderV1.GenericError{
				Code:    orderV1.NewOptInt(apiError.HTTPStatus()),
				Message: orderV1.NewOptString(apiError.Message()),
			},
		}
	}

	slog.Error("Request failed with unexpected error", slog.Any("error", err))

	return &orderV1.GenericErrorStatusCode{
		StatusCode: http.StatusInternalServerError,
		Response: orderV1.GenericError{
			Code:    orderV1.NewOptInt(http.StatusInternalServerError),
			Message: orderV1.NewOptString("internal server error"),
		},
	}
}
