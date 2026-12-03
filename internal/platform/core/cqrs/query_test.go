package cqrs

import (
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/assert"
)

func Test_Query(t *testing.T) {
	t.Parallel()

	query := &GetProductByID{
		Query:     NewQueryByT[*GetProductByID](),
		ProductID: uuid.NewV4(),
	}

	isImplementedQuery := typemapper.ImplementedInterfaceT[Query](query)
	assert.True(t, isImplementedQuery)

	var i interface{} = query

	_, isQuery := i.(Query)
	_, isTypeInfo := i.(TypeInfo)
	_, isCommand := i.(Command)
	_, isRequest := i.(Request)

	assert.True(t, isQuery)
	assert.False(t, isCommand)
	assert.True(t, isTypeInfo)
	assert.True(t, isRequest)

	assert.True(t, IsQuery(query))
	assert.False(t, IsCommand(query))
	assert.True(t, IsRequest(query))

	assert.Equal(t, query.ShortTypeName(), "*GetProductByID")
	assert.Equal(t, query.FullTypeName(), "*cqrs.GetProductByID")
}

type GetProductByID struct {
	Query

	ProductID uuid.UUID
}
