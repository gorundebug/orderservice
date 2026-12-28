package order

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/gorundebug/servicelib/runtime"

	"github.com/gorundebug/orderservice/internal/types"
)

// Produce a TIMED_OUT order result that preserves the order ID and submitted total. Item results are not added at this
// stage; results received before the timeout are included in the final response.

func TestMapToOrderState_Map(t *testing.T) {
	f := &MapToOrderState{}
	var collected []*types.OrderState
	out := runtime.CollectFunc[*types.OrderState](func(_ context.Context, v *types.OrderState) {
		collected = append(collected, v)
	})
	value := &types.Order{
		ID:          "order-789",
		CustomerID:  "cust-1",
		TotalAmount: 150.0,
	}
	f.Map(context.Background(), nil, value, out)
	assert.Len(t, collected, 1)
	assert.Equal(t, "order-789", collected[0].OrderID)
	assert.Equal(t, "TIMED_OUT", collected[0].Status)
	assert.Equal(t, 150.0, collected[0].TotalAmount)
	assert.Empty(t, collected[0].ConfirmedItems)
	assert.WithinDuration(t, time.Now(), collected[0].ProcessedAt, time.Minute)
}
