package appendResult

type AppendEventsResult struct {
	GlobalPosition      uint64
	NextExpectedVersion uint64
}

func From(globalPosition, nextExpectedVersion uint64) *AppendEventsResult {
	return &AppendEventsResult{
		GlobalPosition:      globalPosition,
		NextExpectedVersion: nextExpectedVersion,
	}
}

func NoOp() *AppendEventsResult {
	return From(0, 0)
}
