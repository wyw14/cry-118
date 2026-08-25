package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/wyw14/cry-118/internal/model"
)

type SnapshotStore struct {
	root string
}

func NewSnapshotStore(root string) (*SnapshotStore, error) {
	if root == "" {
		return nil, errors.New("snapshot root is required")
	}
	if err := os.MkdirAll(filepath.Join(root, "snapshots"), 0o755); err != nil {
		return nil, err
	}
	return &SnapshotStore{root: root}, nil
}

func (s *SnapshotStore) Save(snapshot model.SystemSnapshot) error {
	if snapshot.CreatedAt.IsZero() {
		snapshot.CreatedAt = time.Now().UTC()
	}
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	temporary := filepath.Join(s.root, "snapshots", "system.json.tmp")
	final := filepath.Join(s.root, "snapshots", "system.json")
	if err := os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return err
	}
	file, err := os.OpenFile(temporary, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, final)
}

func (s *SnapshotStore) Load() (model.SystemSnapshot, error) {
	path := filepath.Join(s.root, "snapshots", "system.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return model.NewSystemSnapshot(time.Now()), nil
	}
	if err != nil {
		return model.SystemSnapshot{}, err
	}
	var snapshot model.SystemSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return model.SystemSnapshot{}, err
	}
	if snapshot.Trains == nil {
		snapshot.Trains = map[string]model.Train{}
	}
	if snapshot.Isolations == nil {
		snapshot.Isolations = map[string][]model.Isolation{}
	}
	if snapshot.Soaks == nil {
		snapshot.Soaks = map[string]model.SoakState{}
	}
	for trainID, state := range snapshot.Soaks {
		state.Deadline = time.Time{}
		snapshot.Soaks[trainID] = state
	}
	if snapshot.Commands == nil {
		snapshot.Commands = map[string]model.DeviceCommand{}
	}
	if snapshot.Cursors == nil {
		snapshot.Cursors = map[string]uint64{}
	}
	return snapshot, nil
}
