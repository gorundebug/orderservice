package endpoint

import (
	"testing"

	model "github.com/gorundebug/model_go/pkg/types"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/orderservice/internal/types"
)

func TestProcessOrderResponseRedactsInternalError(t *testing.T) {
	item := &model.OrderItemResult{
		ItemID: "item-1",
		Status: "PROCESSING_ERROR",
		Error:  "private upstream host and credentials",
	}
	response := buildProcessOrderSourceResponse(&types.OrderState{
		OrderID:        "order-1",
		ConfirmedItems: []*model.OrderItemResult{item},
	})
	require.NotNil(t, response.ConfirmedItems)
	require.Equal(t, "Order item processing failed", *(*response.ConfirmedItems)[0].Error)
	require.Equal(t, "private upstream host and credentials", item.Error)
}
