package order

import (
	"context"
	"time"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/orderservice/internal/types"
)

var _ transformation.MapFunction[*types.Order, *types.OrderState] = (*MapToOrderState)(nil)

// MapToOrderState has this behaviour:
//
// Produce a TIMED_OUT order result that preserves the order ID and submitted total.
// Do not add item results at this stage; results received before the timeout are included in the final response.
// Record the time when this result is produced.
type MapToOrderState struct{}

func (f *MapToOrderState) Map(ctx context.Context, _ runtime.Stream, value *types.Order, out runtime.Collect[*types.OrderState]) {
	out.Out(ctx, &types.OrderState{
		OrderID:     value.ID,
		Status:      "TIMED_OUT",
		TotalAmount: value.TotalAmount,
		ProcessedAt: time.Now().UTC(),
	})
}

// MapToOrderStateDependencies contains application-owned dependencies for this maker.
type MapToOrderStateDependencies struct{}

// MakeMapToOrderState is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeMapToOrderState(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderStateDependencies) (*MapToOrderState, error) {
	return &MapToOrderState{}, nil
}
