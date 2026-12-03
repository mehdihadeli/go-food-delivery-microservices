package queue

import (
	"go.uber.org/fx"
)

func ClientModule() fx.Option {
	return fx.Module("queue-client", ClientProviders(), ClientInvokes())
}

func ClientProviders() fx.Option {
	return fx.Options(
		fx.Provide(NewServeMux),
		fx.Provide(NewClient),
	)
}

func ClientInvokes() fx.Option {
	return fx.Options(
		fx.Invoke(HookClient),
	)
}

func WorkerModule() fx.Option {
	return fx.Module("queue-worker", ClientModule(), WorkerProviders(), WorkerInvokes())
}

func WorkerProviders() fx.Option {
	return fx.Options(
		fx.Provide(NewServer),
	)
}

func WorkerInvokes() fx.Option {
	return fx.Options(
		fx.Invoke(HookServer),
	)
}
