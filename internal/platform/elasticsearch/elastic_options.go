package elasticsearch

import (
	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type ElasticOptions struct {
	URL string `mapstructure:"url"`
}

func provideConfig(env environment.Environment) (*ElasticOptions, error) {
	optionName := strcase.ToLowerCamel(typeMapper.GetGenericTypeNameByT[ElasticOptions]())

	return config.BindConfigKey[*ElasticOptions](optionName, env)
}
