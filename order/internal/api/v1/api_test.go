package v1_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	api "github.com/ekuzm/rocket-factory/order/internal/api/v1"
	"github.com/ekuzm/rocket-factory/order/internal/api/v1/dto"
	mockOrder "github.com/ekuzm/rocket-factory/order/internal/api/v1/mock"
	"github.com/ekuzm/rocket-factory/order/internal/model"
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
		want *orderV1.Order
		err  error
		mock func(service *mockOrder.OrderService, args args)
	}{
		{
			name: "ok: calls service, returns order",
			args: args{
				ctx: context.Background(),
				req: &orderV1.CreateOrderRequest{
					UserID:  testutil.TestUserID,
					PartIds: uuid.UUIDs{testutil.TestPartID},
				},
			},
			want: dto.OrderToAPI(testutil.MakeOrder(t)),
			err:  nil,
			mock: func(service *mockOrder.OrderService, args args) {
				order := testutil.MakeOrder(t)

				service.On("CreateOrder", args.ctx, args.req.UserID, args.req.PartIds).Once().Return(order, nil)
			},
		},
		{
			name: "service error: returns wrapped error",
			args: args{
				ctx: context.Background(),
				req: &orderV1.CreateOrderRequest{
					UserID:  testutil.TestUserID,
					PartIds: uuid.UUIDs{testutil.TestPartID},
				},
			},
			want: nil,
			err:  testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				service.On("CreateOrder", args.ctx, args.req.UserID, args.req.PartIds).Once().Return(model.Order{}, testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)

			test.mock(service, test.args)

			handler := api.New(service)

			got, err := handler.CreateOrder(test.args.ctx, test.args.req)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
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
			name: "ok: calls service, returns order",
			args: args{
				ctx: context.Background(),
				params: orderV1.GetOrderParams{
					OrderUUID: testutil.TestOrderID,
				},
			},
			want: dto.OrderToAPI(testutil.MakeOrder(t)),
			err:  nil,
			mock: func(service *mockOrder.OrderService, args args) {
				order := testutil.MakeOrder(t)

				service.On("GetOrder", args.ctx, args.params.OrderUUID).Once().Return(order, nil)
			},
		},
		{
			name: "service error: returns wrapped error",
			args: args{
				ctx: context.Background(),
				params: orderV1.GetOrderParams{
					OrderUUID: testutil.TestOrderID,
				},
			},
			want: nil,
			err:  testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				service.On("GetOrder", args.ctx, args.params.OrderUUID).Once().Return(model.Order{}, testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)

			test.mock(service, test.args)

			handler := api.New(service)

			got, err := handler.GetOrder(test.args.ctx, test.args.params)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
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
		want *orderV1.Order
		err  error
		mock func(service *mockOrder.OrderService, args args)
	}{
		{
			name: "ok: calls service, returns canceled order",
			args: args{
				ctx: context.Background(),
				params: orderV1.CancelOrderParams{
					OrderUUID: testutil.TestOrderID,
				},
			},
			want: func() *orderV1.Order {
				order := testutil.MakeOrder(t)
				order.Status = model.StatusCanceled

				return dto.OrderToAPI(order)
			}(),
			err: nil,
			mock: func(service *mockOrder.OrderService, args args) {
				order := testutil.MakeOrder(t)
				order.Status = model.StatusCanceled

				service.On("CancelOrder", args.ctx, args.params.OrderUUID).Once().Return(order, nil)
			},
		},
		{
			name: "service error: returns wrapped error",
			args: args{
				ctx: context.Background(),
				params: orderV1.CancelOrderParams{
					OrderUUID: testutil.TestOrderID,
				},
			},
			want: nil,
			err:  testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				service.On("CancelOrder", args.ctx, args.params.OrderUUID).Once().Return(model.Order{}, testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)

			test.mock(service, test.args)

			handler := api.New(service)

			got, err := handler.CancelOrder(test.args.ctx, test.args.params)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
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
		want *orderV1.Order
		err  error
		mock func(service *mockOrder.OrderService, args args)
	}{
		{
			name: "ok: maps payment method, calls service, returns paid order",
			args: args{
				ctx: context.Background(),
				req: &orderV1.PayOrderRequest{
					PaymentMethod: orderV1.PaymentMethodCARD,
				},
				params: orderV1.PayOrderParams{
					OrderUUID: testutil.TestOrderID,
				},
			},
			want: func() *orderV1.Order {
				order := testutil.MakeOrder(t)
				order.PaymentMethod = model.PaymentMethodCard
				order.Status = model.StatusPaid
				order.TransactionID = testutil.TestTransactionID

				return dto.OrderToAPI(order)
			}(),
			err: nil,
			mock: func(service *mockOrder.OrderService, args args) {
				order := testutil.MakeOrder(t)
				order.PaymentMethod = model.PaymentMethodCard
				order.Status = model.StatusPaid
				order.TransactionID = testutil.TestTransactionID

				paymentMethod := dto.PaymentMethodToModel(args.req.PaymentMethod)

				service.On("PayOrder", args.ctx, args.params.OrderUUID, paymentMethod).Once().Return(order, nil)
			},
		},
		{
			name: "service error: returns wrapped error",
			args: args{
				ctx: context.Background(),
				req: &orderV1.PayOrderRequest{
					PaymentMethod: orderV1.PaymentMethodCARD,
				},
				params: orderV1.PayOrderParams{
					OrderUUID: testutil.TestOrderID,
				},
			},
			want: nil,
			err:  testutil.ErrService,
			mock: func(service *mockOrder.OrderService, args args) {
				paymentMethod := dto.PaymentMethodToModel(args.req.PaymentMethod)

				service.On("PayOrder", args.ctx, args.params.OrderUUID, paymentMethod).Once().Return(model.Order{}, testutil.ErrService)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := mockOrder.NewOrderService(t)

			test.mock(service, test.args)

			handler := api.New(service)

			got, err := handler.PayOrder(test.args.ctx, test.args.req, test.args.params)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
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
			name: "ok: returns api error",
			args: args{
				ctx: context.Background(),
				err: testutil.ErrAPI,
			},
			want: &orderV1.GenericErrorStatusCode{
				StatusCode: testutil.ErrAPI.HTTPStatus(),
				Response: orderV1.GenericError{
					Code:    orderV1.NewOptInt(testutil.ErrAPI.HTTPStatus()),
					Message: orderV1.NewOptString(testutil.ErrAPI.Message()),
				},
			},
		},
		{
			name: "unknown error: returns internal server error",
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
			handler := api.New(service)

			got := handler.NewError(test.args.ctx, test.args.err)

			require.Equal(t, test.want, got)
		})
	}
}
