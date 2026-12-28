package endpoint

import (
	"context"
	"encoding/json"
	"fmt"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"

	datasinkkafka "github.com/gorundebug/servicelib/datasink/kafka"
	"github.com/gorundebug/servicelib/runtime"
	"github.com/gorundebug/servicelib/runtime/environment"

	"github.com/gorundebug/model_go/pkg/types"
)

// orderProcessedEndpointSinkHandler is a type alias for the EndpointHandler generic instantiation used throughout this file.
type orderProcessedEndpointSinkHandler = datasinkkafka.EndpointHandler[OrderProcessedEndpointSinkHandlerState, *types.OrderProcessed, error]

var _ orderProcessedEndpointSinkHandler = (*OrderProcessedEndpointSink)(nil)

func MakeEndpointConsumerOrderProcessedEndpointSink(stream runtime.TypedSinkStream[*types.OrderProcessed, error], handler orderProcessedEndpointSinkHandler) (runtime.Consumer[*types.OrderProcessed], error) {
	return datasinkkafka.MakeSaramaKafkaEndpointConsumer[OrderProcessedEndpointSinkHandlerState, *types.OrderProcessed, error](stream, handler)
}

// OrderProcessedEndpointSinkHandlerState holds per-stream state created by BeginRequest for each logical Kafka stream.
// Enables safe concurrent processing — no synchronization needed between streams.
// Add fields here to carry data across BeginRequest → ConsumeMessage → EndRequest.
type OrderProcessedEndpointSinkHandlerState struct {
}

// OrderProcessedEndpointSink has this behaviour:
//
// Exchange at-least-once OrderProcessed events keyed by order ID for partitioning. Include a stable event ID so
// consumers can recognize redelivery of the same result.
// Producers include the final status, processing time, total and confirmed item counts, and a failure reason for
// unsuccessful orders.
// Consumers decode the event and mark its Kafka message processed only after the pipeline handles it successfully.
type OrderProcessedEndpointSink struct{}

// BeginRequest is called once per input value, before ConsumeMessage.
// On failure, release partial state here; ConsumeMessage and EndRequest are skipped.
// Does NOT return an error — initialise OrderProcessedEndpointSinkHandlerState and attach outgoing metadata to ctx if needed.
// Publish the OrderProcessed event produced by MapToOrderProcessed, keyed by order ID.
func (ep *OrderProcessedEndpointSink) BeginRequest(ctx context.Context, _ runtime.Stream) (context.Context, OrderProcessedEndpointSinkHandlerState, error) {
	return ctx, OrderProcessedEndpointSinkHandlerState{}, nil
}

// ConsumeMessage sends value *types.OrderProcessed as a Kafka message.
// MUST set msg.Key and/or msg.Value (both are []byte), then choose one send method:
//   - msg.Send(ctx, onDelivery) — async; onDelivery(partition, offset, err) converts delivery to error
//   - msg.SendSync(ctx)         — blocks; returns (partition, offset, error); then msg.Out(ctx, r)
//   - msg.Skip(ctx, result)     — push error downstream without sending to Kafka
//
// Return non-nil error to abort; EndRequest is called with that error.
func (ep *OrderProcessedEndpointSink) ConsumeMessage(ctx context.Context, _ runtime.Stream, _ OrderProcessedEndpointSinkHandlerState, value *types.OrderProcessed, msg *datasinkkafka.SinkMessage[error]) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode OrderProcessed message: %w", err)
	}
	msg.Key = []byte(value.OrderID)
	msg.Value = payload
	msg.Send(ctx, orderProcessedDeliveryResult)
	return nil
}

// orderProcessedDeliveryResult keeps the cause of a failed delivery as the result of the message.
func orderProcessedDeliveryResult(_ int32, _ int64, err error) error {
	if err != nil {
		return fmt.Errorf("deliver OrderProcessed message: %w", err)
	}
	return nil
}

// EndRequest finalises the stream after all messages are sent (or on error).
// err is the first non-nil error from ConsumeMessage; nil on the happy path.
// Does NOT return an error — log or record metrics here; release resources.
func (ep *OrderProcessedEndpointSink) EndRequest(_ context.Context, _ runtime.Stream, err error, _ OrderProcessedEndpointSinkHandlerState) {
}

// OrderProcessedEndpointSinkDependencies contains application-owned dependencies for this maker.
type OrderProcessedEndpointSinkDependencies struct{}

// MakeOrderProcessedEndpointSink implements the handler for the PublishOrderProcessed Kafka sink endpoint.
// It produces messages to a Kafka topic for each message received from the stream.
// Instantiated once at application startup via its maker function.
// The returned instance has no built-in synchronization. Protect shared
// mutable state accessed by its handlers with external synchronization.
func MakeOrderProcessedEndpointSink(ctx context.Context, cfg *runtimecfg.KafkaEndpointConfig, env environment.ServiceEnvironment, _ *OrderProcessedEndpointSinkDependencies) (*OrderProcessedEndpointSink, error) {
	return &OrderProcessedEndpointSink{}, nil
}
