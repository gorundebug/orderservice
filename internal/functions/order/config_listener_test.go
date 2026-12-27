package order

import (
	"testing"
	"time"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/stretchr/testify/require"

	appconfig "github.com/gorundebug/orderservice/internal/config"
)

func TestSoftDeadlineReloadsMargin(t *testing.T) {
	cfg := appconfig.MakeConfig()
	cfg.Streams.SoftDeadline.Duration = 100
	env := &delayListenerEnvironment{}
	f, err := MakeSoftDeadline(t.Context(), &cfg.Streams.SoftDeadline, env, nil)
	require.NoError(t, err)
	require.Equal(t, 100*time.Millisecond, f.Duration(t.Context(), nil, nil))
	next := appconfig.MakeConfig()
	next.Streams.SoftDeadline.Duration = 250
	snapshot, err := runtimecfg.NewRuntimeConfig(next)
	require.NoError(t, err)
	for _, listener := range env.listeners {
		require.NoError(t, listener.VerifyConfig(snapshot))
	}
	for _, listener := range env.listeners {
		listener.ApplyConfig(snapshot)
	}
	require.Equal(t, 250*time.Millisecond, f.Duration(t.Context(), nil, nil))
}
