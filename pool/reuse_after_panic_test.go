package pool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sourcegraph/conc/pool"
	"github.com/stretchr/testify/require"
)

func TestReuseAfterPanic(t *testing.T) {
	t.Parallel()
	previousError := errors.New("previous batch")
	currentError := errors.New("current batch")

	t.Run("pool", func(t *testing.T) {
		p := pool.New().WithMaxGoroutines(1)
		p.Go(func() { panic("previous batch") })
		require.Panics(t, p.Wait)

		var ran bool
		p.Go(func() { ran = true })
		require.NotPanics(t, p.Wait)
		require.True(t, ran)
		require.Equal(t, 1, p.MaxGoroutines())
	})

	t.Run("errors", func(t *testing.T) {
		p := pool.New().WithErrors().WithFirstError()
		p.Go(func() error { return previousError })
		p.Go(func() error { panic("previous batch") })
		require.Panics(t, func() { _ = p.Wait() })

		p.Go(func() error { return currentError })
		var err error
		require.NotPanics(t, func() { err = p.Wait() })
		require.ErrorIs(t, err, currentError)
	})

	t.Run("results", func(t *testing.T) {
		p := pool.NewWithResults[int]()
		p.Go(func() int { return 1 })
		p.Go(func() int { panic("previous batch") })
		require.Panics(t, func() { _ = p.Wait() })

		p.Go(func() int { return 2 })
		var results []int
		require.NotPanics(t, func() { results = p.Wait() })
		require.Equal(t, []int{2}, results)
	})

	t.Run("results and errors", func(t *testing.T) {
		p := pool.NewWithResults[int]().WithErrors().WithCollectErrored()
		p.Go(func() (int, error) { return 1, previousError })
		p.Go(func() (int, error) { panic("previous batch") })
		require.Panics(t, func() { _, _ = p.Wait() })

		p.Go(func() (int, error) { return 2, currentError })
		var results []int
		var err error
		require.NotPanics(t, func() { results, err = p.Wait() })
		require.Equal(t, []int{2}, results)
		require.ErrorIs(t, err, currentError)
		require.NotErrorIs(t, err, previousError)
	})

	t.Run("results with context", func(t *testing.T) {
		p := pool.NewWithResults[int]().WithContext(context.Background())
		p.Go(func(context.Context) (int, error) { return 1, nil })
		p.Go(func(context.Context) (int, error) { panic("previous batch") })
		require.Panics(t, func() { _, _ = p.Wait() })

		p.Go(func(context.Context) (int, error) { return 2, nil })
		var results []int
		var err error
		require.NotPanics(t, func() { results, err = p.Wait() })
		require.Equal(t, []int{2}, results)
		require.NoError(t, err)
	})
}
