package event_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	event "github.com/Macthoir/cairn-durable-agent-execution/pkg/event"
)

var eventtest = []struct {
	name       string
	RunID      string
	Position   uint64
	Seq        uint64
	Type       string
	Version    uint32
	RecordedAt time.Time
	Payload    event.Event
}{
	{
		name:       "StepStarted",
		RunID:      "run-1",
		Position:   2,
		Seq:        3,
		Type:       event.TypeStepStarted,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 1, time.UTC),
		Payload:    &event.StepStarted{StepID: "build", Epoch: 1},
	},
	{
		name:       "RunSubmitted",
		RunID:      "run-2",
		Position:   3,
		Seq:        4,
		Type:       event.TypeRunSubmitted,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 2, time.UTC),
		Payload:    &event.RunSubmitted{WorkflowID: "test_workflow", DeciderVersion: "1.0"},
	},
	{
		name:       "StepScheduled",
		RunID:      "run-3",
		Position:   4,
		Seq:        5,
		Type:       event.TypeStepScheduled,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 3, time.UTC),
		Payload:    &event.StepScheduled{StepID: "build", Kind: "fake_step", Input: event.PayloadRef{Ref: "testRef"}},
	},
	{
		name:       "StepSucceeded",
		RunID:      "run-4",
		Position:   5,
		Seq:        6,
		Type:       event.TypeStepSucceeded,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 4, time.UTC),
		Payload:    &event.StepSucceeded{StepID: "build", Epoch: 1, Output: event.PayloadRef{Ref: "testRef"}},
	},
	{
		name:       "StepFailed",
		RunID:      "run-5",
		Position:   6,
		Seq:        7,
		Type:       event.TypeStepFailed,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 5, time.UTC),
		Payload:    &event.StepFailed{StepID: "build", Epoch: 1, Phase: event.PhaseStartup, Message: "Error: Step Failed"},
	},
	{
		name:       "RunSucceeded",
		RunID:      "run-6",
		Position:   7,
		Seq:        8,
		Type:       event.TypeRunSucceeded,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 6, time.UTC),
		Payload:    &event.RunSucceeded{},
	},
	{
		name:       "RunFailed",
		RunID:      "run-7",
		Position:   8,
		Seq:        9,
		Type:       event.TypeRunFailed,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 7, time.UTC),
		Payload:    &event.RunFailed{Message: "Error: Failed"},
	},
	{
		name:       "RunCancelled",
		RunID:      "run-8",
		Position:   9,
		Seq:        10,
		Type:       event.TypeRunCancelled,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 8, time.UTC),
		Payload:    &event.RunCancelled{Reason: "Warning: Run Cancelled"},
	},
}

func TestRoundTrip(t *testing.T) {
	for _, tt := range eventtest {
		t.Run(tt.name, func(t *testing.T) {
			e := event.Envelope{
				RunID:      tt.RunID,
				Position:   tt.Position,
				Seq:        tt.Seq,
				Type:       tt.Type,
				Version:    tt.Version,
				RecordedAt: tt.RecordedAt,
				Payload:    tt.Payload,
			}
			data, err := event.Encode(e)
			if err != nil {
				t.Fatalf("Encode() error = %v", err)
			}
			got, err := event.Decode(data)
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if !reflect.DeepEqual(e, got) {
				t.Fatalf("Decoded data = %v, want %v", got, e)
			}
		})
	}
}

var decodeErrorTests = []struct {
	name    string
	data    []byte
	wantErr error
}{
	{
		name:    "UnknownType",
		data:    []byte(`{"run_id":"run-1","position":2,"seq":10,"type":"future_event","version":1,"recorded_at":"2023-01-01T00:00:00Z","payload":{}}`),
		wantErr: event.ErrUnknownType,
	},
	{
		name:    "InvalidVersion",
		data:    []byte(`{"run_id":"run-1","position":2,"seq":10,"type":"step_started","version":2,"recorded_at":"2023-01-01T00:00:00Z","payload":{"step_id":"build","epoch":1}}`),
		wantErr: event.ErrUnsupportedVersion,
	},
}

func TestDecodeErrors(t *testing.T) {
	for _, tt := range decodeErrorTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := event.Decode(tt.data)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Decode() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

var encodeErrorTests = []struct {
	name    string
	data    event.Envelope
	wantErr error
}{
	{
		name: "UnknownType",
		data: event.Envelope{
			RunID:      "run-1",
			Position:   1,
			Seq:        1,
			Type:       "TypeFakeType",
			Version:    1,
			RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			Payload:    &event.StepStarted{StepID: "build", Epoch: 1},
		},
		wantErr: event.ErrUnknownType,
	},
	{
		name: "InvalidVersion",
		data: event.Envelope{
			RunID:      "run-1",
			Position:   1,
			Seq:        1,
			Type:       event.TypeStepStarted,
			Version:    69420,
			RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			Payload:    &event.StepStarted{StepID: "build", Epoch: 1},
		},
		wantErr: event.ErrUnsupportedVersion,
	},
	{
		name: "InvalidPayload",
		data: event.Envelope{
			RunID:      "run-1",
			Position:   1,
			Seq:        1,
			Type:       event.TypeStepFailed,
			Version:    1,
			RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			Payload:    &event.StepFailed{StepID: "", Epoch: 1, Phase: event.PhaseStartup, Message: "Event failed at PhaseStartup"},
		},
		wantErr: event.ErrInvalidEvent,
	},
	{
		name: "InvalidMetaData",
		data: event.Envelope{
			RunID:      "",
			Position:   1,
			Seq:        1,
			Type:       event.TypeStepStarted,
			Version:    1,
			RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			Payload:    &event.StepStarted{StepID: "build", Epoch: 1},
		},
		wantErr: event.ErrInvalidEvent,
	},
	{
		name: "NilPayload",
		data: event.Envelope{
			RunID:      "run-1",
			Position:   1,
			Seq:        1,
			Type:       event.TypeStepStarted,
			Version:    1,
			RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			Payload:    (*event.StepStarted)(nil),
		},
		wantErr: event.ErrInvalidEvent,
	},
}

func TestEncodeErrors(t *testing.T) {
	for _, tt := range encodeErrorTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := event.Encode(tt.data)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Encode() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
