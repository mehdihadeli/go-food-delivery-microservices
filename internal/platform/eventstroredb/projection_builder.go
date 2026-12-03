package eventstroredb

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"
)

type projectionsBuilder struct {
	projectionConfiguration *ProjectionsConfigurations
}

func NewProjectionsBuilder() ProjectionsBuilder {
	return &projectionsBuilder{
		projectionConfiguration: &ProjectionsConfigurations{},
	}
}

func (p *projectionsBuilder) AddProjection(proj projection.IProjection) ProjectionsBuilder {
	p.projectionConfiguration.Projections = append(p.projectionConfiguration.Projections, proj)

	return p
}

func (p *projectionsBuilder) AddProjections(projections []projection.IProjection) ProjectionsBuilder {
	p.projectionConfiguration.Projections = append(p.projectionConfiguration.Projections, projections...)

	return p
}

func (p *projectionsBuilder) Build() *ProjectionsConfigurations {
	return p.projectionConfiguration
}
