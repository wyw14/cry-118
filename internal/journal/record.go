package journal

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Record struct {
	ID        uuid.UUID       `json:"id"`
	Partition string          `json:"partition"`
	Sequence  uint64          `json:"sequence"`
	Kind      string          `json:"kind"`
	Subject   string          `json:"subject"`
	CycleID   uuid.UUID       `json:"cycle_id,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	Data      json.RawMessage `json:"data"`
}

func NewRecord(partition, kind, subject string, cycleID uuid.UUID, data any, now time.Time) (Record, error) {
	if partition == "" || kind == "" || subject == "" {
		return Record{}, errors.New("partition, kind and subject are required")
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return Record{}, err
	}
	return Record{
		ID:        uuid.New(),
		Partition: partition,
		Kind:      kind,
		Subject:   subject,
		CycleID:   cycleID,
		CreatedAt: now.UTC(),
		Data:      payload,
	}, nil
}

func (r Record) Validate() error {
	if r.ID == uuid.Nil {
		return errors.New("record id is required")
	}
	if r.Partition == "" || r.Kind == "" || r.Subject == "" {
		return errors.New("record routing fields are required")
	}
	if r.Sequence == 0 {
		return errors.New("record sequence must be positive")
	}
	if r.CreatedAt.IsZero() {
		return errors.New("record creation time is required")
	}
	if !json.Valid(r.Data) {
		return errors.New("record data is not valid json")
	}
	return nil
}

func DecodeRecord[T any](record Record) (T, error) {
	var value T
	err := json.Unmarshal(record.Data, &value)
	return value, err
}
