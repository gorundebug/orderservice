package order

import (
	"context"
	"sort"
	"strconv"
	"strings"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/model_go/pkg/types"

	types2 "github.com/gorundebug/orderservice/internal/types"
)

var _ transformation.MapFunction[*types2.OrderState, *types.OrderProcessed] = (*MapToOrderProcessed)(nil)

// MapToOrderProcessed has this behaviour:
//
// Create an OrderProcessed event from each order result or timeout.
// Give each result a deterministic event ID derived from the order ID, result kind and sorted item IDs. The same
// logical result retains its identity on replay.
// Preserve the order ID, status, and processing time. Count all item results and reserved items; for unsuccessful
// orders use the final status as the failure reason.
type MapToOrderProcessed struct{}

func (f *MapToOrderProcessed) Map(ctx context.Context, _ runtime.Stream, value *types2.OrderState, out runtime.Collect[*types.OrderProcessed]) {
	confirmedItems := 0
	itemIDs := make([]string, 0, len(value.ConfirmedItems))
	for _, item := range value.ConfirmedItems {
		if item != nil {
			itemIDs = append(itemIDs, item.ItemID)
			if item.Reserved {
				confirmedItems++
			}
		}
	}
	failureReason := ""
	if value.Status != "CONFIRMED" {
		failureReason = value.Status
	}
	sort.Strings(itemIDs)
	kind := "items"
	if value.Status == "TIMED_OUT" {
		kind = "timeout"
	}
	var eventID strings.Builder
	for _, part := range append([]string{value.OrderID, kind}, itemIDs...) {
		eventID.WriteString(strconv.Itoa(len(part)))
		eventID.WriteByte(':')
		eventID.WriteString(part)
	}
	out.Out(ctx, &types.OrderProcessed{
		EventID:        eventID.String(),
		OrderID:        value.OrderID,
		Status:         value.Status,
		ProcessedAt:    value.ProcessedAt,
		TotalItems:     len(value.ConfirmedItems),
		ConfirmedItems: confirmedItems,
		FailureReason:  failureReason,
	})
}

// MapToOrderProcessedDependencies contains application-owned dependencies for this maker.
type MapToOrderProcessedDependencies struct{}

// MakeMapToOrderProcessed is instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeMapToOrderProcessed(ctx context.Context, cfg *runtimecfg.MapStreamConfig, env environment.ServiceEnvironment, _ *MapToOrderProcessedDependencies) (*MapToOrderProcessed, error) {
	return &MapToOrderProcessed{}, nil
}
