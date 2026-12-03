package tracing

import (
	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type OTLPProvider struct {
	Name         string            `mapstructure:"name"`
	Enabled      bool              `mapstructure:"enabled"`
	OTLPEndpoint string            `mapstructure:"otlpEndpoint"`
	OTLPHeaders  map[string]string `mapstructure:"otlpHeaders"`
}

type Options struct {
	Enabled                   bool           `mapstructure:"enabled"`
	ServiceName               string         `mapstructure:"serviceName"`
	Version                   string         `mapstructure:"version"`
	InstrumentationName       string         `mapstructure:"instrumentationName"`
	ID                        int64          `mapstructure:"id"`
	AlwaysOnSampler           bool           `mapstructure:"alwaysOnSampler"`
	OTLPExporterOptions       *OTLPProvider  `mapstructure:"otlpExporterOptions"`
	JaegerExporterOptions     *OTLPProvider  `mapstructure:"jaegerExporterOptions"`
	ElasticApmExporterOptions *OTLPProvider  `mapstructure:"elasticApmExporterOptions"`
	UptraceExporterOptions    *OTLPProvider  `mapstructure:"uptraceExporterOptions"`
	SignozExporterOptions     *OTLPProvider  `mapstructure:"signozExporterOptions"`
	TempoExporterOptions      *OTLPProvider  `mapstructure:"tempoExporterOptions"`
	UseStdout                 bool           `mapstructure:"useStdout"`
	UseOTLP                   bool           `mapstructure:"useOTLP"`
	OTLPProviders             []OTLPProvider `mapstructure:"otlpProviders"`
}

func ProvideTracingConfig(
	env environment.Environment,
) (*Options, error) {
	optionName := strcase.ToLowerCamel(
		typeMapper.GetGenericTypeNameByT[Options](),
	)

	return config.BindConfigKey[*Options](optionName, env)
}
