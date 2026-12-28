package order

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gorundebug/servicelib/runtime"
	runtimecfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"

	"github.com/gorundebug/orderservice/internal/types"
)

type delayListenerEnvironment struct {
	environment.ServiceEnvironment
	listeners []environment.ConfigListener
	logger    errorLogger
}

func (e *delayListenerEnvironment) Log() log.Logger { return &e.logger }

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

func (e *delayListenerEnvironment) RegisterConfigListener(listener environment.ConfigListener) {
	e.listeners = append(e.listeners, listener)
}

func TestSoftDeadline_Duration_WithDeadline(t *testing.T) {
	f, err := MakeSoftDeadline(t.Context(), &runtimecfg.DelayStreamConfig{
		ID:       1,
		Duration: 200,
	}, &delayListenerEnvironment{}, nil)
	assert.NoError(t, err)
	value := &types.Order{ID: "order-1"}

	// context deadline 1 second from now, margin 200ms → expected ~800ms
	ctx, cancel := context.WithTimeout(t.Context(), 1*time.Second)
	defer cancel()

	result := f.Duration(ctx, nil, value)
	assert.GreaterOrEqual(t, result, 700*time.Millisecond)
	assert.LessOrEqual(t, result, 900*time.Millisecond)
}

func TestSoftDeadline_Duration_NoDeadline(t *testing.T) {
	f, err := MakeSoftDeadline(t.Context(), &runtimecfg.DelayStreamConfig{
		ID:       1,
		Duration: 300,
	}, &delayListenerEnvironment{}, nil)
	assert.NoError(t, err)
	value := &types.Order{ID: "order-2"}

	// no deadline → fall back to margin
	result := f.Duration(t.Context(), nil, value)
	assert.Equal(t, 300*time.Millisecond, result)
}

func TestSoftDeadline_Duration_MarginExceedsDeadline(t *testing.T) {
	f, err := MakeSoftDeadline(t.Context(), &runtimecfg.DelayStreamConfig{
		ID:       1,
		Duration: 5000,
	}, &delayListenerEnvironment{}, nil)
	assert.NoError(t, err)
	value := &types.Order{ID: "order-3"}

	// deadline only 100ms away but margin is 5s → clamp to 0
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	result := f.Duration(ctx, nil, value)
	assert.Equal(t, time.Duration(0), result)
}

func TestSoftDeadline_DelayError(t *testing.T) {
	env := &delayListenerEnvironment{}
	f, err := MakeSoftDeadline(t.Context(), &runtimecfg.DelayStreamConfig{
		ID: 1,
	}, env, nil)
	require.NoError(t, err)
	// The value is dropped, but the cause of the failure is logged.
	f.DelayError(t.Context(), nil, &types.Order{ID: "order-4"}, context.DeadlineExceeded, runtime.CollectFunc[*types.Order](func(context.Context, *types.Order) {
		t.Fatal("a failed delay must drop the value")
	}))
	require.Len(t, env.logger.errors, 1)
	require.ErrorIs(t, env.logger.errors[0], context.DeadlineExceeded)
}
