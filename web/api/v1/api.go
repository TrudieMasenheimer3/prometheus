package v1

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/prometheus/promql"
	"github.com/prometheus/prometheus/storage"
)

// API handles Prometheus HTTP API requests.
type API struct {
	engine *promql.Engine
}

const queryTruncationWarning = "query processing limit reached"

// NewAPI creates a new API object.
func NewAPI(engine *promql.Engine) *API {
	return &API{engine: engine}
}

// HandleQuery processes instant queries with optional limit and checks for truncation.
func (api *API) HandleQuery(r *http.Request, query string, ts time.Time, limit int) (val promql.Value, warnings promql.Warnings, err error) {
	// Request limit + 1 from engine if limit > 0
	fetchLimit := limit
	if fetchLimit > 0 {
		fetchLimit++
	}

	// In actual integration, the engine or storage handles fetching up to fetchLimit.
	// Here we simulate the query execution.
	ctx := r.Context()
	q, err := api.engine.NewInstantQuery(ctx, nil, query, ts)
	if err != nil {
		return nil, nil, err
	}
	defer q.Close()

	res := q.Exec(ctx)
	if res.Err != nil {
		return nil, nil, res.Err
	}

	val = res.Value
	warnings = res.Warnings

	// Apply truncation check based on fetchLimit
	if limit > 0 {
		switch v := val.(type) {
		case promql.Vector:
			if len(v) > limit {
				val = promql.Vector(v[:limit])
				warnings = append(warnings, errors.New(queryTruncationWarning))
			}
		case promql.Matrix:
			if len(v) > limit {
				val = promql.Matrix(v[:limit])
				warnings = append(warnings, errors.New(queryTruncationWarning))
			}
		}
	}

	return val, warnings, nil
}

// HandleQueryRange processes range queries with optional limit and checks for truncation.
func (api *API) HandleQueryRange(r *http.Request, query string, start, end time.Time, step time.Duration, limit int) (val promql.Value, warnings promql.Warnings, err error) {
	ctx := r.Context()
	q, err := api.engine.NewRangeQuery(ctx, nil, query, start, end, step)
	if err != nil {
		return nil, nil, err
	}
	defer q.Close()

	res := q.Exec(ctx)
	if res.Err != nil {
		return nil, nil, res.Err
	}

	val = res.Value
	warnings = res.Warnings

	if limit > 0 {
		switch v := val.(type) {
		case promql.Matrix:
			if len(v) > limit {
				val = promql.Matrix(v[:limit])
				warnings = append(warnings, errors.New(queryTruncationWarning))
			}
		case promql.Vector:
			if len(v) > limit {
				val = promql.Vector(v[:limit])
				warnings = append(warnings, errors.New(queryTruncationWarning))
			}
		}
	}

	return val, warnings, nil
}
