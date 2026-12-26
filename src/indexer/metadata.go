package indexer

import (
	"fmt"
	"musica-server/util"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	taglib "go.senan.xyz/taglib"
)

func (s *Indexer) fileMetaData(directory string) (*Track, error) {
	relative, err := filepath.Rel(s.WorkingDirectory, directory)
	if err != nil {
		return nil, fmt.Errorf("Failed to calculate relative path of file: %w", err)
	}

	tags, err := taglib.ReadTags(directory)
	if err != nil {
		return nil, fmt.Errorf("Failed to read file tags: %w", err)
	}

	// title
	trackTitle := tags[taglib.Title]
	fileName := strings.TrimSuffix(path.Base(directory), path.Ext(directory))
	var title string

	if len(trackTitle) > 0 {
		title = trackTitle[0]
	} else {
		title = fileName
	}

	// artist
	trackArtist := tags[taglib.Artist]
	var artist string

	if len(trackArtist) > 0 {
		artist = trackArtist[0]
	} else {
		artist = "Various Artists"
	}

	id, err := s.IdentityStorage.TrackId(title, artist)
	if err != nil {
		return nil, fmt.Errorf("Failed to retrieve track ID: %w", err)
	}

	// album
	trackAlbum := tags[taglib.Album]
	var albumName string
	albumIsSingleName := false

	if len(trackAlbum) > 0 {
		albumName = trackAlbum[0]
	} else {
		albumName = title
		albumIsSingleName = true
	}

	// album artist
	trackAlbumArtist := tags[taglib.AlbumArtist]
	var albumArtist string

	if len(trackAlbumArtist) > 0 {
		albumArtist = trackAlbumArtist[0]
	} else {
		albumArtist = artist
	}

	// release
	trackReleaseStore := tags[taglib.Date]
	var releaseStore string

	if len(trackReleaseStore) > 0 {
		releaseStore = trackReleaseStore[0]
	} else {
		trackReleaseDate := tags[taglib.ReleaseDate]

		if len(trackReleaseDate) > 0 {
			releaseStore = trackReleaseDate[0]
		} else {
			releaseStore = ""
		}
	}

	var release int
	if releaseStore != "" {
		releaseTime, err := util.ParseYear(releaseStore)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse year of track: %w", err)
		}

		release = int(releaseTime.UnixMilli())
	} else {
		release = 0
	}

	// number
	trackNumber := tags[taglib.TrackNumber]
	var number int

	if len(trackNumber) > 0 {
		var n int
		_, err := fmt.Sscanf(trackNumber[0], "%d", &n)

		if err != nil {
			//return Track{}, fmt.Errorf(fmt.Sprint("Failed to retrieve track number from '", trackNumber[0], "': %w"), err)
			number = 0
		} else {
			number = n
		}
	} else {
		number = 0
	}

	stats, err := os.Stat(directory)
	if err != nil {
		return nil, err
	}
	modified := stats.ModTime().Unix()

	props, err := taglib.ReadProperties(directory)
	if err != nil {
		return nil, fmt.Errorf("Failed to read file properties: %w", err)
	}

	track := &Track{
		Title:  title,
		Artist: artist,

		Album:         albumName,
		AlbumId:       "",
		AlbumArtist:   albumArtist,
		AlbumArtistId: "",

		AlbumIsSingleName: albumIsSingleName,

		Modified: modified,
		Release:  release,
		Path:     relative,
		Duration: props.Length,

		ID:     id,
		Number: number,
		Size:   stats.Size(),
	}

	s.AddTrackToAlbumIfNotPresent(track)

	return track, nil
}

func (s *Indexer) AddTrackToAlbumIfNotPresent(track *Track) {
	s.Index.Mutex.Lock()
	defer s.Index.Mutex.Unlock()

	album := s.getOrCreateAlbumLocked(track)
	s.addTrackToAlbumLocked(album, track)
}

func (s *Indexer) getOrCreateAlbumLocked(track *Track) *Album {
	albumSpecifier := GetAlbumSpecifierDirect(track.AlbumArtist, track.Album)
	albumID := s.IdentityStorage.SpecifierToAlbumId(albumSpecifier)

	album, ok := s.Index.Albums[albumID]
	if ok {
		return album
	} else {
		album := &Album{
			Title:    track.Album,
			Artist:   track.AlbumArtist,
			ArtistId: "",

			Modified: track.Modified,
			Release:  track.Release,
			Tracks:   []*Track{},
			ID:       albumID,
		}

		// no network. If not cached, returns nil.
		extra, err := s.GetAlbumExtraMetadata(album, false)
		if err != nil {
			s.Logger.Warn("failure to retrieve artist extra metadata, bypassing:", err)
		}
		album.Extra = extra

		s.Index.Albums[albumID] = album

		artistSpecifier := GetAlbumArtistSpecifier(album)
		// insure the ID is prepared so things are consistent
		artistID := s.IdentityStorage.ASpecifierToArtistId(artistSpecifier)
		album.ArtistId = artistID

		artist, ok := s.Index.Artists[artistID]
		if ok {
			artist.Albums = append(artist.Albums, album)
		} else {
			artist := &Artist{
				Name: album.Artist,

				ID:     artistID,
				Albums: []*Album{album},
			}

			// no network. If not cached, returns nil.
			extra, err := s.GetArtistExtraMetadata(artist, false)
			if err != nil {
				s.Logger.Warn("failure to retrieve artist extra metadata, bypassing:", err)
			}
			artist.Extra = extra

			s.Index.Artists[artistID] = artist
		}

		return album
	}
}

func (s *Indexer) removeTrackFromAlbumLocked(album *Album, trackPath string) {
	if album == nil {
		return
	}

	for idx, track := range album.Tracks {
		if track.Path == trackPath {
			album.Tracks = append(album.Tracks[:idx], album.Tracks[idx+1:]...)

			var modified int64 = 0
			var release int = 0
			for _, track := range album.Tracks {
				if release == 0 && track.Release != 0 {
					release = track.Release
				}

				if track.Modified > modified {
					modified = track.Modified
				}
			}

			album.Modified = modified
			album.Release = release

			break
		}
	}

	if len(album.Tracks) == 0 {
		// delete album
		delete(s.Index.Albums, album.ID)

		artist, ok := s.Index.Artists[album.ArtistId]
		if ok {
			for idx, storedAlbum := range artist.Albums {
				if album.ID == storedAlbum.ID {
					artist.Albums = append(artist.Albums[:idx], artist.Albums[idx+1:]...)
					break
				}
			}

			if len(artist.Albums) == 0 {
				// delete artist too
				delete(s.Index.Artists, artist.ID)

			}

		}
	}
}

func (s *Indexer) addTrackToAlbumLocked(album *Album, track *Track) {
	track.AlbumId = album.ID
	track.AlbumArtistId = album.ArtistId

	// Check presence in new album
	for _, albumTrack := range album.Tracks {
		if track.Path == albumTrack.Path {
			return
		}
	}

	if album.Release == 0 && track.Release != 0 {
		album.Release = track.Release
	}

	if track.Modified > album.Modified {
		album.Modified = track.Modified
	}

	artist, ok := s.Index.Artists[album.ArtistId]
	if ok {
		if track.Modified > artist.Modified {
			artist.Modified = track.Modified
		}
	}

	album.Tracks = append(album.Tracks, track)
}

func (s *Indexer) ReassignTrackUnsafe(track *Track, oldAlbumID string) {
	// remove from old if needed
	if oldAlbumID != "" {
		if oldAlbum, exists := s.Index.Albums[oldAlbumID]; exists {
			s.removeTrackFromAlbumLocked(oldAlbum, track.Path)
		}
	}

	newAlbum := s.getOrCreateAlbumLocked(track)
	s.addTrackToAlbumLocked(newAlbum, track)
}

func (s *Indexer) ReassignTrack(track *Track, oldAlbumID string) {
	s.Index.Mutex.Lock()
	defer s.Index.Mutex.Unlock()

	s.ReassignTrack(track, oldAlbumID)
}

func SetInterval(fn func(), interval time.Duration) chan struct{} {
	done := make(chan struct{})

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fn()
			case <-done:
				return
			}
		}
	}()

	return done
}

func (s *Indexer) SetupSlowArtistExtraMetadataLoop() {
	SetInterval(func() {
		artist := s.getFirstArtistWithoutMetadata()
		if artist != nil {
			s.Logger.Debug("Loading metadata for artist '" + artist.Name + "'")

			extra, err := s.GetArtistExtraMetadata(artist, true)
			if err != nil {
				s.Logger.Warn("failure to retrieve artist extra metadata, bypassing:", err)
				return
			}

			s.mutex.Lock()
			defer s.mutex.Unlock()

			artist.Extra = extra

			stringPercent := strconv.FormatFloat(s.percentArtistsWithExtra()*100, 'g', 3, 64)
			s.Logger.Log("Fetched extra metadata for artist '" + artist.Name + "' - " + stringPercent + "% of library done")

			return
		}

		album := s.getFirstAlbumWithoutMetadata()
		if album != nil {
			s.Logger.Debug("Loading metadata for album '" + album.Title + "' by '" + album.Artist + "'")

			extra, err := s.GetAlbumExtraMetadata(album, true)
			if err != nil {
				s.Logger.Warn("failure to retrieve album extra metadata, bypassing:", err)
				return
			}

			s.mutex.Lock()
			defer s.mutex.Unlock()

			album.Extra = extra

			stringPercent := strconv.FormatFloat(s.percentAlbumsWithExtra()*100, 'g', 3, 64)
			s.Logger.Log("Fetched extra metadata for album '" + album.Title + "' by '" + album.Artist + "' - " + stringPercent + "% of library done")

			return
		}
	}, time.Second)
}
