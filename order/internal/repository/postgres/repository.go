package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	errs "github.com/ekuzm/rocket-factory/order/internal/error"
	"github.com/ekuzm/rocket-factory/order/internal/model"
	"github.com/ekuzm/rocket-factory/order/internal/repository/postgres/entity"
)

type repository struct {
	pool Pool
}

func New(pool *pgxpool.Pool) *repository {
	return &repository{
		pool: Pool{pool},
	}
}

var (
	sqlDefault = sq.Expr("DEFAULT")
	psql       = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
)

func (r *repository) Save(ctx context.Context, userID uuid.UUID, partIDs uuid.UUIDs, totalPrice float64) (model.Order, error) {
	orderRow, err := r.insertOrder(ctx, userID, totalPrice)
	if err != nil {
		return model.Order{}, fmt.Errorf("insert order: %w", err)
	}

	partsRow, err := r.insertOrderParts(ctx, orderRow.ID, partIDs)
	if err != nil {
		return model.Order{}, fmt.Errorf("insert order parts: %w", err)
	}

	return entity.OrderToModel(orderRow, partsRow), nil
}

func (r *repository) insertOrder(ctx context.Context, userID uuid.UUID, totalPrice float64) (entity.OrderRow, error) {
	orders := psql.Insert(entity.OrdersTable).
		Columns(entity.OrdersTableColumns...).
		Values(sqlDefault, userID, totalPrice, sqlDefault, sqlDefault, sqlDefault).
		Suffix("RETURNING " + strings.Join(entity.OrdersTableColumns, ", "))

	var row entity.OrderRow
	err := r.pool.Get(ctx, &row, orders)
	if err != nil {
		return entity.OrderRow{}, fmt.Errorf("execute insert query into orders table: %w", err)
	}

	return row, nil
}

func (r *repository) insertOrderParts(ctx context.Context, orderID uuid.UUID, partIDs uuid.UUIDs) ([]entity.OrderPartsRow, error) {
	if len(partIDs) == 0 {
		return []entity.OrderPartsRow{}, nil
	}

	orderParts := psql.Insert(entity.OrderPartsTable).
		Columns(entity.OrderPartsTableColumns...).
		Suffix("RETURNING " + strings.Join(entity.OrderPartsTableColumns, ", "))

	for _, partID := range partIDs {
		orderParts = orderParts.Values(partID, orderID)
	}

	var rows []entity.OrderPartsRow
	err := r.pool.Select(ctx, &rows, orderParts)
	if err != nil {
		return nil, fmt.Errorf("execute insert query into order parts table: %w", err)
	}

	return rows, nil
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (model.Order, error) {
	const query = `
		SELECT
			o.id,
			o.user_id,
			o.total_price,
			o.transaction_id,
			o.status,
			o.payment_method,
			op.id AS part_id
		FROM orders AS o
		JOIN order_parts AS op
			ON op.order_id = o.id
		WHERE o.id = $1
	`

	var rows []entity.OrderWithOrderPartsRow
	if err := r.pool.SelectSQL(ctx, &rows, query, id); err != nil {
		return model.Order{}, fmt.Errorf("execute select order with parts query: %w", err)
	}

	if len(rows) == 0 {
		return model.Order{}, errs.ErrOrderNotFound
	}

	return entity.OrderWithOrderPartsToModel(rows), nil
}

func (r *repository) GetByIDWithLock(ctx context.Context, id uuid.UUID) (model.Order, error) {
	const query = `
		SELECT
			o.id,
			o.user_id,
			o.total_price,
			o.transaction_id,
			o.status,
			o.payment_method,
			op.id AS part_id
		FROM orders AS o
		JOIN order_parts AS op
			ON op.order_id = o.id
		WHERE o.id = $1
        FOR UPDATE OF o
	`

	var rows []entity.OrderWithOrderPartsRow
	if err := r.pool.SelectSQL(ctx, &rows, query, id); err != nil {
		return model.Order{}, fmt.Errorf("execute select order with parts query: %w", err)
	}

	if len(rows) == 0 {
		return model.Order{}, errs.ErrOrderNotFound
	}

	return entity.OrderWithOrderPartsToModel(rows), nil
}

func (r *repository) Update(ctx context.Context, order model.Order) (model.Order, error) {
	orders := psql.Update(entity.OrdersTable).
		Set(entity.OrdersTableColumnTransactionID, order.TransactionID).
		Set(entity.OrdersTableColumnPaymentMethod, entity.PaymentMethodToSchema(order.PaymentMethod)).
		Set(entity.OrdersTableColumnStatus, entity.StatusToSchema(order.Status)).
		Where(sq.Eq{entity.OrdersTableColumnID: order.ID}).
		Suffix("RETURNING " + strings.Join(entity.OrdersTableColumns, ", "))

	var row entity.OrderRow
	err := r.pool.Get(ctx, &row, orders)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Order{}, errs.ErrOrderNotFound
		}

		return model.Order{}, fmt.Errorf("execute update query on orders table: %w", err)
	}

	return entity.OrderToModelWithPartIDs(row, order.PartIDs), nil
}
