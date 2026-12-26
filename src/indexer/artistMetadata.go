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

func (s *Indexer) percentArtistsWithExtra() float64 {
	totalArtists := float64(len(s.Index.Artists))

	totalWithExtra := 0.0
	for _, artist := range s.Index.Artists {
		if artist.Extra != nil {
			totalWithExtra += 1
		}
	}

	return totalWithExtra / totalArtists
}

type ExtraArtistMetadata struct {
	Name string `json:"strArtist,omitempty"`

	Label string `json:"label,omitempty"`

	Formed string `json:"intFormedYear,omitempty"`
	Born   string `json:"intBornYear,omitempty"`
	Died   string `json:"intDiedYear,omitempty"`

	Style string `json:"strStyle,omitempty"`
	Genre string `json:"strGenre,omitempty"`
	Mood  string `json:"strMood,omitempty"`

	Biography string `json:"strBiography,omitempty"`

	Country     string `json:"strCountry,omitempty"`
	CountryCode string `json:"strCountryCode,omitempty"`

	Thumbnail string `json:"strArtistThumb,omitempty"`
	Logo      string `json:"strArtistLogo,omitempty"`
	Banner    string `json:"strArtistBanner,omitempty"`
}

func (s *Indexer) getFirstArtistWithoutMetadata() *Artist {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, artist := range s.Index.Artists {
		if artist.Extra == nil {
			return artist
		}
	}

	return nil
}

func requestExtraArtistMetadata(name string) (*ExtraArtistMetadata, error) {
	Url := "https://www.theaudiodb.com/api/v1/json/123/search.php?s=" + url.QueryEscape(name)

	resp, err := http.Get(Url)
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
		Artists []*ExtraArtistMetadata `json:"artists"`
	}

	var fullResponse AudioDbResponse
	if err := json.Unmarshal(responseBody, &fullResponse); err != nil {
		return nil, err
	}

	if len(fullResponse.Artists) == 0 {
		// no data.
		return &ExtraArtistMetadata{}, nil
	} else {
		return fullResponse.Artists[0], nil
	}
}

func (s *Indexer) GetArtistExtraMetadata(artist *Artist, network bool) (*ExtraArtistMetadata, error) {
	name := artist.Name

	dir := cache_dirs.ArtistExtraMetadata(s.CacheDirectory, artist.ID)

	var extra *ExtraArtistMetadata

	bytes, err := os.ReadFile(dir)
	existed := true
	if err == nil {
		// make it not nil
		extra = &ExtraArtistMetadata{}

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

			response, err := requestExtraArtistMetadata(name)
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
