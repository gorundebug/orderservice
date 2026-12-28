package endpoint

import (
	"context"
	"fmt"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	datasinkgrpc "github.com/gorundebug/servicelib/datasink/grpc"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"

	"github.com/gorundebug/inventory_service_api/pkg/generated/proto/inventoryserviceapi/processorderitem"
	"github.com/gorundebug/model_go/pkg/types"

	types2 "github.com/gorundebug/orderservice/internal/types"
)

// processOrderItemSinkHandler is a type alias for the EndpointHandler generic instantiation used throughout this file.
type processOrderItemSinkHandler = datasinkgrpc.EndpointHandler[ProcessOrderItemSinkHandlerState, *processorderitem.ProcessOrderItemRequest, *processorderitem.ProcessOrderItemResponse, *types.OrderItem, *types.OrderItemResult, *types2.OrderState]

var _ processOrderItemSinkHandler = (*ProcessOrderItemSink)(nil)

func MakeEndpointConsumerProcessOrderItemSink(stream runtime.TypedSinkStreamWithResult[*types.OrderItem, *types.OrderItemResult, *types2.OrderState], handler processOrderItemSinkHandler, callFn datasinkgrpc.NoStreamingClientFunction[*processorderitem.ProcessOrderItemRequest, *processorderitem.ProcessOrderItemResponse]) (runtime.Consumer[*types.OrderItem], error) {
	return datasinkgrpc.MakeGRPCNoStreamingEndpointConsumer[ProcessOrderItemSinkHandlerState, *processorderitem.ProcessOrderItemRequest, *processorderitem.ProcessOrderItemResponse, *types.OrderItem, *types.OrderItemResult, *types2.OrderState](stream, handler, callFn)
}

type processOrderItemSinkData struct {
	orderID      string
	itemID       string
	sku          string
	requestedQty int
	unitPrice    float64
}

// ProcessOrderItemSinkHandlerState holds per-request state created by BeginRequest for each outgoing gRPC call.
type ProcessOrderItemSinkHandlerState struct {
	data *processOrderItemSinkData
}

// ProcessOrderItemSink has this behaviour:
//
// Reserve inventory for one order item using its order ID, item ID, SKU, and quantity.
// Return the available quantity, reservation outcome, and status. The caller combines this response with the original
// identity, requested quantity, and unit price.
// If the inventory call fails, the caller returns a non-reserved PROCESSING_ERROR result with the failure message.
type ProcessOrderItemSink struct{}

func (ep *ProcessOrderItemSink) BeginRequest(ctx context.Context, _ datasinkgrpc.StreamContext[*types.OrderItem, *types.OrderItemResult, *types2.OrderState]) (context.Context, ProcessOrderItemSinkHandlerState, error) {
	return ctx, ProcessOrderItemSinkHandlerState{
		data: &processOrderItemSinkData{},
	}, nil
}

func (ep *ProcessOrderItemSink) ConsumeMessage(ctx context.Context, _ datasinkgrpc.StreamContext[*types.OrderItem, *types.OrderItemResult, *types2.OrderState], handlerState ProcessOrderItemSinkHandlerState, value *types.OrderItem, sender datasinkgrpc.Sender[*processorderitem.ProcessOrderItemRequest], resultCtx datasinkgrpc.ResultContext) error {
	handlerState.data.orderID = value.OrderID
	handlerState.data.itemID = value.ItemID
	handlerState.data.sku = value.SKU
	handlerState.data.requestedQty = value.Quantity
	handlerState.data.unitPrice = value.UnitPrice

	req := &processorderitem.ProcessOrderItemRequest{
		OrderId:  value.OrderID,
		ItemId:   value.ItemID,
		Sku:      value.SKU,
		Quantity: int32(value.Quantity),
	}
	if err := sender.Send(ctx, req); err != nil {
		return fmt.Errorf("send ProcessOrderItem request: %w", err)
	}
	return nil
}

func (ep *ProcessOrderItemSink) HandleResponse(ctx context.Context, sc datasinkgrpc.StreamContext[*types.OrderItem, *types.OrderItemResult, *types2.OrderState], handlerState ProcessOrderItemSinkHandlerState, response *processorderitem.ProcessOrderItemResponse) error {
	result := &types.OrderItemResult{
		OrderID:      handlerState.data.orderID,
		ItemID:       handlerState.data.itemID,
		SKU:          handlerState.data.sku,
		RequestedQty: handlerState.data.requestedQty,
		AvailableQty: int(response.AvailableQty),
		Reserved:     response.Reserved,
		Status:       response.Status,
		UnitPrice:    handlerState.data.unitPrice,
	}
	sc.Collect(ctx, result)
	return nil
}

func (ep *ProcessOrderItemSink) EndRequest(ctx context.Context, sc datasinkgrpc.StreamContext[*types.OrderItem, *types.OrderItemResult, *types2.OrderState], err error, handlerState ProcessOrderItemSinkHandlerState) {
	if err == nil {
		return
	}
	sc.Logger.Error(ctx, "order item request failed", log.Err(err))
	sc.Collect(ctx, &types.OrderItemResult{
		OrderID:      handlerState.data.orderID,
		ItemID:       handlerState.data.itemID,
		SKU:          handlerState.data.sku,
		RequestedQty: handlerState.data.requestedQty,
		Reserved:     false,
		Status:       "PROCESSING_ERROR",
		UnitPrice:    handlerState.data.unitPrice,
		Error:        err.Error(),
	})
}

// ProcessOrderItemSinkDependencies contains application-owned dependencies for this maker.
type ProcessOrderItemSinkDependencies struct{}

// MakeProcessOrderItemSink implements the handler for the ProcessOrderItem gRPC sink endpoint.
func MakeProcessOrderItemSink(ctx context.Context, cfg *runtimecfg.GrpcEndpointConfig, env environment.ServiceEnvironment, _ *ProcessOrderItemSinkDependencies) (*ProcessOrderItemSink, error) {
	return &ProcessOrderItemSink{}, nil
}
