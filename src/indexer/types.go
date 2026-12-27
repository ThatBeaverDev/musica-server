package indexer

import (
	"time"
)

type Track struct {
	Title  string
	Artist string

	Album         string
	AlbumId       string
	AlbumArtist   string
	AlbumArtistId string

	AlbumIsSingleName bool

	ModifiedUnix int64
	Release      int
	Number       int
	Duration     time.Duration

	Path string
	ID   string
	Size int64
}

type Album struct {
	Title    string
	Artist   string
	ArtistId string
	ID       string

	Modified int64
	Release  int
	Tracks   []*Track

	Extra *ExtraAlbumMetadata `json:"-"` // don't store on disk. Can be retrieved later.
}

type Artist struct {
	Name string
	ID   string

	Albums []*Album

	Modified int64

	Extra *ExtraArtistMetadata `json:"-"` // don't store on disk. Can be retrieved later.
}
