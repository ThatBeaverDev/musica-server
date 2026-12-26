package webTypes

import (
	"musica-server/src/history"
	"musica-server/src/indexer"
	"musica-server/src/scores"
)

type WebExportedTrack struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`

	Album         string `json:"album"`
	AlbumId       string `json:"albumId"`
	AlbumArtist   string `json:"albumArtist"`
	AlbumArtistId string `json:"albumArtistId"`

	IsSingle bool `json:"isSingle"`

	Modified int64 `json:"modified"`
	Release  int   `json:"release"`
	Number   int   `json:"number"`

	ID   string `json:"id"`
	Size int64  `json:"sizeBytes"`

	Score    float64       `json:"score"`
	Subset   scores.Subset `json:"subset"`
	Duration float64       `json:"duration"`
}

func TrackToWeb(track *indexer.Track, historyManager *history.HistoryManager) *WebExportedTrack {
	score := historyManager.CalculateTrackScore(track.ID)

	return &WebExportedTrack{
		Title:  track.Title,
		Artist: track.Artist,

		Album:         track.Album,
		AlbumId:       track.AlbumId,
		AlbumArtist:   track.AlbumArtist,
		AlbumArtistId: track.AlbumArtistId,

		IsSingle: track.AlbumIsSingleName,

		Modified: track.Modified,
		Release:  track.Release,
		Number:   track.Number,

		ID:   track.ID,
		Size: track.Size,

		Score:    score,
		Subset:   scores.GetScoreSubset(score),
		Duration: track.Duration.Seconds(),
	}
}
