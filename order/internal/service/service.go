package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	api "github.com/ekuzm/rocket-factory/order/internal/api/v1"
	errs "github.com/ekuzm/rocket-factory/order/internal/error"
	"github.com/ekuzm/rocket-factory/order/internal/model"
	"github.com/ekuzm/rocket-factory/order/internal/model/supplier"
)

type OrderRepository interface {
	Save(ctx context.Context, userID uuid.UUID, partIDs uuid.UUIDs, totalPrice float64) (model.Order, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Order, error)
	GetByIDWithLock(ctx context.Context, id uuid.UUID) (model.Order, error)
	Update(ctx context.Context, order model.Order) (model.Order, error)
}

type InventoryPort interface {
	ListParts(ctx context.Context, filter supplier.Filter) ([]supplier.Part, error)
}

type PaymentPort interface {
	PayOrder(ctx context.Context, orderUUID uuid.UUID, paymentMethod model.PaymentMethod) (uuid.UUID, error)
}

type TransactionManager interface {
	Wrap(context.Context, func(context.Context) error) error
}

var _ api.OrderService = (*service)(nil)

type service struct {
	repository    OrderRepository
	inventoryPort InventoryPort
	paymentPort   PaymentPort
	manager       TransactionManager
}

func New(
	repository OrderRepository,
	inventoryPort InventoryPort,
	paymentPort PaymentPort,
	manager TransactionManager,
) *service {
	return &service{
		repository:    repository,
		inventoryPort: inventoryPort,
		paymentPort:   paymentPort,
		manager:       manager,
	}
}

func (s *service) CreateOrder(ctx context.Context, userUUID uuid.UUID, partUUIDs uuid.UUIDs) (model.Order, error) {
	if len(partUUIDs) == 0 {
		return model.Order{}, errs.ErrInvalidPartUUIDs
	}

	parts, err := s.inventoryPort.ListParts(ctx, supplier.Filter{UUIDs: partUUIDs})
	if err != nil {
		return model.Order{}, fmt.Errorf("inventory port: %w", err)
	}

	var order model.Order
	err = s.manager.Wrap(ctx, func(ctx context.Context) error {
		saved, errSave := s.repository.Save(ctx, userUUID, partUUIDs, calculateTotalPrice(parts))
		if errSave != nil {
			return fmt.Errorf("save order: %w", errSave)
		}

		order = saved

		return nil
	})
	if err != nil {
		return model.Order{}, fmt.Errorf("transaction wrapper: %w", err)
	}

	return order, nil
}

func calculateTotalPrice(parts []supplier.Part) float64 {
	var total float64

	for _, part := range parts {
		total += part.Price
	}

	return total
}

func (s *service) GetOrder(ctx context.Context, uuid uuid.UUID) (model.Order, error) {
	order, err := s.repository.GetByID(ctx, uuid)
	if err != nil {
		return model.Order{}, fmt.Errorf("repository: %w", err)
	}

	return order, nil
}

func (s *service) CancelOrder(ctx context.Context, uuid uuid.UUID) (model.Order, error) {
	var order model.Order

	err := s.manager.Wrap(ctx, func(ctx context.Context) error {
		curr, err := s.repository.GetByIDWithLock(ctx, uuid)
		if err != nil {
			return fmt.Errorf("repository: %w", err)
		}

		if curr.Status == model.StatusCanceled {
			return errs.ErrOrderAlreadyCanceled
		}

		if curr.Status == model.StatusPaid {
			return errs.ErrOrderAlreadyPaid
		}

		curr.Status = model.StatusCanceled

		canceled, err := s.repository.Update(ctx, curr)
		if err != nil {
			return fmt.Errorf("repository: %w", err)
		}

		order = canceled

		return nil
	})
	if err != nil {
		return model.Order{}, err
	}

	return order, nil
}

func (s *service) PayOrder(ctx context.Context, orderUUID uuid.UUID, paymentMethod model.PaymentMethod) (model.Order, error) {
	var order model.Order

	err := s.manager.Wrap(ctx, func(ctx context.Context) error {
		curr, err := s.repository.GetByIDWithLock(ctx, orderUUID)
		if err != nil {
			return fmt.Errorf("get order by uuid with lock : %w", err)
		}

		if curr.Status == model.StatusCanceled {
			return errs.ErrOrderAlreadyCanceled
		}

		if curr.Status == model.StatusPaid {
			return errs.ErrOrderAlreadyPaid
		}

		id, err := s.paymentPort.PayOrder(ctx, orderUUID, paymentMethod)
		if err != nil {
			return fmt.Errorf("pay order: %w", err)
		}

		curr.PaymentMethod = paymentMethod
		curr.Status = model.StatusPaid
		curr.TransactionID = id

		paid, err := s.repository.Update(ctx, curr)
		if err != nil {
			return fmt.Errorf("repository: %w", err)
		}

		order = paid

		return nil
	})
	if err != nil {
		return model.Order{}, err
	}

	return order, nil
}
