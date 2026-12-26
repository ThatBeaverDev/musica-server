export interface Track {
	title: string;
	artist: string;

	album: string;
	albumId: string;
	albumArtist: string;
	albumArtistId: string;

	isSingle: boolean;

	modified: number;
	release?: ReturnType<typeof Date.now>;
	number?: number;
	discNumber?: number;

	id: string;
	sizeBytes: number;

	score: number;
	subset: Subset;
	duration: number;
}

export interface Album {
	title: string;
	artist: string;
	artistId: string;
	id: string;

	modified: number;
	release?: ReturnType<typeof Date.now>;
	tracks: Track[];

	score: number;

	releaseLabel: string;

	style: string;
	genre: string;

	releaseType: string;

	description: string;

	mood: string;
	theme: string;
	speed: string;
}

export interface Artist {
	name: string;
	id: string;

	albums: Album[];

	modified: number;
	score: number;

	label?: string;

	formed?: number;
	born?: number;
	died?: number;

	style?: string;
	genre?: string;
	mood?: string;

	biography?: string;

	country?: string;
	countryCode?: string;

	logo?: string;
	banner?: string;
}

export interface SearchResult {
	tracks: Track[];
	albums: Album[];
	artists: Artist[];
}

export interface Playlist {
	name: string;
	description: string;
	pictureTrackId: string;

	tracks: Track[];
	id: string;
	modified: number;
}

export type Subset =
	"standard" | "exploration" | "wildcard" | "dislike" | "other";

export interface RandomMixTrackResult {
	id: string;
	subset: Subset;
}
