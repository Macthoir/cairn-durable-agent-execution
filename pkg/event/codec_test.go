package event_test

import (
	"errors"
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
		Seq:        10,
		Type:       event.TypeStepStarted,
		Version:    1,
		RecordedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		Payload:    &event.StepStarted{StepID: "build", Epoch: 1},
	},
}

func TestStepStartedRoundTrip(t *testing.T) {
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
			p, ok := got.Payload.(*event.StepStarted)
			if !ok {
				t.Fatalf("Decode() payload type = %T, want %T", got.Payload, &event.StepStarted{})
			}
			if p.StepID != tt.Payload.(*event.StepStarted).StepID ||
				p.Epoch != tt.Payload.(*event.StepStarted).Epoch ||
				got.RunID != tt.RunID ||
				got.Position != tt.Position ||
				got.Seq != tt.Seq ||
				got.Type != tt.Type ||
				got.Version != tt.Version ||
				!got.RecordedAt.Equal(tt.RecordedAt) {
				t.Errorf("Decode() = %v, want %v", got, e)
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
