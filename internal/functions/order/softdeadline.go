package order

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/gorundebug/servicelib/runtime"
	runtimecfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/gorundebug/servicelib/runtime/environment"
	"github.com/gorundebug/servicelib/runtime/environment/log"
	"github.com/gorundebug/servicelib/transformation"

	"github.com/gorundebug/orderservice/internal/types"
)

var _ transformation.DelayFunction[*types.Order] = (*SoftDeadline)(nil)

// SoftDeadline has this behaviour:
//
// Trigger the timeout branch shortly before the request deadline, leaving the configured duration to assemble a
// response.
// When no request deadline exists, use the configured duration itself. Never wait past an existing deadline.
type SoftDeadline struct {
	durationMillis atomic.Int64
	logger         log.Logger
}

func (f *SoftDeadline) Duration(ctx context.Context, _ runtime.Stream, _ *types.Order) time.Duration {
	margin := time.Duration(f.durationMillis.Load()) * time.Millisecond
	deadline, ok := ctx.Deadline()
	if !ok {
		return margin
	}
	d := time.Until(deadline) - margin
	if d < 0 {
		return 0
	}
	return d
}

func (f *SoftDeadline) DelayError(ctx context.Context, _ runtime.Stream, _ *types.Order, err error, _ runtime.Collect[*types.Order]) {
	// drop: if the delay itself errors the order is already being handled by the timeout branch or is stale
	f.logger.Error(ctx, "SoftDeadline delay failed", log.Err(err))
}

// SoftDeadlineDependencies contains application-owned dependencies for this maker.
type SoftDeadlineDependencies struct{}

// MakeSoftDeadline creates a separate instance for each node at application startup.
// Duration updates are synchronized with concurrent requests.
func MakeSoftDeadline(ctx context.Context, cfg *runtimecfg.DelayStreamConfig, env environment.ServiceEnvironment, _ *SoftDeadlineDependencies) (*SoftDeadline, error) {
	f := &SoftDeadline{
		logger: env.Log(),
	}
	f.durationMillis.Store(int64(cfg.Duration))
	streamID := cfg.ID
	parseDuration := func(snapshot *runtimecfg.RuntimeConfig) (int64, error) {
		updated, ok := snapshot.GetStreamConfigByID(streamID).(*runtimecfg.DelayStreamConfig)
		if !ok {
			return 0, fmt.Errorf("delay stream %d missing or changed type", streamID)
		}
		return int64(updated.Duration), nil
	}
	env.RegisterConfigListener(environment.ConfigListenerFuncs{
		Verify: func(snapshot *runtimecfg.RuntimeConfig) error { _, err := parseDuration(snapshot); return err },
		Apply: func(snapshot *runtimecfg.RuntimeConfig) {
			duration, err := parseDuration(snapshot)
			if err != nil {
				panic(fmt.Errorf("ApplyConfig: verified config failed parsing: %w", err))
			}
			f.durationMillis.Store(duration)
		},
	})
	return f, nil
}
