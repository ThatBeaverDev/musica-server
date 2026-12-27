package indexer

import "fmt"

func GetTrackAlbumSpecifier(track Track) string {
	return fmt.Sprint(track.AlbumArtist, ":", track.Album)
}

func GetAlbumSpecifierDirect(albumArtist string, album string) string {
	return fmt.Sprint(albumArtist, ":", album)
}

func GetAlbumArtistSpecifier(album *Album) string {
	return fmt.Sprint(album.Artist)
}
