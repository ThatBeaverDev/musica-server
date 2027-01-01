package config

import (
	"encoding/json"
	"fmt"
	ids "musica-server/src"
	"musica-server/src/logfmt"
	"os"
	"path"
)

type Config struct {
	Port int `json:"port"`

	MediaLibrary string `json:"mediaLibrary"`

	ScoresFile     string `json:"scores"`
	HistoryFile    string `json:"history"`
	LogFile        string `json:"logFile"`
	PlaylistsFile  string `json:"playlistsFile"`
	IndexFile      string `json:"indexfile"`
	CustomFontFile string `json:"customFontFile"`

	OrganiseLibrary bool `json:"organise"`
	NoWeb           bool `json:"noWeb"`

	DebugMode bool `json:"debugMode"`
}

const defaultPort = 3000
const defaultMediaLibrary = "./audio"
const defaultScoresFile = "./scores.json"
const defaultHistoryFile = "./history.json"
const defaultLogFile = "./musica-server.log"
const defaultPlaylistsFile = "./playlists.json"
const defaultIndexFile = "./index.json"

func New() (*Config, error) {
	var Cfg Config

	// Open the configuration file.
	file, err := os.Open("config.json")
	if err != nil {
		return &Config{
			Port: defaultPort,

			MediaLibrary: defaultMediaLibrary,

			ScoresFile:    defaultScoresFile,
			HistoryFile:   defaultHistoryFile,
			LogFile:       defaultLogFile,
			PlaylistsFile: defaultPlaylistsFile,
			IndexFile:     defaultIndexFile,

			OrganiseLibrary: false,
			NoWeb:           false,

			DebugMode: false,
		}, nil
	}
	defer file.Close()

	// Decode the JSON configuration into the config struct.
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&Cfg)
	if err != nil {
		return &Config{}, fmt.Errorf("Failed to open decode JSON config: %w", err)
	}

	if Cfg.MediaLibrary == "" {
		Cfg.MediaLibrary = defaultMediaLibrary
	}
	if Cfg.Port == 0 {
		Cfg.Port = defaultPort
	}
	if Cfg.ScoresFile == "" {
		Cfg.ScoresFile = defaultScoresFile
	}
	if Cfg.HistoryFile == "" {
		Cfg.HistoryFile = defaultHistoryFile
	}
	if Cfg.LogFile == "" {
		Cfg.LogFile = defaultLogFile
	}
	if Cfg.PlaylistsFile == "" {
		Cfg.PlaylistsFile = defaultPlaylistsFile
	}
	if Cfg.IndexFile == "" {
		Cfg.IndexFile = defaultIndexFile
	}
	// zero value of bool is false, therefore `organise` defaults to false, as does `DebugMode` and `noWeb`

	return &Cfg, nil
}

func (config *Config) GetCacheDirectory() (string, error) {
	musicaCacheDir := "./cache"

	libraryhash := fmt.Sprint(ids.Hash(config.MediaLibrary))

	cacheDirs := []string{
		"track-art",
		"track-extra-metadata",
		"album-art",
		"album-extra-metadata",
		"artist-art",
		"artist-extra-metadata",
	}

	libraryCache := path.Join(musicaCacheDir, libraryhash)

	deleteCache := func() {
		err := os.RemoveAll(libraryCache)
		if err != nil {
			panic(fmt.Errorf("failed to wipe library cache: %w", err))
		}
	}

	// read cache version file
	libraryVersionLog := path.Join(libraryCache, "version.txt")
	contentsBytes, err := os.ReadFile(libraryVersionLog)
	if err != nil {
		// assume broken
		fmt.Println(logfmt.FormatLog("INFO", []any{"Deleting Cache due to failed read"}))
		deleteCache()
	}
	contents := string(contentsBytes)

	if contents != "1" {
		// not our version. delete it
		fmt.Println(logfmt.FormatLog("INFO", []any{"Deleting Cache due to incorrect version"}))
		deleteCache()
	}

	for _, subfolder := range cacheDirs {
		subDir := path.Join(libraryCache, subfolder)

		err := os.MkdirAll(subDir, 0700)
		if err != nil {
			return "", fmt.Errorf("Failed to create musica library cache subdirectory '"+subDir+"': %w", err)
		}
	}

	err = os.WriteFile(libraryVersionLog, []byte("1"), 0644)
	if err != nil {
		panic(fmt.Errorf("failed to write library version file: %w", err))
	}

	return libraryCache, nil
}
