package endpoint

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gorundebug/inventory_service_api/pkg/generated/proto/inventoryserviceapi/processorderitem"
	model "github.com/gorundebug/model_go/pkg/types"
	"github.com/gorundebug/order_service_api/pkg/generated/openapi/orderserviceapi/processorder"
	datasourcehttp "github.com/gorundebug/servicelib/datasource/http"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"

	"github.com/gorundebug/orderservice/internal/types"
)

// errorLogger records the errors passed to Error.
type errorLogger struct {
	log.NoopLogger
	errors []error
}

func (l *errorLogger) Error(_ context.Context, _ string, fields ...log.Field) {
	for _, field := range fields {
		if err := field.ErrorVal(); err != nil {
			l.errors = append(l.errors, err)
		}
	}
}

type mappingEnvironment struct{ environment.ServiceEnvironment }

func (mappingEnvironment) Log() log.Logger { return log.NoopLogger{} }

type mappingStream[T any] struct {
	runtime.TypedSerializedStream[T]
}

func (mappingStream[T]) GetEnvironment() environment.ServiceEnvironment { return mappingEnvironment{} }

type orderResult struct {
	key      string
	callback datasourcehttp.ResultCallback[ProcessOrderSourceHandlerState, *processorder.ProcessOrderRequest, *processorder.ProcessOrderResponse, *types.Order, *types.OrderState, error]
	done     bool
}

func (r *orderResult) SetResultCallback(key string, callback datasourcehttp.ResultCallback[ProcessOrderSourceHandlerState, *processorder.ProcessOrderRequest, *processorder.ProcessOrderResponse, *types.Order, *types.OrderState, error]) {
	r.key = key
	r.callback = callback
}
func (r *orderResult) Done() { r.done = true }

func TestProcessOrderSourceLifecycle(t *testing.T) {
	for _, status := range []string{"CONFIRMED", "TIMED_OUT"} {
		t.Run(status, func(t *testing.T) {
			fn := &ProcessOrderSource{timeout: time.Second}
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/processorder", strings.NewReader(`{"customer_id":"customer-1","items":[{"item_id":"item-1","sku":"SKU-1","quantity":2,"unit_price":12.5}]}`))
			request.Header.Set("X-Request-ID", "order-1")
			writer := httptest.NewRecorder()
			data := datasourcehttp.HandlerData{Writer: writer, Request: request}
			var collected []*types.Order
			sc := runtime.MakeStreamContext[*types.Order, *types.OrderState, error](mappingStream[*types.Order]{}, nil,
				runtime.CollectFunc[*types.Order](func(_ context.Context, order *types.Order) { collected = append(collected, order) }),
				runtime.CollectFunc[error](func(_ context.Context, err error) { t.Fatalf("unexpected error: %v", err) }))
			ctx, state, err := fn.BeginRequest(t.Context(), sc, data)
			require.NoError(t, err)
			result := &orderResult{}
			require.NoError(t, fn.ConsumeMessage(ctx, sc, state, data, result))
			require.Len(t, collected, 1)
			require.Equal(t, "order-1", collected[0].ID)
			require.Equal(t, "customer-1", collected[0].CustomerID)
			require.Equal(t, 25.0, collected[0].TotalAmount)
			require.Equal(t, "order-1", result.key)
			require.False(t, result.done)
			orderState := &types.OrderState{OrderID: "order-1", Status: status}
			if status == "CONFIRMED" {
				orderState.ConfirmedItems = []*model.OrderItemResult{{OrderID: "order-1", ItemID: "item-1", SKU: "SKU-1", RequestedQty: 2, AvailableQty: 2, Reserved: true, Status: "CONFIRMED", UnitPrice: 12.5}}
			}
			require.True(t, result.callback(ctx, sc, state, orderState, data))
			require.True(t, result.done)
			var response processorder.ProcessOrderResponse
			require.NoError(t, json.Unmarshal(writer.Body.Bytes(), &response))
			require.Equal(t, status, *response.Status)
			require.Equal(t, "order-1", *response.OrderId)
			require.Equal(t, 25.0, *response.TotalAmount)
			fn.EndRequest(ctx, sc, nil, state, data)
			require.ErrorIs(t, ctx.Err(), context.Canceled)
		})
	}
}

func TestProcessOrderSourceRejectsInvalidRequest(t *testing.T) {
	for _, body := range []string{
		`invalid`,
		`{"items":[]}`,
		`{"items":[{"item_id":"item-1","sku":"SKU-1","quantity":0}]}`,
		`{"items":[{"item_id":"","sku":"SKU-1","quantity":1}]}`,
		`{"items":[{"item_id":"item-1","sku":"SKU-1","quantity":1},{"item_id":"item-1","sku":"SKU-2","quantity":1}]}`,
	} {
		writer := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/processorder", strings.NewReader(body))
		_, _, err := (&ProcessOrderSource{}).BeginRequest(t.Context(), datasourcehttp.StreamContext[*types.Order, *types.OrderState, error]{}, datasourcehttp.HandlerData{Writer: writer, Request: req})
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, writer.Code)
	}
}

func TestProcessOrderSourceLogsFailureAndHidesItFromClient(t *testing.T) {
	logger := &errorLogger{}
	sc := datasourcehttp.StreamContext[*types.Order, *types.OrderState, error]{Logger: logger}
	writer := httptest.NewRecorder()
	ctx, cancel := context.WithCancel(t.Context())
	failure := errors.New("database password is wrong")
	(&ProcessOrderSource{}).EndRequest(ctx, sc, failure, ProcessOrderSourceHandlerState{cancel: cancel}, datasourcehttp.HandlerData{Writer: writer})
	require.ErrorIs(t, ctx.Err(), context.Canceled)
	require.Equal(t, http.StatusInternalServerError, writer.Code)
	require.NotContains(t, writer.Body.String(), failure.Error())
	require.Equal(t, []error{failure}, logger.errors)
}

type orderItemSender func(context.Context, *processorderitem.ProcessOrderItemRequest) error

func (s orderItemSender) Send(ctx context.Context, request *processorderitem.ProcessOrderItemRequest) error {
	return s(ctx, request)
}

func TestProcessOrderItemSinkLifecycle(t *testing.T) {
	fn := &ProcessOrderItemSink{}
	var results []*model.OrderItemResult
	sc := runtime.MakeSinkStreamContext[*model.OrderItem, *model.OrderItemResult, *types.OrderState](mappingStream[*model.OrderItemResult]{},
		runtime.CollectFunc[*model.OrderItemResult](func(_ context.Context, value *model.OrderItemResult) { results = append(results, value) }),
		runtime.CollectFunc[*types.OrderState](func(_ context.Context, value *types.OrderState) { t.Fatalf("unexpected error data: %v", value) }))
	ctx, state, err := fn.BeginRequest(t.Context(), sc)
	require.NoError(t, err)
	item := &model.OrderItem{OrderID: "order-1", ItemID: "item-1", SKU: "SKU-1", Quantity: 2, UnitPrice: 12.5}
	var requests []*processorderitem.ProcessOrderItemRequest
	sender := orderItemSender(func(actual context.Context, request *processorderitem.ProcessOrderItemRequest) error {
		require.Equal(t, ctx, actual)
		requests = append(requests, request)
		return nil
	})
	require.NoError(t, fn.ConsumeMessage(ctx, sc, state, item, sender, nil))
	require.Len(t, requests, 1)
	require.Equal(t, "order-1", requests[0].OrderId)
	require.Equal(t, "item-1", requests[0].ItemId)
	require.EqualValues(t, 2, requests[0].Quantity)
	require.NoError(t, fn.HandleResponse(ctx, sc, state, &processorderitem.ProcessOrderItemResponse{AvailableQty: 3, Reserved: true, Status: "CONFIRMED"}))
	require.Len(t, results, 1)
	require.Equal(t, item.ItemID, results[0].ItemID)
	require.Equal(t, item.UnitPrice, results[0].UnitPrice)
	require.True(t, results[0].Reserved)
	logger := &errorLogger{}
	sc.Logger = logger
	failure := errors.New("unavailable")
	fn.EndRequest(ctx, sc, failure, state)
	require.Equal(t, []error{failure}, logger.errors)
	require.Len(t, results, 2)
	require.Equal(t, item.OrderID, results[1].OrderID)
	require.False(t, results[1].Reserved)
	require.Equal(t, "PROCESSING_ERROR", results[1].Status)
	require.Equal(t, "unavailable", results[1].Error)
}
