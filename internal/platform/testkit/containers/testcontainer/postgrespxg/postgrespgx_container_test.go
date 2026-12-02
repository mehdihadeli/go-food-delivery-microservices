package postgrespxg

import (
	"context"
	"testing"

	defaultLogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Custom_PostgresPgx_Container(t *testing.T) {
	gorm, err := NewPostgresPgxContainers(
		defaultLogger.GetLogger(),
	).PopulateContainerOptions(context.Background(), t)
	require.NoError(t, err)

	assert.NotNil(t, gorm)
}
