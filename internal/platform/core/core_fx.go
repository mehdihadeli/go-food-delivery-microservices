package core

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer/json"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module(
		"corefx",
		fx.Provide(
			typeMapper.NewTypeMapper,
			mapper.NewMapper,
			json.NewDefaultJSONSerializer,
			json.NewDefaultEventJSONSerializer,
			json.NewDefaultMessageJSONSerializer,
			json.NewDefaultMetadataJSONSerializer,
		),
	)
}
