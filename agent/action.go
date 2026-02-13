package agent

import "context"

type Step struct {
	ID string
}

type Parameters map[string]interface{}

type StepAction struct {
	ActionName string
	Inputs     Parameters
	Outputs    Parameters
}

type Action interface {
	Execute(ctx context.Context, action *StepAction, step *Step) error
}
