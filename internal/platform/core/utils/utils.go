package utils

import (
	"reflect"

	"github.com/ahmetb/go-linq/v3"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/domain"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/events"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

func GetAllDomainEventTypes(mapper *typeMapper.TypeMapper) []reflect.Type {
	var types []reflect.Type

	d := linq.From(mapper.GetAllRegisteredTypes()).
		SelectManyT(func(i linq.KeyValue) linq.Query {
			return linq.From(i.Value)
		})
	d.ToSlice(&types)
	res := typeMapper.TypesImplementedInterfaceWithFilterTypes[domain.IDomainEvent](types)
	linq.From(res).Distinct().ToSlice(&types)

	return types
}

func GetAllEventTypes(mapper *typeMapper.TypeMapper) []reflect.Type {
	var types []reflect.Type

	d := linq.From(mapper.GetAllRegisteredTypes()).
		SelectManyT(func(i linq.KeyValue) linq.Query {
			return linq.From(i.Value)
		})
	d.ToSlice(&types)
	res := typeMapper.TypesImplementedInterfaceWithFilterTypes[events.IEvent](types)
	linq.From(res).Distinct().ToSlice(&types)

	return types
}
