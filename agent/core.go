package agent

import "context"

type Agent interface {
	NextStep(ctx context.Context) StepAction
}

type RunnerAgent interface {
	Run(ctx context.Context)
}
