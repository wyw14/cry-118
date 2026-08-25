package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type FileStore struct {
	mu      sync.Mutex
	root    string
	cursors map[string]uint64
}

func OpenFileStore(root string) (*FileStore, error) {
	if root == "" {
		return nil, errors.New("journal root is required")
	}
	if err := os.MkdirAll(filepath.Join(root, "events"), 0o755); err != nil {
		return nil, err
	}
	store := &FileStore{root: root, cursors: map[string]uint64{}}
	if err := store.loadCursors(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *FileStore) Append(record Record) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.cursors[record.Partition] + 1
	record.Sequence = next
	if err := record.Validate(); err != nil {
		return Record{}, err
	}
	path := s.partitionPath(record.Partition)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return Record{}, err
	}
	encoder := json.NewEncoder(file)
	encodeErr := encoder.Encode(record)
	syncErr := file.Sync()
	closeErr := file.Close()
	if encodeErr != nil {
		return Record{}, encodeErr
	}
	if syncErr != nil {
		return Record{}, syncErr
	}
	if closeErr != nil {
		return Record{}, closeErr
	}
	s.cursors[record.Partition] = next
	if err := s.saveCursorsLocked(); err != nil {
		return Record{}, err
	}
	return record, nil
}

func (s *FileStore) Records(partition string, after uint64) ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recordsLocked(partition, after)
}

func (s *FileStore) recordsLocked(partition string, after uint64) ([]Record, error) {
	file, err := os.Open(s.partitionPath(partition))
	if errors.Is(err, os.ErrNotExist) {
		return []Record{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	result := []Record{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		var record Record
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return nil, fmt.Errorf("decode partition %s: %w", partition, err)
		}
		if record.Sequence > after {
			result = append(result, record)
		}
	}
	return result, scanner.Err()
}

func (s *FileStore) Partitions() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(s.root, "events"))
	if err != nil {
		return nil, err
	}
	partitions := []string{}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".jsonl" {
			continue
		}
		partitions = append(partitions, entry.Name()[:len(entry.Name())-6])
	}
	sort.Strings(partitions)
	return partitions, nil
}

func (s *FileStore) Cursor(partition string) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cursors[partition]
}

func (s *FileStore) partitionPath(partition string) string {
	return filepath.Join(s.root, "events", partition+".jsonl")
}

func (s *FileStore) loadCursors() error {
	data, err := os.ReadFile(filepath.Join(s.root, "cursors.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.cursors)
}

func (s *FileStore) saveCursorsLocked() error {
	data, err := json.MarshalIndent(s.cursors, "", "  ")
	if err != nil {
		return err
	}
	temporary := filepath.Join(s.root, "cursors.json.tmp")
	final := filepath.Join(s.root, "cursors.json")
	if err := os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, final)
}
