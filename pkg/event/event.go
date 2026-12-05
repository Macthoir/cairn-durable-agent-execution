// Package event defines ledger records and their versioned JSON representation.
package event

import (
	"errors"
	"time"
)

// Event is a payload implemented by the event types in this package.
type Event interface{ isEvent() }

// Envelope holds the metadata assigned by the Run Store and one event payload.
type Envelope struct {
	RunID      string
	Position   uint64
	Seq        uint64
	Type       string
	Version    uint32
	RecordedAt time.Time
	Payload    Event
}

const (
	TypeRunSubmitted  = "run_submitted"
	TypeStepScheduled = "step_scheduled"
	TypeStepStarted   = "step_started"
	TypeStepSucceeded = "step_succeeded"
	TypeStepFailed    = "step_failed"
	TypeRunSucceeded  = "run_succeeded"
	TypeRunFailed     = "run_failed"
	TypeRunCancelled  = "run_cancelled"
)

// PayloadRef identifies externally stored content. An empty Ref means no content.
type PayloadRef struct {
	Ref string `json:"ref"`
}

type RunSubmitted struct {
	WorkflowID     string `json:"workflow_id"`
	DeciderVersion string `json:"decider_version"`
}

type StepScheduled struct {
	StepID string     `json:"step_id"`
	Kind   string     `json:"kind"`
	Input  PayloadRef `json:"input"`
}

// StepStarted records an attempt before external work is launched.
// It does not prove that launching succeeded or that the action completed.
type StepStarted struct {
	StepID string `json:"step_id"`
	Epoch  uint64 `json:"epoch"`
}

type StepSucceeded struct {
	StepID string     `json:"step_id"`
	Epoch  uint64     `json:"epoch"`
	Output PayloadRef `json:"output"`
}

type FailurePhase string

const (
	PhaseStartup   FailurePhase = "startup"
	PhaseExecution FailurePhase = "execution"
)

// StepFailed describes a known failure, not an attempt with an unknown outcome.
type StepFailed struct {
	StepID  string       `json:"step_id"`
	Epoch   uint64       `json:"epoch"`
	Phase   FailurePhase `json:"phase"`
	Message string       `json:"message"`
}

type RunSucceeded struct{}

type RunFailed struct {
	Message string `json:"message"`
}

type RunCancelled struct {
	Reason string `json:"reason"`
}

func (*RunSubmitted) isEvent()  {}
func (*StepScheduled) isEvent() {}
func (*StepStarted) isEvent()   {}
func (*StepSucceeded) isEvent() {}
func (*StepFailed) isEvent()    {}
func (*RunSucceeded) isEvent()  {}
func (*RunFailed) isEvent()     {}
func (*RunCancelled) isEvent()  {}

func (e *RunSubmitted) validate() error {
	if e.WorkflowID == "" || e.DeciderVersion == "" {
		return errors.New("workflow_id and decider_version are required")
	}
	return nil
}

func (e *StepScheduled) validate() error {
	if e.StepID == "" || e.Kind == "" {
		return errors.New("step_id and kind are required")
	}
	return nil
}

func validateAttempt(stepID string, epoch uint64) error {
	if stepID == "" || epoch == 0 {
		return errors.New("step_id must be nonempty and epoch must be positive")
	}
	return nil
}

func (e *StepStarted) validate() error { return validateAttempt(e.StepID, e.Epoch) }

func (e *StepSucceeded) validate() error { return validateAttempt(e.StepID, e.Epoch) }

func (e *StepFailed) validate() error {
	if err := validateAttempt(e.StepID, e.Epoch); err != nil {
		return err
	}
	if e.Phase != PhaseStartup && e.Phase != PhaseExecution {
		return errors.New("phase must be startup or execution")
	}
	if e.Message == "" {
		return errors.New("message is required")
	}
	return nil
}

func (*RunSucceeded) validate() error { return nil }

func (e *RunFailed) validate() error {
	if e.Message == "" {
		return errors.New("message is required")
	}
	return nil
}

func (*RunCancelled) validate() error { return nil }
