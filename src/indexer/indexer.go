package indexer

import (
	"errors"
	"fmt"
	"mime"
	identityStorage "musica-server/src"
	"musica-server/src/config"
	"musica-server/src/logging"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type LibraryIndex struct {
	Root    string             `json:"-"`
	Tracks  map[string]*Track  `json:"tracks"`
	Albums  map[string]*Album  `json:"albums"`
	Artists map[string]*Artist `json:"artists"`

	HasDuplicates bool        `json:"-"`
	Duplicates    [][2]*Track `json:"-"`

	Mutex sync.RWMutex `json:"-"`

	logger *logging.Logger
	config *config.Config
}

type Indexer struct {
	Index *LibraryIndex

	trackToPictureStoreMap map[string]string // ID to MIME
	mutex                  sync.RWMutex

	WorkingDirectory string
	CacheDirectory   string

	IdentityStorage *identityStorage.IdentityStorage
	Config          *config.Config
	Logger          *logging.Logger
}

func New(directory string, idStorage *identityStorage.IdentityStorage, config *config.Config, logger *logging.Logger) (*Indexer, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return &Indexer{}, fmt.Errorf("Failed to retrieve working directory: %w", err)
	}

	libraryCache, err := config.GetCacheDirectory()
	if err != nil {
		return nil, fmt.Errorf("failed to get cache directory: %w", err)
	}

	library, err := readIndex(logger, config)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate library: %w", err)
	}
	library.Root = directory

	indexer := Indexer{
		Index: library,

		trackToPictureStoreMap: make(map[string]string), // ID to MIME

		WorkingDirectory: workingDirectory,
		CacheDirectory:   libraryCache,

		IdentityStorage: idStorage,
		Config:          config,
		Logger:          logger,
	}

	ignores := make(map[string]int64)
	for _, track := range library.Tracks {
		absolutePath, err := filepath.Abs(track.Path)
		if err != nil {
			panic(errors.New("failed to convert index path to absolute (" + track.Path + ")"))
		}

		ignores[absolutePath] = track.ModifiedUnix
	}

	waitGroup := sync.WaitGroup{}
	err = indexer.walk(indexer.Index.Root, &waitGroup, ignores)
	if err != nil {
		return &Indexer{}, fmt.Errorf("Failed to walk IndexRoot: %w", err)
	}
	waitGroup.Wait()

	indexer.cleanupAlbums()
	indexer.cleanupArtists()

	waitGroup = sync.WaitGroup{}
	for _, album := range library.Albums {
		waitGroup.Go(func() {
			// no network. If not cached, returns nil.
			extra, err := indexer.GetAlbumExtraMetadata(album, false)
			if err != nil {
				indexer.Logger.Warn("failure to retrieve artist extra metadata, bypassing:", err)
			}
			album.Extra = extra
		})
	}
	for _, artist := range library.Artists {
		waitGroup.Go(func() {
			// no network. If not cached, returns nil.
			extra, err := indexer.GetArtistExtraMetadata(artist, false)
			if err != nil {
				indexer.Logger.Warn("failure to retrieve artist extra metadata, bypassing:", err)
			}
			artist.Extra = extra
		})
	}
	waitGroup.Wait()

	indexer.SetupSlowArtistExtraMetadataLoop()

	go library.store()

	return &indexer, nil
}

func (s *Indexer) indexTrack(directory string) error {
	filename := filepath.Base(directory)
	ext := filepath.Ext(directory)
	filenameNoExt := filename[:len(filename)-len(ext)]

	ext2 := filepath.Ext(filenameNoExt)

	if ext2 == ".bak" {
		// ignore backup files
		return nil
	}

	track, err := s.fileMetaData(directory)
	if err != nil {
		return fmt.Errorf("Failed to retrieve File Metadata: %w", err)
	}

	// lock mutex
	s.Index.Mutex.Lock()
	defer s.Index.Mutex.Unlock()

	if pre_existing, ok := s.Index.Tracks[track.ID]; ok {
		// already exists
		s.Index.HasDuplicates = true
		s.Index.Duplicates = append(s.Index.Duplicates, [2]*Track{pre_existing, track})
		return errors.New("Two tracks of the same ID are present (both are titled '" + track.Title + "' by '" + track.Artist + "'), files are '" + directory + "' and '" + pre_existing.Path + "'")
	}

	// write data
	s.Index.Tracks[track.ID] = track
	s.Logger.Debug("Indexed file at", track.Path, "ID", track.ID)

	return nil
}

func (s *Indexer) walk(dir string, waitGroup *sync.WaitGroup, files map[string]int64) error {
	contents, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("Failed to list directory '"+dir+"': %w", err)
	}

	sort.Slice(contents, func(i, j int) bool {
		return contents[i].Name() < contents[j].Name()
	})

	for _, child := range contents {
		directory := path.Join(dir, child.Name())
		stats, err := os.Stat(directory)
		if err != nil {
			return fmt.Errorf("failed to stat child file '"+directory+"': %w", err)
		}

		if time, ok := files[directory]; ok && time == stats.ModTime().Unix() {
			// ignore, we've already indexed this in it's current state
			break
		}

		if child.IsDir() {
			err := s.walk(directory, waitGroup, files)

			if err != nil {
				return err
			}
		} else {
			mimeType := mime.TypeByExtension(path.Ext(directory))
			mimePreSlash := strings.Split(mimeType, "/")[0]
			if mimePreSlash != "audio" {
				continue
			}

			waitGroup.Add(1)

			go func(path string) {
				defer waitGroup.Done()

				err := s.indexTrack(path)

				if err != nil {
					s.Logger.Error(fmt.Errorf("Failed to index track: %w", err))
				}
			}(directory)

		}
	}

	return nil
}
