package image

import (
	"fmt"
	"internal-image-generator/internal/config"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	StoragePath string
}

func (storage *LocalStorage) Persist(data []byte, filename string) error {
	fullPath := filepath.Join(storage.StoragePath, filename)
	writeErr := os.WriteFile(fullPath, data, 0644)
	if writeErr != nil {
		return fmt.Errorf("failed to save file %s: %w", filename, writeErr)
	}
	return nil
}

func (storage *LocalStorage) GenerateURL(filename string) string {
	serverConfig := config.GetServer()
	return fmt.Sprintf("http://%s:%s/images/%s",
		serverConfig.Host,
		serverConfig.Port,
		filename)
}

func (storage *LocalStorage) Init() error {
	createErr := os.MkdirAll(storage.StoragePath, 0755)
	if createErr != nil {
		return fmt.Errorf("failed to create directory %s: %w",
			storage.StoragePath, createErr)
	}
	return nil
}
