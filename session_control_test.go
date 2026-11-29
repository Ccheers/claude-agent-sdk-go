package claudecode

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/severity1/claude-agent-sdk-go/internal/subprocess"
)

func TestSubprocessTransportIsSessionController(t *testing.T) {
	var transport Transport = subprocess.New("claude", NewOptions(), "sdk-go-client")
	if _, ok := transport.(sessionController); !ok {
		t.Fatal("subprocess.Transport does not implement sessionController")
	}
}

func TestClientSessionControlDelegates(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	transport := &sessionControlMockTransport{clientMockTransport: newClientMockTransport()}
	client := setupClientForTest(t, transport)
	connectClientSafely(ctx, t, client)
	defer disconnectClientSafely(t, client)

	budget := 2048
	level := EffortHigh
	calls := []struct {
		want string
		call func() error
	}{
		{"InterruptWithOptions true", func() error {
			return client.InterruptWithOptions(ctx, InterruptOptions{SpareBackgroundTasks: true})
		}},
		{"GetContextUsage summary", func() error {
			usage, err := client.GetContextUsage(ctx, ContextUsageOptions{Detail: ContextUsageDetailSummary})
			if err == nil && usage.Model != "m" {
				return errors.New("wrong usage")
			}
			return err
		}},
		{"SetMaxThinkingTokens 2048", func() error { return client.SetMaxThinkingTokens(ctx, &budget) }},
		{"ApplyFlagSettings high", func() error {
			return client.ApplyFlagSettings(ctx, FlagSettings{EffortLevel: &level})
		}},
		{"McpAuthenticate linear", func() error {
			result, err := client.McpAuthenticate(ctx, "linear", McpAuthenticateOptions{})
			if err == nil && !result.RequiresUserAction {
				return errors.New("wrong result")
			}
			return err
		}},
		{"McpSubmitOAuthCallbackURL linear", func() error {
			return client.McpSubmitOAuthCallbackURL(ctx, "linear", "https://x/cb?code=1")
		}},
		{"McpClearAuth linear", func() error { return client.McpClearAuth(ctx, "linear") }},
		{"GetTaskOutput t1", func() error {
			output, err := client.GetTaskOutput(ctx, "t1")
			if err == nil && output.Output != "out" {
				return errors.New("wrong output")
			}
			return err
		}},
	}
	for _, c := range calls {
		if err := c.call(); err != nil {
			t.Errorf("%s: %v", c.want, err)
		}
	}
	got := transport.recorded()
	if len(got) != len(calls) {
		t.Fatalf("recorded %v, want %d calls", got, len(calls))
	}
	for i, c := range calls {
		if got[i] != c.want {
			t.Errorf("call %d = %q, want %q", i, got[i], c.want)
		}
	}
}

func TestClientSessionControlErrors(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	t.Run("not connected", func(t *testing.T) {
		client := NewClientWithTransport(&sessionControlMockTransport{clientMockTransport: newClientMockTransport()})
		if err := client.McpClearAuth(ctx, "s"); !errors.Is(err, ErrNotConnected) {
			t.Errorf("error = %v, want ErrNotConnected", err)
		}
	})

	t.Run("transport without session control", func(t *testing.T) {
		client := setupClientForTest(t, newClientMockTransport())
		connectClientSafely(ctx, t, client)
		defer disconnectClientSafely(t, client)
		_, err := client.GetTaskOutput(ctx, "t1")
		if err == nil || !strings.Contains(err.Error(), "does not support session control requests") {
			t.Errorf("error = %v", err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		client := setupClientForTest(t, &sessionControlMockTransport{clientMockTransport: newClientMockTransport()})
		connectClientSafely(ctx, t, client)
		defer disconnectClientSafely(t, client)
		cancelled, stop := context.WithCancel(ctx)
		stop()
		if err := client.SetMaxThinkingTokens(cancelled, nil); !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
	})
}

func TestWithPerTaskStopAffordance(t *testing.T) {
	if NewOptions().PerTaskStopAffordance {
		t.Error("PerTaskStopAffordance is on by default")
	}
	if !NewOptions(WithPerTaskStopAffordance(true)).PerTaskStopAffordance {
		t.Error("WithPerTaskStopAffordance(true) did not set the option")
	}
}

// sessionControlMockTransport adds the session control methods to
// clientMockTransport and records each call.
type sessionControlMockTransport struct {
	*clientMockTransport
	mu    sync.Mutex
	calls []string
}

func (m *sessionControlMockTransport) record(call string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, call)
}

func (m *sessionControlMockTransport) recorded() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.calls...)
}

func (m *sessionControlMockTransport) InterruptWithOptions(_ context.Context, opts InterruptOptions) error {
	if opts.SpareBackgroundTasks {
		m.record("InterruptWithOptions true")
	} else {
		m.record("InterruptWithOptions false")
	}
	return nil
}

func (m *sessionControlMockTransport) GetContextUsage(_ context.Context, opts ContextUsageOptions) (*ContextUsage, error) {
	m.record("GetContextUsage " + string(opts.Detail))
	return &ContextUsage{Model: "m"}, nil
}

func (m *sessionControlMockTransport) SetMaxThinkingTokens(_ context.Context, tokens *int) error {
	if tokens == nil {
		m.record("SetMaxThinkingTokens nil")
	} else {
		m.record("SetMaxThinkingTokens 2048")
	}
	return nil
}

func (m *sessionControlMockTransport) ApplyFlagSettings(_ context.Context, settings FlagSettings) error {
	m.record("ApplyFlagSettings " + string(*settings.EffortLevel))
	return nil
}

func (m *sessionControlMockTransport) McpAuthenticate(_ context.Context, serverName string, _ McpAuthenticateOptions) (*McpAuthenticateResult, error) {
	m.record("McpAuthenticate " + serverName)
	return &McpAuthenticateResult{RequiresUserAction: true}, nil
}

func (m *sessionControlMockTransport) McpSubmitOAuthCallbackURL(_ context.Context, serverName, _ string) error {
	m.record("McpSubmitOAuthCallbackURL " + serverName)
	return nil
}

func (m *sessionControlMockTransport) McpClearAuth(_ context.Context, serverName string) error {
	m.record("McpClearAuth " + serverName)
	return nil
}

func (m *sessionControlMockTransport) GetTaskOutput(_ context.Context, taskID string) (*TaskOutput, error) {
	m.record("GetTaskOutput " + taskID)
	return &TaskOutput{Output: "out"}, nil
}

func TestWithOnElicitation(t *testing.T) {
	if NewOptions().OnElicitation != nil {
		t.Error("OnElicitation is set by default")
	}
	callback := func(context.Context, ElicitationRequest) (ElicitationResult, error) {
		return ElicitationResult{Action: ElicitationActionDecline}, nil
	}
	got := NewOptions(WithOnElicitation(callback)).OnElicitation
	if got == nil {
		t.Fatal("WithOnElicitation did not set the callback")
	}
	if result, _ := got(context.Background(), ElicitationRequest{}); result.Action != ElicitationActionDecline {
		t.Errorf("callback result = %v", result)
	}
}
