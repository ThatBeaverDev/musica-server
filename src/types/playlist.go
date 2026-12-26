package webTypes

import (
	"musica-server/src/history"
	"musica-server/src/indexer"
	"musica-server/src/playlists"
	"sort"
)

type WebExportedPlaylist struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	PictureTrackId string `json:"pictureTrackId"`

	Tracks   []*WebExportedTrack `json:"tracks"`
	Id       string              `json:"id"`
	Modified int64               `json:"modified"`
}

func PlaylistToWeb(playlist *playlists.Playlist, indexer *indexer.Indexer, historyManager *history.HistoryManager) *WebExportedPlaylist {
	var tracks []*WebExportedTrack
	indexer.Index.Mutex.RLock()
	defer indexer.Index.Mutex.RUnlock()
	for _, trackID := range playlist.TrackIds {
		track, ok := indexer.Index.Tracks[trackID]
		if !ok {
			// we'll just log a warning
			indexer.Logger.Warn("Track by ID '" + trackID + "', which is member of playlist by ID '" + playlist.ID + "' does not exist and will be excluded from web serving.")
		} else {
			webExported := TrackToWeb(track, historyManager)
			tracks = append(tracks, webExported)
		}
	}

	exported := &WebExportedPlaylist{
		Name:           playlist.Name,
		Description:    playlist.Description,
		PictureTrackId: playlist.PictureTrackId,

		Tracks:   tracks,
		Id:       playlist.ID,
		Modified: playlist.Modified,
	}

	sort.Slice(exported.Tracks, func(i, j int) bool {
		return exported.Tracks[i].Title < exported.Tracks[j].Title
	})

	return exported
}
