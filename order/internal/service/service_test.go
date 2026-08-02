package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	errs "github.com/ekuzm/rocket-factory/order/internal/error"
	"github.com/ekuzm/rocket-factory/order/internal/model"
	"github.com/ekuzm/rocket-factory/order/internal/model/supplier"
	"github.com/ekuzm/rocket-factory/order/internal/service"
	mockOrder "github.com/ekuzm/rocket-factory/order/internal/service/mock"
	"github.com/ekuzm/rocket-factory/order/pkg/testutil"
)

func TestCreateOrder(t *testing.T) {
	type args struct {
		ctx     context.Context
		userID  uuid.UUID
		partIDs uuid.UUIDs
	}

	tests := []struct {
		name string
		args args
		want model.Order
		err  error
		mock func(*mockOrder.OrderRepository, *mockOrder.InventoryPort, *mockOrder.TransactionManager, args)
	}{
		{
			name: "ok: sums prices and saves order",
			args: args{
				ctx:    context.Background(),
				userID: testutil.TestUserID,
				partIDs: uuid.UUIDs{
					testutil.TestPartID,
				},
			},
			want: testutil.MakeOrder(t),
			err:  nil,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.InventoryPort, manager *mockOrder.TransactionManager, args args) {
				part := testutil.MakePart(t)
				order := testutil.MakeOrder(t)

				port.On("ListParts", args.ctx, supplier.Filter{UUIDs: args.partIDs}).Once().Return([]supplier.Part{part}, nil)
				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("Save", args.ctx, args.userID, []uuid.UUID(args.partIDs), part.Price).Once().Return(order, nil)
			},
		},
		{
			name: "invalid part IDs: returns domain error and does not call dependencies",
			args: args{
				ctx:     context.Background(),
				userID:  testutil.TestUserID,
				partIDs: uuid.UUIDs{},
			},
			want: model.Order{},
			err:  errs.ErrInvalidPartUUIDs,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.InventoryPort, manager *mockOrder.TransactionManager, args args) {
				port.AssertNotCalled(t, "ListParts", mock.Anything, mock.Anything)
				manager.AssertNotCalled(t, "Wrap", mock.Anything, mock.Anything)
				repo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
			},
		},
		{
			name: "inventory error: returns wrapped error and does not save",
			args: args{
				ctx:    context.Background(),
				userID: testutil.TestUserID,
				partIDs: uuid.UUIDs{
					testutil.TestPartID,
				},
			},
			want: model.Order{},
			err:  testutil.ErrInventoryPort,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.InventoryPort, manager *mockOrder.TransactionManager, args args) {
				port.On("ListParts", args.ctx, supplier.Filter{UUIDs: args.partIDs}).Once().Return(nil, testutil.ErrInventoryPort)
				manager.AssertNotCalled(t, "Wrap", mock.Anything, mock.Anything)
				repo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
			},
		},
		{
			name: "repository error: returns wrapped error",
			args: args{
				ctx:    context.Background(),
				userID: testutil.TestUserID,
				partIDs: uuid.UUIDs{
					testutil.TestPartID,
				},
			},
			want: model.Order{},
			err:  testutil.ErrRepository,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.InventoryPort, manager *mockOrder.TransactionManager, args args) {
				part := testutil.MakePart(t)

				port.On("ListParts", args.ctx, supplier.Filter{UUIDs: args.partIDs}).Once().Return([]supplier.Part{part}, nil)
				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("Save", args.ctx, args.userID, []uuid.UUID(args.partIDs), part.Price).Once().Return(model.Order{}, testutil.ErrRepository)
			},
		},
		{
			name: "ok: inventory returns empty parts, total price is zero",
			args: args{
				ctx:    context.Background(),
				userID: testutil.TestUserID,
				partIDs: uuid.UUIDs{
					testutil.TestPartID,
				},
			},
			want: func() model.Order {
				order := testutil.MakeOrder(t)
				order.TotalPrice = 0

				return order
			}(),
			err: nil,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.InventoryPort, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)
				order.TotalPrice = 0

				port.On("ListParts", args.ctx, supplier.Filter{UUIDs: args.partIDs}).Once().Return([]supplier.Part{}, nil)
				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("Save", args.ctx, args.userID, []uuid.UUID(args.partIDs), float64(0)).Once().Return(order, nil)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			repository := mockOrder.NewOrderRepository(t)
			inventoryPort := mockOrder.NewInventoryPort(t)
			paymentPort := mockOrder.NewPaymentPort(t)
			manager := mockOrder.NewTransactionManager(t)

			test.mock(repository, inventoryPort, manager, test.args)

			svc := service.New(repository, inventoryPort, paymentPort, manager)

			got, err := svc.CreateOrder(test.args.ctx, test.args.userID, test.args.partIDs)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Empty(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestGetOrder(t *testing.T) {
	type args struct {
		ctx     context.Context
		orderID uuid.UUID
	}

	tests := []struct {
		name string
		args args
		want model.Order
		err  error
		mock func(*mockOrder.OrderRepository, args)
	}{
		{
			name: "ok: returns order",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: testutil.MakeOrder(t),
			err:  nil,
			mock: func(repo *mockOrder.OrderRepository, args args) {
				order := testutil.MakeOrder(t)

				repo.On("GetByID", args.ctx, args.orderID).Once().Return(order, nil)
			},
		},
		{
			name: "repository error: returns wrapped error",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: model.Order{},
			err:  testutil.ErrRepository,
			mock: func(repo *mockOrder.OrderRepository, args args) {
				repo.On("GetByID", args.ctx, args.orderID).Once().Return(model.Order{}, testutil.ErrRepository)
			},
		},
		{
			name: "not found: returns domain error",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: model.Order{},
			err:  errs.ErrOrderNotFound,
			mock: func(repo *mockOrder.OrderRepository, args args) {
				repo.On("GetByID", args.ctx, args.orderID).Once().Return(model.Order{}, errs.ErrOrderNotFound)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			repository := mockOrder.NewOrderRepository(t)
			inventoryPort := mockOrder.NewInventoryPort(t)
			paymentPort := mockOrder.NewPaymentPort(t)
			manager := mockOrder.NewTransactionManager(t)

			test.mock(repository, test.args)

			svc := service.New(repository, inventoryPort, paymentPort, manager)

			got, err := svc.GetOrder(test.args.ctx, test.args.orderID)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Empty(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestCancelOrder(t *testing.T) {
	type args struct {
		ctx     context.Context
		orderID uuid.UUID
	}

	tests := []struct {
		name string
		args args
		want model.Order
		err  error
		mock func(*mockOrder.OrderRepository, *mockOrder.TransactionManager, args)
	}{
		{
			name: "ok: pending order becomes canceled",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: func() model.Order {
				order := testutil.MakeOrder(t)
				order.Status = model.StatusCanceled

				return order
			}(),
			err: nil,
			mock: func(repo *mockOrder.OrderRepository, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)

				canceledOrder := order
				canceledOrder.Status = model.StatusCanceled

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				repo.On("Update", args.ctx, canceledOrder).Once().Return(canceledOrder, nil)
			},
		},
		{
			name: "repository error on get: returns wrapped error",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: model.Order{},
			err:  testutil.ErrRepository,
			mock: func(repo *mockOrder.OrderRepository, manager *mockOrder.TransactionManager, args args) {
				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(model.Order{}, testutil.ErrRepository)
				repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			},
		},
		{
			name: "already canceled: returns domain error and does not update",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: model.Order{},
			err:  errs.ErrOrderAlreadyCanceled,
			mock: func(repo *mockOrder.OrderRepository, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)
				order.Status = model.StatusCanceled

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			},
		},
		{
			name: "already paid: returns domain error and does not update",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: model.Order{},
			err:  errs.ErrOrderAlreadyPaid,
			mock: func(repo *mockOrder.OrderRepository, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)
				order.Status = model.StatusPaid

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			},
		},
		{
			name: "repository error on update: returns wrapped error",
			args: args{
				ctx:     context.Background(),
				orderID: testutil.TestOrderID,
			},
			want: model.Order{},
			err:  testutil.ErrRepository,
			mock: func(repo *mockOrder.OrderRepository, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)

				canceledOrder := order
				canceledOrder.Status = model.StatusCanceled

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				repo.On("Update", args.ctx, canceledOrder).Once().Return(model.Order{}, testutil.ErrRepository)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			repository := mockOrder.NewOrderRepository(t)
			inventoryPort := mockOrder.NewInventoryPort(t)
			paymentPort := mockOrder.NewPaymentPort(t)
			manager := mockOrder.NewTransactionManager(t)

			test.mock(repository, manager, test.args)

			svc := service.New(repository, inventoryPort, paymentPort, manager)

			got, err := svc.CancelOrder(test.args.ctx, test.args.orderID)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Empty(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestPayOrder(t *testing.T) {
	type args struct {
		ctx           context.Context
		orderID       uuid.UUID
		paymentMethod model.PaymentMethod
	}

	tests := []struct {
		name string
		args args
		want model.Order
		err  error
		mock func(*mockOrder.OrderRepository, *mockOrder.PaymentPort, *mockOrder.TransactionManager, args)
	}{
		{
			name: "ok: pending order becomes paid",
			args: args{
				ctx:           context.Background(),
				orderID:       testutil.TestOrderID,
				paymentMethod: model.PaymentMethodCard,
			},
			want: func() model.Order {
				order := testutil.MakeOrder(t)
				order.PaymentMethod = model.PaymentMethodCard
				order.Status = model.StatusPaid
				order.TransactionID = testutil.TestTransactionID

				return order
			}(),
			err: nil,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.PaymentPort, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)

				paidOrder := order
				paidOrder.PaymentMethod = args.paymentMethod
				paidOrder.Status = model.StatusPaid
				paidOrder.TransactionID = testutil.TestTransactionID

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				port.On("PayOrder", args.ctx, args.orderID, args.paymentMethod).Once().Return(testutil.TestTransactionID, nil)
				repo.On("Update", args.ctx, paidOrder).Once().Return(paidOrder, nil)
			},
		},
		{
			name: "repository error on get: returns wrapped error",
			args: args{
				ctx:           context.Background(),
				orderID:       testutil.TestOrderID,
				paymentMethod: model.PaymentMethodCard,
			},
			want: model.Order{},
			err:  testutil.ErrRepository,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.PaymentPort, manager *mockOrder.TransactionManager, args args) {
				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(model.Order{}, testutil.ErrRepository)
				port.AssertNotCalled(t, "PayOrder", mock.Anything, mock.Anything, mock.Anything)
				repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			},
		},
		{
			name: "already canceled: returns domain error and does not pay",
			args: args{
				ctx:           context.Background(),
				orderID:       testutil.TestOrderID,
				paymentMethod: model.PaymentMethodCard,
			},
			want: model.Order{},
			err:  errs.ErrOrderAlreadyCanceled,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.PaymentPort, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)
				order.Status = model.StatusCanceled

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				port.AssertNotCalled(t, "PayOrder", mock.Anything, mock.Anything, mock.Anything)
				repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			},
		},
		{
			name: "already paid: returns domain error and does not pay",
			args: args{
				ctx:           context.Background(),
				orderID:       testutil.TestOrderID,
				paymentMethod: model.PaymentMethodCard,
			},
			want: model.Order{},
			err:  errs.ErrOrderAlreadyPaid,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.PaymentPort, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)
				order.Status = model.StatusPaid

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				port.AssertNotCalled(t, "PayOrder", mock.Anything, mock.Anything, mock.Anything)
				repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			},
		},
		{
			name: "payment port error: returns wrapped error and does not update",
			args: args{
				ctx:           context.Background(),
				orderID:       testutil.TestOrderID,
				paymentMethod: model.PaymentMethodCard,
			},
			want: model.Order{},
			err:  testutil.ErrPaymentPort,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.PaymentPort, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				port.On("PayOrder", args.ctx, args.orderID, args.paymentMethod).Once().Return(uuid.Nil, testutil.ErrPaymentPort)
				repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
			},
		},
		{
			name: "repository error on update: returns wrapped error",
			args: args{
				ctx:           context.Background(),
				orderID:       testutil.TestOrderID,
				paymentMethod: model.PaymentMethodCard,
			},
			want: model.Order{},
			err:  testutil.ErrRepository,
			mock: func(repo *mockOrder.OrderRepository, port *mockOrder.PaymentPort, manager *mockOrder.TransactionManager, args args) {
				order := testutil.MakeOrder(t)

				paidOrder := order
				paidOrder.PaymentMethod = args.paymentMethod
				paidOrder.Status = model.StatusPaid
				paidOrder.TransactionID = testutil.TestTransactionID

				manager.On("Wrap", args.ctx, mock.AnythingOfType("func(context.Context) error")).Once().Return(func(ctx context.Context, callback func(context.Context) error) error {
					return callback(ctx)
				})
				repo.On("GetByIDWithLock", args.ctx, args.orderID).Once().Return(order, nil)
				port.On("PayOrder", args.ctx, args.orderID, args.paymentMethod).Once().Return(testutil.TestTransactionID, nil)
				repo.On("Update", args.ctx, paidOrder).Once().Return(model.Order{}, testutil.ErrRepository)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			repository := mockOrder.NewOrderRepository(t)
			inventoryPort := mockOrder.NewInventoryPort(t)
			paymentPort := mockOrder.NewPaymentPort(t)
			manager := mockOrder.NewTransactionManager(t)

			test.mock(repository, paymentPort, manager, test.args)

			svc := service.New(repository, inventoryPort, paymentPort, manager)

			got, err := svc.PayOrder(test.args.ctx, test.args.orderID, test.args.paymentMethod)
			if test.err != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.err)
				require.Empty(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}
