package indexer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	cache_dirs "musica-server/src/cacheDirs"
	"net/http"
	"net/url"
	"os"
)

type ExtraAlbumMetadata struct {
	Name   string `json:"strAlbum,omitempty"`
	Artist string `json:"strArtist,omitempty"`
	Label  string `json:"strLabel,omitempty"`

	Year string `json:"intYearReleased,omitempty"`

	Style string `json:"strStyle,omitempty"`
	Genre string `json:"strGenre,omitempty"`

	ReleaseFormat string `json:"strReleaseFormat,omitempty"`

	Art         string `json:"strAlbumThumb,omitempty"`
	Description string `json:"strDescription,omitempty"`

	Mood  string `json:"strMood,omitempty"`
	Theme string `json:"strTheme,omitempty"`
	Speed string `json:"strSpeed,omitempty"`
}

func (s *Indexer) percentAlbumsWithExtra() float64 {
	totalAlbums := float64(len(s.Index.Albums))

	totalWithExtra := 0.0
	for _, album := range s.Index.Albums {
		if album.Extra != nil {
			totalWithExtra += 1
		}
	}

	return totalWithExtra / totalAlbums
}

func (s *Indexer) getFirstAlbumWithoutMetadata() *Album {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, album := range s.Index.Albums {
		if album.Extra == nil {
			return album
		}
	}

	return nil
}

func requestExtraAlbumMetadata(name string, artist string) (*ExtraAlbumMetadata, error) {
	url := "https://www.theaudiodb.com/api/v1/json/123/searchalbum.php?s=" + url.QueryEscape(artist) + "&a=" + url.QueryEscape(name)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("Failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Unexpected status code: %d", resp.StatusCode)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Failed to read response body: %v", err)
	}

	type AudioDbResponse struct {
		Album []*ExtraAlbumMetadata `json:"album"`
	}

	var fullResponse AudioDbResponse
	if err := json.Unmarshal(responseBody, &fullResponse); err != nil {
		return nil, err
	}

	if len(fullResponse.Album) == 0 {
		// no data.
		return &ExtraAlbumMetadata{}, nil
	} else {
		return fullResponse.Album[0], nil
	}
}

func (s *Indexer) GetAlbumExtraMetadata(album *Album, network bool) (*ExtraAlbumMetadata, error) {
	title := album.Title

	dir := cache_dirs.AlbumExtraMetadata(s.CacheDirectory, album.ID)

	var extra *ExtraAlbumMetadata

	bytes, err := os.ReadFile(dir)
	existed := true
	if err == nil {
		// make it not nil
		extra = &ExtraAlbumMetadata{}

		if err := json.Unmarshal(bytes, extra); err != nil {
			return nil, fmt.Errorf("Failed to unmarshal JSON from file: %w", err)
		}
	} else {
		if errors.Is(err, os.ErrNotExist) {
			existed = false
			// doesn't exist, request from 'the net'

			if network == false {
				// means the loop later will load it
				return nil, nil
			}

			response, err := requestExtraAlbumMetadata(title, album.Artist)
			if err != nil {
				return nil, fmt.Errorf("failed to retrieve extra metadata from the network: %w", err)
			}

			extra = response
		} else {
			return nil, fmt.Errorf("Failed to read artist extra metadata file: %w", err)
		}
	}

	if !existed {
		jsonData, err := json.Marshal(extra)

		if err != nil {
			s.Logger.Error("Error marshaling JSON:", err)
		}

		err = os.WriteFile(dir, jsonData, 0644)
	}

	return extra, nil
}
