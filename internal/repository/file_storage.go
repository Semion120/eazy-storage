package repository

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/eazy-storage/internal/domain"
)

type FileRepository struct {
	StorageDir string
}

func NewFileRepository(dir string) *FileRepository {
	os.MkdirAll(dir, 0755)
	return &FileRepository{StorageDir: dir}
}

func (r *FileRepository) SaveFile(name string, content []byte) error {
	return os.WriteFile(filepath.Join(r.StorageDir, name), content, 0644)
}

func (r *FileRepository) SaveMetadata(meta domain.Metadata) error {
	data, _ := json.Marshal(meta)
	return os.WriteFile(filepath.Join(r.StorageDir, meta.ID+".json"), data, 0644)
}

func (r *FileRepository) GetMetadata(id string) (*domain.Metadata, error) {
	data, err := os.ReadFile(filepath.Join(r.StorageDir, id+".json"))
	if err != nil {
		return nil, err
	}
	var meta domain.Metadata
	json.Unmarshal(data, &meta)
	return &meta, nil
}

func (r *FileRepository) Delete(id string, ext string) {
	os.Remove(filepath.Join(r.StorageDir, id+ext))
	os.Remove(filepath.Join(r.StorageDir, id+".json"))
}
