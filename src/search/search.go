package indexer

import (
	"musica-server/src/history"
	"musica-server/src/indexer"
	"musica-server/src/playlists"
	"musica-server/src/scores"
	webTypes "musica-server/src/types"
	"sort"
	"strings"

	"github.com/lithammer/fuzzysearch/fuzzy"
)

type SearchManager struct {
	playlists *playlists.PlaylistManager
	indexer   *indexer.Indexer
	scores    *scores.ScoreManager
	history   *history.HistoryManager
}

type SearchResult struct {
	Tracks    []*webTypes.WebExportedTrack    `json:"tracks"`
	Albums    []*webTypes.WebExportedAlbum    `json:"albums"`
	Artists   []*webTypes.WebExportedArtist   `json:"artists"`
	Playlists []*webTypes.WebExportedPlaylist `json:"playlists"`
}

type rankedTrack struct {
	Track *webTypes.WebExportedTrack
	Rank  int
}

type rankedAlbum struct {
	Album *webTypes.WebExportedAlbum
	Rank  int
}

type rankedArtist struct {
	Artist *webTypes.WebExportedArtist
	Rank   int
}

type rankedPlaylist struct {
	Playlist *webTypes.WebExportedPlaylist
	Rank     int
}

func NewSearcher(indexer *indexer.Indexer, scores *scores.ScoreManager, history *history.HistoryManager, playlists *playlists.PlaylistManager) *SearchManager {
	return &SearchManager{
		indexer:   indexer,
		scores:    scores,
		history:   history,
		playlists: playlists,
	}
}

func scoreTrack(query string, t *indexer.Track) int {
	best := -1

	fields := []struct {
		value  string
		weight int
	}{
		{t.Title, 0},
		{t.Artist, 100},
		{t.Album, 200},
		{t.AlbumArtist, 300},
	}

	for _, field := range fields {
		if field.value == "" {
			continue
		}

		rank := fuzzy.RankMatchNormalizedFold(query, field.value)
		if rank == -1 {
			continue
		}

		rank += field.weight

		if best == -1 || rank < best {
			best = rank
		}
	}

	return best
}

func scoreAlbum(query string, a *indexer.Album) int {
	best := -1

	type Field struct {
		value  string
		weight int
	}

	fields := []Field{
		{a.Title, 0},
		{a.Artist, 100},
	}

	// insure album for a track shows up
	for _, track := range a.Tracks {
		fields = append(fields, Field{value: track.Title, weight: 20})
	}

	for _, field := range fields {
		if field.value == "" {
			continue
		}

		rank := fuzzy.RankMatchNormalizedFold(query, field.value)
		if rank == -1 {
			continue
		}

		rank += field.weight

		if best == -1 || rank < best {
			best = rank
		}
	}

	return best
}

func scoreArtist(query string, a *indexer.Artist) int {
	best := -1

	type Field struct {
		value  string
		weight int
	}

	fields := []Field{
		{a.Name, 100},
	}

	// insure artist for an album shows up
	for _, album := range a.Albums {
		fields = append(fields, Field{value: album.Title, weight: 20})
	}

	for _, field := range fields {
		if field.value == "" {
			continue
		}

		rank := fuzzy.RankMatchNormalizedFold(query, field.value)
		if rank == -1 {
			continue
		}

		rank += field.weight

		if best == -1 || rank < best {
			best = rank
		}
	}

	return best
}

func scorePlaylist(query string, p *playlists.Playlist) int {
	best := -1

	type Field struct {
		value  string
		weight int
	}

	fields := []Field{
		{p.Name, 0},
	}

	for _, field := range fields {
		if field.value == "" {
			continue
		}

		rank := fuzzy.RankMatchNormalizedFold(query, field.value)
		if rank == -1 {
			continue
		}

		rank += field.weight

		if best == -1 || rank < best {
			best = rank
		}
	}

	return best
}

const maxQueryLen = 256

func (s *SearchManager) Query(query string) SearchResult {
	query = strings.TrimSpace(query)
	if query == "" {
		return SearchResult{}
	}
	if len(query) > maxQueryLen {
		query = query[:maxQueryLen]
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return SearchResult{}
	}

	s.indexer.Index.Mutex.RLock()
	defer s.indexer.Index.Mutex.RUnlock()

	var rankedTracks []rankedTrack
	var rankedAlbums []rankedAlbum
	var rankedArtists []rankedArtist
	var rankedPlaylists []rankedPlaylist

	for _, track := range s.indexer.Index.Tracks {
		if rank := scoreTrack(query, track); rank != -1 {
			rankedTracks = append(rankedTracks, rankedTrack{
				Track: webTypes.TrackToWeb(track, s.history),
				Rank:  rank,
			})
		}
	}

	for _, album := range s.indexer.Index.Albums {
		if rank := scoreAlbum(query, album); rank != -1 {
			rankedAlbums = append(rankedAlbums, rankedAlbum{
				Album: webTypes.AlbumToWeb(album, s.history),
				Rank:  rank,
			})
		}
	}

	for _, artist := range s.indexer.Index.Artists {
		if rank := scoreArtist(query, artist); rank != -1 {
			rankedArtists = append(rankedArtists, rankedArtist{
				Artist: webTypes.ArtistToWeb(artist, s.history),
				Rank:   rank,
			})
		}
	}

	playlistIds := s.playlists.PlaylistIds()

	for _, id := range playlistIds {
		playlist, err := s.playlists.PlaylistById(id)
		if err != nil {
			continue
		}

		if rank := scorePlaylist(query, playlist); rank != -1 {
			rankedPlaylists = append(rankedPlaylists, rankedPlaylist{
				Playlist: webTypes.PlaylistToWeb(playlist, s.indexer, s.history),
				Rank:     rank,
			})
		}
	}

	sort.Slice(rankedTracks, func(i, j int) bool {
		return rankedTracks[i].Track.Score > rankedTracks[j].Track.Score
	})
	sort.Slice(rankedTracks, func(i, j int) bool {
		return rankedTracks[i].Rank < rankedTracks[j].Rank
	})

	sort.Slice(rankedAlbums, func(i, j int) bool {
		return rankedAlbums[i].Album.Score > rankedAlbums[j].Album.Score
	})
	sort.Slice(rankedAlbums, func(i, j int) bool {
		return rankedAlbums[i].Rank < rankedAlbums[j].Rank
	})

	sort.Slice(rankedArtists, func(i, j int) bool {
		return rankedArtists[i].Artist.Score > rankedArtists[j].Artist.Score
	})
	sort.Slice(rankedArtists, func(i, j int) bool {
		return rankedArtists[i].Rank < rankedArtists[j].Rank
	})

	sort.Slice(rankedPlaylists, func(i, j int) bool {
		return rankedPlaylists[i].Playlist.Name < rankedPlaylists[j].Playlist.Name
	})
	sort.Slice(rankedPlaylists, func(i, j int) bool {
		return rankedPlaylists[i].Rank < rankedPlaylists[j].Rank
	})

	result := SearchResult{
		Tracks:    make([]*webTypes.WebExportedTrack, len(rankedTracks)),
		Albums:    make([]*webTypes.WebExportedAlbum, len(rankedAlbums)),
		Artists:   make([]*webTypes.WebExportedArtist, len(rankedArtists)),
		Playlists: make([]*webTypes.WebExportedPlaylist, len(rankedPlaylists)),
	}

	for i, track := range rankedTracks {
		result.Tracks[i] = track.Track
	}

	for i, album := range rankedAlbums {
		result.Albums[i] = album.Album
	}

	for i, artist := range rankedArtists {
		result.Artists[i] = artist.Artist
	}

	for i, playlist := range rankedPlaylists {
		result.Playlists[i] = playlist.Playlist
	}

	return result
}
