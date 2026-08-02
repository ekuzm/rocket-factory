package inventory

import (
	"context"
	"fmt"

	"github.com/ekuzm/rocket-factory/order/internal/model/supplier"
	apierrs "github.com/ekuzm/rocket-factory/platform/pkg/error"
	inventoryV1 "github.com/ekuzm/rocket-factory/shared/pkg/proto/inventory/v1"
)

type adapter struct {
	grpcClient inventoryV1.InventoryServiceClient
}

func New(grpcClient inventoryV1.InventoryServiceClient) *adapter {
	return &adapter{
		grpcClient: grpcClient,
	}
}

func (a *adapter) ListParts(ctx context.Context, filter supplier.Filter) ([]supplier.Part, error) {
	req := &inventoryV1.ListPartsRequest{
		Filter: filterToGRPC(filter),
	}

	resp, err := a.grpcClient.ListParts(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("list parts: %w", apierrs.FromGRPCError(err))
	}

	parts, err := partsToModel(resp.Parts)
	if err != nil {
		return nil, fmt.Errorf("parts to model: %w", apierrs.FromGRPCError(err))
	}

	return parts, nil
}
