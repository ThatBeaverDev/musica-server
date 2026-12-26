package webTypes

import (
	"musica-server/src/history"
	"musica-server/src/indexer"
	"sort"
)

type WebExportedAlbum struct {
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	ArtistId string `json:"artistId"`
	ID       string `json:"id"`

	Modified int64               `json:"modified"`
	Release  int                 `json:"release"`
	Tracks   []*WebExportedTrack `json:"tracks"`

	Score float64 `json:"score"`

	Label string `json:"releaseLabel,omitempty"`

	Style string `json:"style,omitempty"`
	Genre string `json:"genre,omitempty"`

	ReleaseType string `json:"releaseType,omitempty"`

	Description string `json:"description,omitempty"`

	Mood  string `json:"mood,omitempty"`
	Theme string `json:"theme,omitempty"`
	Speed string `json:"speed,omitempty"`
}

func AlbumToWeb(album *indexer.Album, historyManager *history.HistoryManager) *WebExportedAlbum {
	totalTrackScore := 0.0

	var tracks []*WebExportedTrack
	for _, track := range album.Tracks {
		webExported := TrackToWeb(track, historyManager)
		tracks = append(tracks, webExported)

		totalTrackScore += webExported.Score
	}

	totalTracks := float64(len(album.Tracks))
	albumScore := totalTrackScore / totalTracks

	var label string

	var style string
	var genre string

	var releaseType string

	var description string

	var mood string
	var theme string
	var speed string

	if album.Extra != nil {
		label = album.Extra.Label

		style = album.Extra.Style
		genre = album.Extra.Genre

		releaseType = album.Extra.ReleaseFormat

		description = album.Extra.Description

		mood = album.Extra.Mood
		theme = album.Extra.Theme
		speed = album.Extra.Speed
	}

	exported := &WebExportedAlbum{
		Title:    album.Title,
		Artist:   album.Artist,
		ArtistId: album.ArtistId,
		ID:       album.ID,

		Modified: album.Modified,
		Release:  album.Release,
		Tracks:   tracks,

		Score: albumScore,

		Label: label,

		Style: style,
		Genre: genre,

		ReleaseType: releaseType,

		Description: description,

		Mood:  mood,
		Theme: theme,
		Speed: speed,
	}

	sort.Slice(exported.Tracks, func(i, j int) bool {
		return exported.Tracks[i].Title < exported.Tracks[j].Title
	})
	sort.Slice(exported.Tracks, func(i, j int) bool {
		return exported.Tracks[i].Number < exported.Tracks[j].Number
	})

	return exported
}
