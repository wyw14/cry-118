package journal

import (
	"fmt"
	"sort"

	"github.com/wyw14/cry-118/internal/model"
)

type Projection struct {
	Snapshot model.SystemSnapshot
	Applied  map[string]uint64
}

func NewProjection(snapshot model.SystemSnapshot) *Projection {
	return &Projection{Snapshot: snapshot.Clone(), Applied: map[string]uint64{}}
}

func (p *Projection) Apply(record Record) error {
	if record.Sequence <= p.Applied[record.Partition] {
		return nil
	}
	switch record.Kind {
	case "train.updated":
		train, err := DecodeRecord[model.Train](record)
		if err != nil {
			return err
		}
		if err := train.Validate(); err != nil {
			return err
		}
		p.Snapshot.Trains[train.ID] = train
	case "isolation.updated":
		values, err := DecodeRecord[[]model.Isolation](record)
		if err != nil {
			return err
		}
		p.Snapshot.Isolations[record.Subject] = values
	case "soak.updated":
		value, err := DecodeRecord[model.SoakState](record)
		if err != nil {
			return err
		}
		p.Snapshot.Soaks[value.TrainID] = value
	case "command.accepted", "command.confirmed":
		command, err := DecodeRecord[model.DeviceCommand](record)
		if err != nil {
			return err
		}
		p.Snapshot.Commands[command.Key()] = command
	case "evidence.recorded":
	default:
		return fmt.Errorf("unsupported journal record kind %q", record.Kind)
	}
	p.Applied[record.Partition] = record.Sequence
	p.Snapshot.Cursors[record.Partition] = record.Sequence
	p.Snapshot.Version++
	return nil
}

func Replay(store *FileStore, snapshot model.SystemSnapshot) (model.SystemSnapshot, error) {
	projection := NewProjection(snapshot)
	partitions, err := store.Partitions()
	if err != nil {
		return model.SystemSnapshot{}, err
	}
	sort.Strings(partitions)
	for _, partition := range partitions {
		after := snapshot.Cursors[partition]
		records, err := store.Records(partition, after)
		if err != nil {
			return model.SystemSnapshot{}, err
		}
		for _, record := range records {
			if err := projection.Apply(record); err != nil {
				return model.SystemSnapshot{}, err
			}
		}
	}
	return projection.Snapshot, nil
}
