package v1_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"errors"

	api "github.com/ekuzm/rocket-factory/order/internal/api/v1"
	"github.com/ekuzm/rocket-factory/order/internal/api/v1/dto"
	mockOrder "github.com/ekuzm/rocket-factory/order/internal/api/v1/mock"
	"github.com/ekuzm/rocket-factory/order/internal/model"
	orderDto "github.com/ekuzm/rocket-factory/order/internal/service/dto"
	"github.com/ekuzm/rocket-factory/order/pkg/testutil"
	orderV1 "github.com/ekuzm/rocket-factory/shared/pkg/openapi/order/v1"
)

func TestCreateOrder(t *testing.T) {
	type args struct {
		ctx context.Context
		req *orderV1.CreateOrderRequest
	}

	tests := []struct {
		name string
		args args
		want *orderV1.CreateOrderResponse
		err  error
		mock func(service *mockOrder.OrderService, args args)
	}{
		{
			name: "ok: calls service, returns response",
			args: args{
				ctx: context.Background(),
				req: &orderV1.CreateOrderRequest{
					UserUUID:  testutil.TestUserUUID,
					PartUuids: []uuid.UUID{testutil.TestPartUUID},
				},
			},
			want: &orderV1.CreateOrderResponse{
				UUID:       testutil.TestOrderUUID,
				TotalPrice: testutil.TestTotalPrice,
			},
			err: nil,
			mock: func(service *mockOrder.OrderService, args args) {
				summary := orderDto.Summary{
					OrderUUID:  testutil.TestOrderUUID,
					TotalPrice: testutil.TestTotalPrice,
				}

				service.On("CreateOrder", args.ctx, testutil.TestUserUUID, uuid.UUIDs{testutil.TestPartUUID}).Once().Return(summary, nil)
			},
		},
		{
			name: "service error: wrapped as create order",
			args: args{
				ctx: context.Background(),
				req: &orderV1.CreateOrderRequest{
					UserUUID:  testutil.TestUserUUID,
					PartUuids: []uuid.UUID{testutil.TestPartUUID},
				},
			},
			want: nil,
			err:  testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				service.On("CreateOrder", args.ctx, testutil.TestUserUUID, uuid.UUIDs{testutil.TestPartUUID}).Once().Return(orderDto.Summary{}, testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)
			test.mock(service, test.args)

			args := api.New(service)

			got, err := args.CreateOrder(test.args.ctx, test.args.req)

			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, test.want, got)
		})
	}
}

func TestGetOrder(t *testing.T) {
	type args struct {
		ctx    context.Context
		params orderV1.GetOrderParams
	}

	tests := []struct {
		name string
		args args
		want *orderV1.Order
		err  error
		mock func(service *mockOrder.OrderService, args args)
	}{
		{
			name: "ok: calls service, returns api order",
			args: args{
				ctx: context.Background(),
				params: orderV1.GetOrderParams{
					OrderUUID: testutil.TestOrderUUID,
				},
			},
			want: dto.OrderToAPI(testutil.MakeOrder(t)),
			err:  nil,
			mock: func(service *mockOrder.OrderService, args args) {
				order := testutil.MakeOrder(t)
				service.On("GetOrder", args.ctx, testutil.TestOrderUUID).Once().Return(order, nil)
			},
		},
		{
			name: "service error: wrapped as get order",
			args: args{
				ctx: context.Background(),
				params: orderV1.GetOrderParams{
					OrderUUID: testutil.TestOrderUUID,
				},
			},
			err: testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				service.On("GetOrder", args.ctx, testutil.TestOrderUUID).Once().Return(model.Order{}, testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)
			test.mock(service, test.args)

			args := api.New(service)
			got, err := args.GetOrder(test.args.ctx, test.args.params)

			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, test.want, got)
		})
	}
}

func TestCancelOrder(t *testing.T) {
	type args struct {
		ctx    context.Context
		params orderV1.CancelOrderParams
	}

	tests := []struct {
		name string
		args args
		want *orderV1.NoContent
		err  error
		mock func(service *mockOrder.OrderService, args args)
	}{
		{
			name: "ok: calls service, returns 204 no content",
			args: args{
				ctx: context.Background(),
				params: orderV1.CancelOrderParams{
					OrderUUID: testutil.TestOrderUUID,
				},
			},
			want: &orderV1.NoContent{
				Code:    http.StatusNoContent,
				Message: testutil.TestNoContentMessage,
			},
			err: nil,
			mock: func(service *mockOrder.OrderService, args args) {
				service.On("CancelOrder", args.ctx, testutil.TestOrderUUID).Once().Return(nil)
			},
		},
		{
			name: "service error: wrapped as cancel order",
			args: args{
				ctx: context.Background(),
				params: orderV1.CancelOrderParams{
					OrderUUID: testutil.TestOrderUUID,
				},
			},
			want: nil,
			err:  testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				service.On("CancelOrder", args.ctx, testutil.TestOrderUUID).Once().Return(testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)
			test.mock(service, test.args)

			args := api.New(service)

			got, err := args.CancelOrder(test.args.ctx, test.args.params)

			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, test.want, got)
		})
	}
}

func TestPayOrder(t *testing.T) {
	type args struct {
		ctx    context.Context
		req    *orderV1.PayOrderRequest
		params orderV1.PayOrderParams
	}

	tests := []struct {
		name string
		args args
		want *orderV1.PayOrderResponse
		err  error
		mock func(service *mockOrder.OrderService, args args)
	}{
		{
			name: "ok: maps payment method, calls service, returns transaction uuid",
			args: args{
				ctx: context.Background(),
				req: &orderV1.PayOrderRequest{
					PaymentMethod: orderV1.PaymentMethodCARD,
				},
				params: orderV1.PayOrderParams{
					OrderUUID: testutil.TestOrderUUID,
				},
			},
			want: &orderV1.PayOrderResponse{
				TransactionUUID: testutil.TestTransactionUUID,
			},
			err: nil,
			mock: func(service *mockOrder.OrderService, args args) {
				paymentMethod := dto.PaymentMethodToModel[args.req.PaymentMethod]

				service.On("PayOrder", args.ctx, testutil.TestOrderUUID, paymentMethod).Once().Return(testutil.TestTransactionUUID, nil)
			},
		},
		{
			name: "service error: wrapped as pay order",
			args: args{
				ctx: context.Background(),
				req: &orderV1.PayOrderRequest{
					PaymentMethod: orderV1.PaymentMethodCARD,
				},
				params: orderV1.PayOrderParams{
					OrderUUID: testutil.TestOrderUUID,
				},
			},
			want: nil,
			err:  testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				paymentMethod := dto.PaymentMethodToModel[args.req.PaymentMethod]
				service.On("PayOrder", args.ctx, testutil.TestOrderUUID, paymentMethod).Once().Return(uuid.Nil, testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)
			test.mock(service, test.args)

			args := api.New(service)

			got, err := args.PayOrder(test.args.ctx, test.args.req, test.args.params)

			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, test.want, got)
		})
	}
}

func TestNewError(t *testing.T) {
	type args struct {
		ctx context.Context
		err error
	}

	tests := []struct {
		name string
		args args
		want *orderV1.GenericErrorStatusCode
	}{
		{
			name: "ok: api error",
			args: args{
				ctx: context.Background(),
				err: testutil.ErrAPI,
			},
			want: &orderV1.GenericErrorStatusCode{
				StatusCode: testutil.ErrAPI.Code,
				Response: orderV1.GenericError{
					Code:    orderV1.NewOptInt(testutil.ErrAPI.Code),
					Message: orderV1.NewOptString(testutil.ErrAPI.Msg),
				},
			},
		},
		{
			name: "error: internal server error",
			args: args{
				ctx: context.Background(),
				err: errors.New("some error"),
			},
			want: &orderV1.GenericErrorStatusCode{
				StatusCode: http.StatusInternalServerError,
				Response: orderV1.GenericError{
					Code:    orderV1.NewOptInt(http.StatusInternalServerError),
					Message: orderV1.NewOptString("internal server error"),
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)

			api := api.New(service)

			resp := api.NewError(test.args.ctx, test.args.err)

			require.Equal(t, resp, test.want)
		})
	}
}
