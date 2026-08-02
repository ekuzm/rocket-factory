package testutil

import (
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/ekuzm/rocket-factory/order/internal/model"
	"github.com/ekuzm/rocket-factory/order/internal/model/supplier"
	errs "github.com/ekuzm/rocket-factory/platform/pkg/error"
)

var (
	TestOrderID       = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	TestUserID        = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	TestTransactionID = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	TestPartID        = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	TestCreatedAt     = time.Date(2009, time.April, 12, 12, 32, 45, 9, time.Local)
)

const (
	TestTotalPrice       = 15.75
	TestPartPrice        = 15.75
	TestNoContentMessage = "order successfully cancelled"
)

var (
	ErrAPI           = errs.NewHTTPError("api error", http.StatusTeapot)
	ErrService       = errors.New("order service error")
	ErrRepository    = errors.New("order repository error")
	ErrInventoryPort = errors.New("inventory port error")
	ErrPaymentPort   = errors.New("payment port error")
)

func MakeOrder(t *testing.T) model.Order {
	t.Helper()

	return model.Order{
		ID:     TestOrderID,
		UserID: TestUserID,
		PartIDs: uuid.UUIDs{
			TestPartID,
		},
		TotalPrice:    TestTotalPrice,
		PaymentMethod: model.PaymentMethodCard,
		Status:        model.StatusPendingPayment,
	}
}

func MakePart(t *testing.T) supplier.Part {
	t.Helper()

	return supplier.Part{
		ID:            TestPartID,
		Name:          "test-part-name",
		Description:   "test-part-description",
		Price:         TestPartPrice,
		StockQuantity: 20,
		Category:      supplier.CategoryEngine,
		Dimensions: &supplier.Dimensions{
			Length: 2.4,
			Width:  1.2,
			Height: 2.4,
			Weight: 22.8,
		},
		Manufacturer: &supplier.Manufacturer{
			Name:    "test-manufacturer-name",
			Country: "test-manufacturer-country",
			Website: "https://test-manufacturer-website",
		},
		Tags: []string{"test-tags"},
		Metadata: map[string]*supplier.Value{
			"string": {
				StringValue: lo.ToPtr("string"),
			},
		},
	}
}

func MatchOrderInput(t *testing.T, order model.Order, userID uuid.UUID, partIDs uuid.UUIDs, totalPrice float64) bool {
	t.Helper()

	if err := uuid.Validate(order.ID.String()); err != nil {
		return false
	}

	return order.UserID == userID &&
		slices.Equal(order.PartIDs, partIDs) &&
		order.TotalPrice == totalPrice &&
		order.Status == model.StatusPendingPayment
}
