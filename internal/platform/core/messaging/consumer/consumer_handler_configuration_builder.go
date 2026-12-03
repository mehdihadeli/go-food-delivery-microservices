package consumer

type HandlerConfigurationBuilderFunc func(HandlerConfigurationBuilder)

type HandlerConfigurationBuilder interface {
	AddHandler(handler Handler) HandlerConfigurationBuilder
	Build() *HandlersConfiguration
}

type consumerHandlerConfigurationBuilder struct {
	consumerHandlersConfiguration *HandlersConfiguration
}

func NewConsumerHandlersConfigurationBuilder() HandlerConfigurationBuilder {
	return &consumerHandlerConfigurationBuilder{consumerHandlersConfiguration: &HandlersConfiguration{}}
}

func (c *consumerHandlerConfigurationBuilder) AddHandler(handler Handler) HandlerConfigurationBuilder {
	c.consumerHandlersConfiguration.Handlers = append(c.consumerHandlersConfiguration.Handlers, handler)

	return c
}

func (c *consumerHandlerConfigurationBuilder) Build() *HandlersConfiguration {
	return c.consumerHandlersConfiguration
}
