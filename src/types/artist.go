package webTypes

import (
	"musica-server/src/history"
	"musica-server/src/indexer"
	"sort"
	"strconv"
)

type WebExportedArtist struct {
	Name string `json:"name"`
	ID   string `json:"id"`

	Albums []*WebExportedAlbum `json:"albums"`

	Modified int64   `json:"modified"`
	Score    float64 `json:"score"`

	Label string `json:"label,omitempty"`

	Formed int `json:"formed,omitempty"`
	Born   int `json:"born,omitempty"`
	Died   int `json:"died,omitempty"`

	Style string `json:"style,omitempty"`
	Genre string `json:"genre,omitempty"`
	Mood  string `json:"mood,omitempty"`

	Biography string `json:"biography,omitempty"`

	Country     string `json:"country,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`

	Thumbnail string `json:"-"`
	Logo      string `json:"logo,omitempty"`
	Banner    string `json:"banner,omitempty"`
}

func ArtistToWeb(artist *indexer.Artist, historyManager *history.HistoryManager) *WebExportedArtist {
	totalTrackScore := 0.0
	totalTracks := 0

	var albums []*WebExportedAlbum
	for _, album := range artist.Albums {
		webExported := AlbumToWeb(album, historyManager)
		albums = append(albums, webExported)

		albumTracks := len(webExported.Tracks)

		// calculate total score of all tracks
		totalTrackScore += webExported.Score * float64(albumTracks)
		totalTracks += albumTracks
	}

	artistScore := totalTrackScore / float64(totalTracks)

	var err error = nil

	var label string

	var formed int
	var born int
	var died int

	var style string
	var genre string
	var mood string

	var biography string

	var country string
	var countryCode string

	var thumbnail string
	var logo string
	var banner string

	if artist.Extra != nil {
		label = artist.Extra.Label

		formed, err = strconv.Atoi(artist.Extra.Formed)
		if err != nil {
		} // it's fine, just use zero-value
		born, err = strconv.Atoi(artist.Extra.Born)
		if err != nil {
		} // it's fine, just use zero-value
		died, err = strconv.Atoi(artist.Extra.Died)
		if err != nil {
		} // it's fine, just use zero-value

		style = artist.Extra.Style
		genre = artist.Extra.Genre
		mood = artist.Extra.Mood

		biography = artist.Extra.Biography

		country = artist.Extra.Country
		countryCode = artist.Extra.CountryCode

		thumbnail = artist.Extra.Thumbnail
		logo = artist.Extra.Logo
		banner = artist.Extra.Banner
	}

	exported := &WebExportedArtist{
		Name: artist.Name,
		ID:   artist.ID,

		Albums: albums,

		Modified: artist.Modified,
		Score:    artistScore,

		Label: label,

		Formed: formed,
		Born:   born,
		Died:   died,

		Style: style,
		Genre: genre,
		Mood:  mood,

		Biography: biography,

		Country:     country,
		CountryCode: countryCode,

		Thumbnail: thumbnail,
		Logo:      logo,
		Banner:    banner,
	}

	sort.Slice(exported.Albums, func(i, j int) bool {
		return exported.Albums[i].Title < exported.Albums[j].Title
	})

	return exported
}
