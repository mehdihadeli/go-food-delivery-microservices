package hypothesis

import (
	"context"
	"time"

	"github.com/goccy/go-reflect"
	testUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/utils"
	"github.com/stretchr/testify/assert"
)

type Hypothesis[T any] interface {
	Validate(ctx context.Context, message string, timeout time.Duration)
	Test(ctx context.Context, item T)
}

type hypothesis[T any] struct {
	data      T
	condition func(item T) bool
	t         assert.TestingT
}

func (h *hypothesis[T]) Validate(_ context.Context, message string, timeout time.Duration) {
	err := testUtils.WaitUntilConditionMet(func() bool {
		return !reflect.ValueOf(h.data).IsZero()
	}, timeout)
	if err != nil {
		assert.FailNowf(h.t, "hypothesis validation failed, %s", message)
	}
}

func (h *hypothesis[T]) Test(_ context.Context, item T) {
	h.data = item
}
