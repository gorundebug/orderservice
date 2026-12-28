package order

import (
	"context"
	"time"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	types2 "github.com/gorundebug/model_go/pkg/types"

	"github.com/gorundebug/orderservice/internal/types"
)

var _ transformation.MapFunction[*types2.OrderItemResult, *types.OrderState] = (*MapOrderItemResultToOrderState)(nil)

// MapOrderItemResultToOrderState has this behaviour:
//
// Produce an order result containing one inventory result and preserving its order ID.
// Mark it CONFIRMED when the item was reserved; otherwise mark it PARTIALLY_CONFIRMED.
// Record the time when this result is produced.
type MapOrderItemResultToOrderState struct{}

func (f *MapOrderItemResultToOrderState) Map(ctx context.Context, _ runtime.Stream, value *types2.OrderItemResult, out runtime.Collect[*types.OrderState]) {
	status := "PARTIALLY_CONFIRMED"
	if value.Reserved {
		status = "CONFIRMED"
	}
	out.Out(ctx, &types.OrderState{
		OrderID:        value.OrderID,
		Status:         status,
		ConfirmedItems: []*types2.OrderItemResult{value},
		ProcessedAt:    time.Now().UTC(),
	})
}

// MapOrderItemResultToOrderStateDependencies contains application-owned dependencies for this maker.
type MapOrderItemResultToOrderStateDependencies struct{}

// MakeMapOrderItemResultToOrderState is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeMapOrderItemResultToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapOrderItemResultToOrderStateDependencies) (*MapOrderItemResultToOrderState, error) {
	return &MapOrderItemResultToOrderState{}, nil
}
