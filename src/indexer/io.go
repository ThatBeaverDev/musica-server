package indexer

import (
	"encoding/json"
	"errors"
	"fmt"
	"musica-server/src/config"
	safeFS "musica-server/src/fs"
	"musica-server/src/logging"
	"os"
	"sync"
)

type indexStorageV1 struct {
	Version int           `json:"version"`
	Library *LibraryIndex `json:"library"`
}

// load v1 data
func parseV1(jsonData []byte) (*LibraryIndex, error) {
	var payload indexStorageV1
	if err := json.Unmarshal(jsonData, &payload); err != nil {
		return nil, err
	}

	if payload.Version != 1 {
		return nil, errors.New("not version 1 storage format")
	}

	return payload.Library, nil
}

// load data from appropriate version
func readIndex(logger *logging.Logger, config *config.Config) (*LibraryIndex, error) {
	jsonData, err := os.ReadFile(config.IndexFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Doesn't exist, return a fresh map
			logger.Log("Creating blank index store.")
			return &LibraryIndex{
				Tracks:  make(map[string]*Track),
				Albums:  make(map[string]*Album),
				Artists: make(map[string]*Artist),

				HasDuplicates: false,

				Mutex: sync.RWMutex{},

				config: config,
				logger: logger,
			}, nil
		}
		return nil, fmt.Errorf("failed to read index file: %w", err)
	}

	// try V1

	if library, err := parseV1(jsonData); err == nil {
		library.config = config
		library.logger = logger

		return library, nil
	}

	return nil, errors.New("No version matched contents")
}

func (library *LibraryIndex) store() {
	library.Mutex.RLock()
	defer library.Mutex.RUnlock()

	library.storeUnsafe()
}

func (library *LibraryIndex) storeUnsafe() {
	storageData := indexStorageV1{Version: 1, Library: library}
	jsonData, err := json.Marshal(storageData)

	if err != nil {
		library.logger.Error("Error marshaling JSON:", err)
		return
	}

	indexFile := library.config.IndexFile
	err = safeFS.SafeWriteFile(indexFile, jsonData)
	if err != nil {
		library.logger.Error(fmt.Errorf("failed to write to "+indexFile+": %w", err))
	}

	library.logger.Log("Successfully saved to " + indexFile + ".")
}
