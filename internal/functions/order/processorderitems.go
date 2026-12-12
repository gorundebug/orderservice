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

// ProcessOrderItems
type ProcessOrderItems struct{}

func (f *ProcessOrderItems) FlatMap(ctx context.Context, _ runtime.Stream, value *types2.Order, out runtime.Collect[*types.OrderItem]) {
	for _, item := range value.Items {
		itemCopy := *item
		itemCopy.OrderID = value.ID
		out.Out(ctx, &itemCopy)
	}
}

// MakeProcessOrderItems is instantiated once at application startup via its maker function.
// Fields of this struct are not protected by any synchronization — do not use
// shared mutable state here without external synchronization.
type ProcessOrderItemsDependencies struct{}

func MakeProcessOrderItems(ctx context.Context, cfg *runtimecfg.FlatMapStreamConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemsDependencies) (*ProcessOrderItems, error) {
	return &ProcessOrderItems{}, nil
}
