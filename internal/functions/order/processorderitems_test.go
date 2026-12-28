package order

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/gorundebug/servicelib/runtime"

	"github.com/gorundebug/model_go/pkg/types"

	types2 "github.com/gorundebug/orderservice/internal/types"
)

// Every item is emitted independently for inventory processing with the parent order ID assigned.

func TestProcessOrderItems_FlatMap(t *testing.T) {
	f := &ProcessOrderItems{}
	var collected []*types.OrderItem
	out := runtime.CollectFunc[*types.OrderItem](func(_ context.Context, v *types.OrderItem) {
		collected = append(collected, v)
	})
	value := &types2.Order{
		ID: "order-123",
		Items: []*types.OrderItem{
			{ItemID: "item-1", SKU: "SKU-001", Quantity: 2, UnitPrice: 10.0},
			{ItemID: "item-2", SKU: "SKU-002", Quantity: 1, UnitPrice: 5.0},
		},
	}
	f.FlatMap(context.Background(), nil, value, out)
	assert.Equal(t, []*types.OrderItem{
		{OrderID: "order-123", ItemID: "item-1", SKU: "SKU-001", Quantity: 2, UnitPrice: 10.0},
		{OrderID: "order-123", ItemID: "item-2", SKU: "SKU-002", Quantity: 1, UnitPrice: 5.0},
	}, collected)
	assert.Empty(t, value.Items[0].OrderID, "the submitted order must not be modified")
}

func TestProcessOrderItems_FlatMap_EmptyItems(t *testing.T) {
	f := &ProcessOrderItems{}
	var collected []*types.OrderItem
	out := runtime.CollectFunc[*types.OrderItem](func(_ context.Context, v *types.OrderItem) {
		collected = append(collected, v)
	})
	value := &types2.Order{ID: "order-empty", Items: nil}
	f.FlatMap(context.Background(), nil, value, out)
	assert.Empty(t, collected)
}
