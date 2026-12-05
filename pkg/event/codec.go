package event

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"time"
)

var (
	ErrUnknownType        = errors.New("unknown event type")
	ErrUnsupportedVersion = errors.New("unsupported event version")
	ErrInvalidEvent       = errors.New("invalid event")
)

type validatedEvent interface {
	Event
	validate() error
}

// All initial payload schemas use version 1. Tags are storage identifiers and
// must remain stable even if Go types are renamed.
var registry = map[string]func() validatedEvent{
	TypeRunSubmitted:  func() validatedEvent { return &RunSubmitted{} },
	TypeStepScheduled: func() validatedEvent { return &StepScheduled{} },
	TypeStepStarted:   func() validatedEvent { return &StepStarted{} },
	TypeStepSucceeded: func() validatedEvent { return &StepSucceeded{} },
	TypeStepFailed:    func() validatedEvent { return &StepFailed{} },
	TypeRunSucceeded:  func() validatedEvent { return &RunSucceeded{} },
	TypeRunFailed:     func() validatedEvent { return &RunFailed{} },
	TypeRunCancelled:  func() validatedEvent { return &RunCancelled{} },
}

// wireEnvelope delays payload decoding until the tag and version are checked.
type wireEnvelope struct {
	RunID      string          `json:"run_id"`
	Position   uint64          `json:"position"`
	Seq        uint64          `json:"seq"`
	Type       string          `json:"type"`
	Version    uint32          `json:"version"`
	RecordedAt time.Time       `json:"recorded_at"`
	Payload    json.RawMessage `json:"payload"`
}

func newPayload(tag string, version uint32) (validatedEvent, error) {
	if tag == "" {
		return nil, fmt.Errorf("%w: type is required", ErrInvalidEvent)
	}
	constructor, ok := registry[tag]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownType, tag)
	}
	if version != 1 {
		return nil, fmt.Errorf("%w: type %q version %d", ErrUnsupportedVersion, tag, version)
	}
	return constructor(), nil
}

func validateMetadata(e Envelope) error {
	if e.RunID == "" || e.Position == 0 || e.Seq == 0 || e.RecordedAt.IsZero() {
		return fmt.Errorf("%w: run_id, positive position and seq, and recorded_at are required", ErrInvalidEvent)
	}
	return nil
}

// Encode validates one record and serializes it without assigning metadata.
func Encode(e Envelope) ([]byte, error) {
	expected, err := newPayload(e.Type, e.Version)
	if err != nil {
		return nil, err
	}
	if err := validateMetadata(e); err != nil {
		return nil, err
	}
	// Matching the registered pointer type first makes the nil check safe and
	// prevents embedded or unrelated implementations from reaching validation.
	if reflect.TypeOf(e.Payload) != reflect.TypeOf(expected) || reflect.ValueOf(e.Payload).IsNil() {
		return nil, fmt.Errorf("%w: type %q requires a nonnil %T payload", ErrInvalidEvent, e.Type, expected)
	}
	if err := e.Payload.(validatedEvent).validate(); err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrInvalidEvent, e.Type, err)
	}
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return nil, fmt.Errorf("%w: encode payload: %w", ErrInvalidEvent, err)
	}
	data, err := json.Marshal(wireEnvelope{
		RunID: e.RunID, Position: e.Position, Seq: e.Seq,
		Type: e.Type, Version: e.Version, RecordedAt: e.RecordedAt, Payload: payload,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: encode envelope: %w", ErrInvalidEvent, err)
	}
	return data, nil
}

// Decode rejects unsupported schemas and validates the reconstructed record.
// It does not check transitions or consult ledger history.
func Decode(data []byte) (Envelope, error) {
	var wire wireEnvelope
	if err := decodeStrict(data, &wire); err != nil {
		return Envelope{}, fmt.Errorf("%w: decode envelope: %w", ErrInvalidEvent, err)
	}
	payload, err := newPayload(wire.Type, wire.Version)
	if err != nil {
		return Envelope{}, err
	}
	e := Envelope{
		RunID: wire.RunID, Position: wire.Position, Seq: wire.Seq,
		Type: wire.Type, Version: wire.Version, RecordedAt: wire.RecordedAt, Payload: payload,
	}
	if err := validateMetadata(e); err != nil {
		return Envelope{}, err
	}
	if len(wire.Payload) == 0 || bytes.Equal(bytes.TrimSpace(wire.Payload), []byte("null")) {
		return Envelope{}, fmt.Errorf("%w: payload must be a nonnull object", ErrInvalidEvent)
	}
	if err := decodeStrict(wire.Payload, payload); err != nil {
		return Envelope{}, fmt.Errorf("%w: decode %s: %w", ErrInvalidEvent, wire.Type, err)
	}
	if err := payload.validate(); err != nil {
		return Envelope{}, fmt.Errorf("%w: %s: %w", ErrInvalidEvent, wire.Type, err)
	}
	return e, nil
}

func decodeStrict(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("unexpected JSON after record")
	}
	return nil
}
