package store

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPositionWriteRequiresExactCompletion(t *testing.T) {
	for _, expected := range []string{"UPDATE 1", "DELETE 1"} {
		for _, got := range []string{"", "UPDATE 0", "DELETE 0", "UPDATE 2", "DELETE 2", "UPDATE 1", "DELETE 1", "SELECT 1", "UPDATE 01", "UPDATE 18446744073709551617"} {
			tag := pgconn.NewCommandTag(got)
			err := checkPositionWrite(tag, nil, expected)
			if (got == expected && err != nil) || (got != expected && !errors.Is(err, ErrPositionConflict)) {
				t.Errorf("expected %q, got %q, error %v", expected, got, err)
			}
			if err := checkPositionWrite(tag, context.Canceled, expected); !errors.Is(err, context.Canceled) {
				t.Errorf("%q suppressed execution error", got)
			}
		}
	}
}

func TestPositionWriteRejectsInvalidValuesBeforePool(t *testing.T) {
	p := &Postgres{}
	for _, value := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if p.UpdatePositionPeak(t.Context(), 1, value) == nil || p.UpdatePositionQuantity(t.Context(), 1, value) == nil {
			t.Errorf("invalid position mutation accepted: %g", value)
		}
	}
}
