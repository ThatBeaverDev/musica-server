package cache_dirs

import (
	"fmt"
	"path"
)

func TrackArt(cacheDirectory string, trackID string) string {
	return path.Join(
		cacheDirectory,
		"track-art",
		fmt.Sprint(trackID, ".jpg"),
	)
}

func ArtistArt(cacheDirectory string, artistID string) string {
	return path.Join(
		cacheDirectory,
		"artist-art",
		fmt.Sprint(artistID, ".jpg"),
	)
}

func ArtistExtraMetadata(cacheDirectory string, artistID string) string {
	return path.Join(
		cacheDirectory,
		"artist-extra-metadata",
		fmt.Sprint(artistID, ".json"),
	)
}
