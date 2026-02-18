package service

import (
	"context"
	"sync"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/internal/data"
	"bitbucket.org/hyblock/go-api/pkg/constants"
)

// RunPerExchange runs fn once per exchange concurrently and returns the first error, if any.
// fn receives the context, index, and exchange name.
func RunPerExchange(ctx context.Context, exchanges []string, fn func(ctx context.Context, i int, exchange string) error) error {
	if len(exchanges) == 0 {
		return nil
	}
	var wg sync.WaitGroup
	errCh := make(chan error, len(exchanges))
	for i, exchange := range exchanges {
		wg.Add(1)
		go func(idx int, exch string) {
			defer wg.Done()
			if err := fn(ctx, idx, exch); err != nil {
				errCh <- err
			}
		}(i, exchange)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

// FetchPerExchange runs fetcher for each exchange concurrently and collects results into [][]T.
// fetcher receives (ctx, index, exchange, symbol). symbol is GetSymbol(exchange, coin).
// Returns the first error from any fetcher, or merged slices in order of exchanges.
func FetchPerExchange[T any](ctx context.Context, exchanges []string, coin string, fetcher func(ctx context.Context, idx int, exchange, symbol string) ([]T, error)) ([][]T, error) {
	merged := make([][]T, len(exchanges))
	err := RunPerExchange(ctx, exchanges, func(ctx context.Context, i int, exchange string) error {
		symbol := catalog.GetSymbol(exchange, coin)
		rows, err := fetcher(ctx, i, exchange, symbol)
		if err != nil {
			return err
		}
		merged[i] = rows
		return nil
	})
	if err != nil {
		return nil, err
	}
	return merged, nil
}

// ApplyLimitAndSort returns the most recent limit points; sort controls order (asc = oldest-first, desc = newest-first).
// Reuses data.ReverseSlice for in-place reverse.
func ApplyLimitAndSort[T any](agg []T, sort string, limit int) []T {
	if sort == constants.SortDesc {
		data.ReverseSlice(agg)
	}
	if len(agg) > limit {
		if sort == constants.SortDesc {
			agg = agg[:limit]
		} else {
			agg = agg[len(agg)-limit:]
		}
	}
	return agg
}
