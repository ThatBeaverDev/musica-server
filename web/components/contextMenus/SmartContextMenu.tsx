import { Album, Artist, Playlist, Track } from "../../musica";
import { player } from "../../Player";
import AlbumContextMenu from "./AlbumContextMenu";
import ArtistContextMenu from "./ArtistContextMenu";
import { contextMenuHelper } from "./ContextMenu";
import PlaylistContextMenu from "./PlaylistContextMenu";
import TrackContextMenu from "./TrackContextMenu";

export type SmartContextMenu =
	| {
			type: "tracks";
			tracks: Track[];
			allowPlay?: true;
			trackList: Track[];
			index: number;
	  }
	| { type: "tracks"; tracks: Track[]; allowPlay: false }
	| { type: "album"; album: Album }
	| { type: "artist"; artist: Artist }
	| { type: "playlist"; playlist: Playlist };

export function smartContextMenuHelper() {
	return contextMenuHelper<SmartContextMenu>();
}

export default function SmartContextMenu({
	x,
	y,
	menu
}: {
	x: number;
	y: number;
	menu: SmartContextMenu;
}) {
	switch (menu.type) {
		case "tracks":
			return (
				<TrackContextMenu
					x={x}
					y={y}
					tracks={menu.tracks}
					allowPlay={menu.allowPlay}
					onPlay={() => {
						if (menu.type != "tracks" || !menu.allowPlay) return;

						const { index, tracks } = menu;

						player.setQueue(
							menu.trackList.slice(0, index - 1),
							tracks[0],
							[
								...tracks.slice(1),
								...menu.trackList.slice(index + 1)
							]
						);
						player.resume();
					}}
				/>
			);
		case "album":
			return <AlbumContextMenu x={x} y={y} album={menu.album} />;
		case "artist":
			return <ArtistContextMenu x={x} y={y} artist={menu.artist} />;
		case "playlist":
			return <PlaylistContextMenu x={x} y={y} playlist={menu.playlist} />;
	}
}
