package journal

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-118/internal/model"
)

type CommandLedger struct {
	mu    sync.Mutex
	store *FileStore
	byKey map[string]model.DeviceCommand
	byID  map[string]model.DeviceCommand
	clock func() time.Time
}

func NewCommandLedger(store *FileStore, clock func() time.Time) *CommandLedger {
	if clock == nil {
		clock = time.Now
	}
	return &CommandLedger{
		store: store,
		byKey: map[string]model.DeviceCommand{},
		byID:  map[string]model.DeviceCommand{},
		clock: clock,
	}
}

func (l *CommandLedger) Accepted(command model.DeviceCommand) (model.DeviceCommand, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if existing, ok := l.byKey[command.Key()]; ok && existing.Accepted {
		return existing, nil
	}
	command = command.Accept()
	if l.store != nil {
		record, err := NewRecord("devices", "command.accepted", command.DeviceID, command.CycleID, command, l.clock())
		if err != nil {
			return model.DeviceCommand{}, err
		}
		if _, err := l.store.Append(record); err != nil {
			return model.DeviceCommand{}, err
		}
	}
	l.byKey[command.Key()] = command
	l.byID[command.ID.String()] = command
	return command, nil
}

func (l *CommandLedger) Confirm(commandID string) (model.DeviceCommand, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	command, ok := l.byID[commandID]
	if !ok {
		return model.DeviceCommand{}, errors.New("command not found")
	}
	command = command.Confirm(l.clock())
	if l.store != nil {
		record, err := NewRecord("devices", "command.confirmed", command.DeviceID, command.CycleID, command, l.clock())
		if err != nil {
			return model.DeviceCommand{}, err
		}
		if _, err := l.store.Append(record); err != nil {
			return model.DeviceCommand{}, err
		}
	}
	l.byKey[command.Key()] = command
	l.byID[command.ID.String()] = command
	return command, nil
}

func (l *CommandLedger) LookupStep(key string) (model.DeviceCommand, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	command, ok := l.byKey[key]
	return command, ok
}

func (l *CommandLedger) Commands() []model.DeviceCommand {
	l.mu.Lock()
	defer l.mu.Unlock()
	result := make([]model.DeviceCommand, 0, len(l.byID))
	for _, command := range l.byID {
		result = append(result, command)
	}
	return result
}
