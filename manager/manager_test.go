package manager

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	ctx := context.Background()
	type args struct {
		ctx  context.Context
		opts []Option
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "pass",
			args: args{
				ctx: ctx,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.args.ctx, tt.args.opts...)
			assert.NotNil(t, m)
			assert.Equal(t, 0, m.Stat().RunningTasks)
			assert.Nil(t, m.retrier)
		})
	}
}

func TestNewWithRetry(t *testing.T) {
	ctx := context.Background()
	type args struct {
		ctx  context.Context
		opts []Option
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "pass:with-constant-retry",
			args: args{
				ctx: ctx,
				opts: []Option{
					WithConstantRetry(5, 1*time.Second),
				},
			},
		},
		{
			name: "pass:with-expotential-retry",
			args: args{
				ctx: ctx,
				opts: []Option{
					WithExpotentialRetry(5, 250*time.Second, 1*time.Second),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.args.ctx, tt.args.opts...)
			assert.NotNil(t, m)
			assert.NotNil(t, m.retrier)
		})
	}
}

func waitForRunningTask(t *testing.T, m *Manager, started <-chan struct{}) {
	t.Helper()
	select {
	case <-started:
		assert.Equal(t, 1, m.Stat().RunningTasks)
	case <-time.After(5 * time.Second):
		t.Fatal("task did not start")
	}
}

func TestRunWithRetry(t *testing.T) {
	expectedAttempts := 5
	ctx := context.Background()
	type args struct {
		ctx  context.Context
		opts []Option
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "pass:with-constant-retry",
			args: args{
				ctx: ctx,
				opts: []Option{
					WithConstantRetry(5, 1*time.Second),
				},
			},
		},
		{
			name: "pass:with-expotential-retry",
			args: args{
				ctx: ctx,
				opts: []Option{
					WithExpotentialRetry(5, 1*time.Second, 1*time.Second),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.args.ctx, tt.args.opts...)
			assert.NotNil(t, m)
			assert.NotNil(t, m.retrier)
			nRuns := -1
			started := make(chan struct{})
			m.Run(func(ctx context.Context) error {
				nRuns++
				if nRuns == 0 {
					close(started)
				}
				return errors.New("test")
			})
			waitForRunningTask(t, m, started)
			err := m.Wait()
			assert.Error(t, err)
			assert.ErrorContains(t, err, "test")
			assert.Equal(t, expectedAttempts, nRuns)
		})
	}
}

func TestContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type args struct {
		ctx  context.Context
		opts []Option
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "pass",
			args: args{
				ctx: ctx,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.args.ctx, tt.args.opts...)
			assert.NotNil(t, m)
			started := make(chan struct{})
			m.Run(func(ctx context.Context) error {
				close(started)
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(1 * time.Second):
					return errors.New("timeout")
				}
			})
			waitForRunningTask(t, m, started)
			cancel()
			err := m.Wait()
			assert.NotNil(t, err)
			assert.ErrorContains(t, err, "context canceled")
			assert.Equal(t, 0, m.Stat().RunningTasks)
		})
	}
}

func TestStop(t *testing.T) {
	type args struct {
		ctx  context.Context
		opts []Option
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "pass",
			args: args{
				ctx: context.Background(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.args.ctx, tt.args.opts...)
			assert.NotNil(t, m)
			started := make(chan struct{})
			m.Run(func(ctx context.Context) error {
				close(started)
				select {
				case <-ctx.Done():
				case <-time.After(1 * time.Second):
					return errors.New("timeout")
				}
				return nil
			})
			waitForRunningTask(t, m, started)
			m.Stop()
			assert.NoError(t, m.Wait())
			assert.Equal(t, 0, m.Stat().RunningTasks)
		})
	}
}
