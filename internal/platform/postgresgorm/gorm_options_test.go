package postgresgorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOptionsName(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "gormOptions", optionName)
}
