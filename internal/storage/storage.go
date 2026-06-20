package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type ClipType string

const (
	TypeText ClipType = "text"
	TypeFile ClipType = "file"
)

type ClipRecord struct {
	ID        string    `json:"id"`
	Type      ClipType  `json:"type"`
	Content   string    `json:"content"`
	Hash      string    `json:"hash"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	dirPath string
	dbPath  string
}

func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dirPath := filepath.Join(home, ".clipman")
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	return &Store{
		dirPath: dirPath,
		dbPath:  filepath.Join(dirPath, "history.json"),
	}, nil
}

func (s *Store) load() ([]ClipRecord, error) {
	data, err := os.ReadFile(s.dbPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []ClipRecord{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []ClipRecord{}, nil
	}
	var records []ClipRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func (s *Store) save(records []ClipRecord) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.dbPath, data, 0644)
}

func computeHash(content string) string {
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])
}

func (s *Store) Add(clipType ClipType, content string) (*ClipRecord, error) {
	if strings.TrimSpace(content) == "" {
		return nil, fmt.Errorf("empty content")
	}
	records, err := s.load()
	if err != nil {
		return nil, err
	}
	hash := computeHash(content)
	record := &ClipRecord{
		ID:        fmt.Sprintf("%d", len(records)+1),
		Type:      clipType,
		Content:   content,
		Hash:      hash,
		CreatedAt: time.Now(),
	}
	records = append(records, *record)
	if err := s.save(records); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *Store) Exists(content string) (bool, error) {
	records, err := s.load()
	if err != nil {
		return false, err
	}
	hash := computeHash(content)
	for _, r := range records {
		if r.Hash == hash {
			return true, nil
		}
	}
	return false, nil
}

func (s *Store) All() ([]ClipRecord, error) {
	records, err := s.load()
	if err != nil {
		return nil, err
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].CreatedAt.After(records[j].CreatedAt)
	})
	return records, nil
}

func (s *Store) GetByIndex(index int) (*ClipRecord, error) {
	records, err := s.All()
	if err != nil {
		return nil, err
	}
	if index < 1 || index > len(records) {
		return nil, fmt.Errorf("index out of range: %d (total %d)", index, len(records))
	}
	return &records[index-1], nil
}

func (s *Store) Search(keyword string) ([]ClipRecord, error) {
	records, err := s.All()
	if err != nil {
		return nil, err
	}
	if keyword == "" {
		return records, nil
	}
	kw := strings.ToLower(keyword)
	var result []ClipRecord
	for _, r := range records {
		if strings.Contains(strings.ToLower(r.Content), kw) {
			result = append(result, r)
		}
	}
	return result, nil
}

func (s *Store) Deduplicate() ([]ClipRecord, int, error) {
	records, err := s.load()
	if err != nil {
		return nil, 0, err
	}
	seen := make(map[string]bool)
	var unique []ClipRecord
	for _, r := range records {
		if !seen[r.Hash] {
			seen[r.Hash] = true
			unique = append(unique, r)
		}
	}
	removed := len(records) - len(unique)
	if removed > 0 {
		for i := range unique {
			unique[i].ID = fmt.Sprintf("%d", i+1)
		}
		if err := s.save(unique); err != nil {
			return nil, 0, err
		}
	}
	sort.Slice(unique, func(i, j int) bool {
		return unique[i].CreatedAt.After(unique[j].CreatedAt)
	})
	return unique, removed, nil
}

func (s *Store) Clear() error {
	return os.WriteFile(s.dbPath, []byte("[]"), 0644)
}

func (s *Store) DBPath() string {
	return s.dbPath
}

func (s *Store) DirPath() string {
	return s.dirPath
}
