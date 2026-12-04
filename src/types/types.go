package webTypes

import (
	"musica-server/src/indexer"
	"musica-server/src/playlists"
	"musica-server/src/scores"
	"sort"
	"strconv"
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

func TrackToWeb(track *indexer.Track, scoresManager *scores.ScoreManager) *WebExportedTrack {
	score := scoresManager.TrackScore(track.ID)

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

type WebExportedAlbum struct {
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	ArtistId string `json:"artistId"`
	ID       string `json:"id"`

	Modified int64               `json:"modified"`
	Release  int                 `json:"release"`
	Tracks   []*WebExportedTrack `json:"tracks"`

	Score float64 `json:"score"`
}

func AlbumToWeb(album *indexer.Album, scoresManager *scores.ScoreManager) *WebExportedAlbum {
	totalTrackScore := 0.0

	var tracks []*WebExportedTrack
	for _, track := range album.Tracks {
		webExported := TrackToWeb(track, scoresManager)
		tracks = append(tracks, webExported)

		totalTrackScore += webExported.Score
	}

	totalTracks := float64(len(album.Tracks))
	albumScore := totalTrackScore / totalTracks

	exported := &WebExportedAlbum{
		Title:    album.Title,
		Artist:   album.Artist,
		ArtistId: album.ArtistId,
		ID:       album.ID,

		Modified: album.Modified,
		Release:  album.Release,
		Tracks:   tracks,

		Score: albumScore,
	}

	sort.Slice(exported.Tracks, func(i, j int) bool {
		return exported.Tracks[i].Title < exported.Tracks[j].Title
	})
	sort.Slice(exported.Tracks, func(i, j int) bool {
		return exported.Tracks[i].Number < exported.Tracks[j].Number
	})

	return exported
}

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

func ArtistToWeb(artist *indexer.Artist, scoresManager *scores.ScoreManager) *WebExportedArtist {
	totalTrackScore := 0.0
	totalTracks := 0

	var albums []*WebExportedAlbum
	for _, album := range artist.Albums {
		webExported := AlbumToWeb(album, scoresManager)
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

type WebExportedPlaylist struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	PictureTrackId string `json:"pictureTrackId"`

	Tracks   []*WebExportedTrack `json:"tracks"`
	Id       string              `json:"id"`
	Modified int64               `json:"modified"`
}

func PlaylistToWeb(playlist *playlists.Playlist, indexer *indexer.Indexer, scoresManager *scores.ScoreManager) *WebExportedPlaylist {
	var tracks []*WebExportedTrack
	indexer.Index.Mutex.RLock()
	defer indexer.Index.Mutex.RUnlock()
	for _, trackID := range playlist.TrackIds {
		track, ok := indexer.Index.Tracks[trackID]
		if !ok {
			// we'll just log a warning
			indexer.Logger.Warn("Track by ID '" + trackID + "', which is member of playlist by ID '" + playlist.ID + "' does not exist and will be excluded from web serving.")
		} else {
			webExported := TrackToWeb(track, scoresManager)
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
