package endpoint

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/IBM/sarama"
	"github.com/gorundebug/model_go/pkg/types"
	"github.com/gorundebug/servicelib/runtime"
	cfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/gorundebug/servicelib/runtime/environment/log"
	"github.com/gorundebug/servicelib/runtime/environment/metrics"
	"github.com/gorundebug/servicelib/runtime/environment/tracing"
	"github.com/stretchr/testify/require"

	servicecfg "github.com/gorundebug/orderservice/internal/config"
)

type kafkaEnvironment struct {
	runtime.RuntimeEnvironment
	cfg  *cfg.RuntimeConfig
	sink runtime.DataSink
}

func (e *kafkaEnvironment) RuntimeConfig() *cfg.RuntimeConfig                      { return e.cfg }
func (e *kafkaEnvironment) Log() log.Logger                                        { return log.NoopLogger{} }
func (e *kafkaEnvironment) Metrics() metrics.Metrics                               { return metrics.NewNoopMetricsEngine().Metrics() }
func (e *kafkaEnvironment) Tracing() tracing.Tracing                               { return nil }
func (e *kafkaEnvironment) GetDataSink(int) runtime.DataSink                       { return e.sink }
func (*kafkaEnvironment) RegisterEndpointConsumer(runtime.RuntimeEndpointConsumer) {}

type recordingKafkaSink struct {
	*runtime.OutputDataSink
	messages []*sarama.ProducerMessage
}

func (s *recordingKafkaSink) SendMessage(_ context.Context, msg *sarama.ProducerMessage) {
	s.messages = append(s.messages, msg)
}
func (*recordingKafkaSink) Start(context.Context) error { return nil }
func (*recordingKafkaSink) Stop(context.Context)        {}

type recordingKafkaStream struct {
	runtime.TypedSinkStream[*types.OrderProcessed, error]
	env        *kafkaEnvironment
	endpointID int
	consumer   runtime.Consumer[*types.OrderProcessed]
}

func (*recordingKafkaStream) GetName() string                                     { return "publish order" }
func (s *recordingKafkaStream) GetRuntimeEnvironment() runtime.RuntimeEnvironment { return s.env }
func (s *recordingKafkaStream) GetEndpointId() int                                { return s.endpointID }
func (s *recordingKafkaStream) SetSinkConsumer(c runtime.Consumer[*types.OrderProcessed]) {
	s.consumer = c
}
func (*recordingKafkaStream) GetErrorStream() runtime.TypedConsumedStream[error] { return nil }

func TestOrderProcessedSinkPublishesKeyedJSON(t *testing.T) {
	ctx := t.Context()
	model := servicecfg.MakeConfig()
	ep := &model.Endpoints.OrderProcessed
	ep.Enabled = true
	ep.CreateTopic = false
	runtimeConfig, err := cfg.NewRuntimeConfig(model)
	require.NoError(t, err)
	env := &kafkaEnvironment{
		cfg: runtimeConfig,
	}
	base, err := runtime.MakeOutputDataSink(runtimeConfig.GetDataConnectorByID(ep.IdDataConnector), env)
	require.NoError(t, err)
	ds := &recordingKafkaSink{
		OutputDataSink: base,
	}
	env.sink = ds
	handler, err := MakeOrderProcessedEndpointSink(ctx, ep, env, nil)
	require.NoError(t, err)
	stream := &recordingKafkaStream{
		env:        env,
		endpointID: ep.ID,
	}
	consumer, err := MakeEndpointConsumerOrderProcessedEndpointSink(stream, handler)
	require.NoError(t, err)
	require.Same(t, consumer, stream.consumer)
	endpoint := consumer.(runtime.OutputEndpointConsumer).Endpoint().(interface {
		Start(context.Context, sarama.ClusterAdmin) error
		Stop(context.Context)
	})
	require.NoError(t, endpoint.Start(ctx, nil))
	defer endpoint.Stop(ctx)
	value := &types.OrderProcessed{
		EventID:        "event-1",
		OrderID:        "order-1",
		Status:         "PARTIALLY_CONFIRMED",
		TotalItems:     2,
		ConfirmedItems: 1,
		FailureReason:  "PARTIALLY_CONFIRMED",
	}
	consumer.Consume(runtime.WithStreamId(ctx, "request-1"), value)
	require.Len(t, ds.messages, 1)
	msg := ds.messages[0]
	require.Equal(t, ep.Topic, msg.Topic)
	key, err := msg.Key.Encode()
	require.NoError(t, err)
	require.Equal(t, value.OrderID, string(key))
	data, err := msg.Value.Encode()
	require.NoError(t, err)
	var decoded types.OrderProcessed
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Equal(t, *value, decoded)
	require.Contains(t, msg.Headers, sarama.RecordHeader{
		Key:   []byte("x-stream-id"),
		Value: []byte("request-1"),
	})
}

func TestOrderProcessedDeliveryResultKeepsCause(t *testing.T) {
	require.NoError(t, orderProcessedDeliveryResult(0, 1, nil))
	failure := errors.New("broker unavailable")
	require.ErrorIs(t, orderProcessedDeliveryResult(0, 0, failure), failure)
}
