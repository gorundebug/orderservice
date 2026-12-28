package order

import (
	"context"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/model_go/pkg/types"

	types2 "github.com/gorundebug/orderservice/internal/types"
)

var _ transformation.FlatMapFunction[*types2.Order, *types.OrderItem] = (*ProcessOrderItems)(nil)

// ProcessOrderItems has this behaviour:
//
// Emit every order item independently for inventory processing.
// Preserve each item's data and assign the parent order ID.
type ProcessOrderItems struct{}

func (f *ProcessOrderItems) FlatMap(ctx context.Context, _ runtime.Stream, value *types2.Order, out runtime.Collect[*types.OrderItem]) {
	for _, item := range value.Items {
		itemCopy := *item
		itemCopy.OrderID = value.ID
		out.Out(ctx, &itemCopy)
	}
}

// ProcessOrderItemsDependencies contains application-owned dependencies for this maker.
type ProcessOrderItemsDependencies struct{}

// MakeProcessOrderItems is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeProcessOrderItems(ctx context.Context, cfg *runtimecfg.FlatMapStreamConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemsDependencies) (*ProcessOrderItems, error) {
	return &ProcessOrderItems{}, nil
}
