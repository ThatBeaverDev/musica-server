//import { useNavigate } from "react-router-dom";
import { Artist } from "../../musica";
import ContextMenu from "./ContextMenu";
import { player } from "../../Player";
import { Play, Shuffle } from "lucide-react";

export default function ArtistContextMenu({
	x,
	y,

	artist
}: {
	x: number;
	y: number;

	artist: Artist;
}) {
	//const navigation = useNavigate();

	const playArtist = (artist: Artist, shuffle: boolean = false) => {
		if (!artist.albums?.length) return;

		const tracks = artist.albums.map((album) => album.tracks).flat();

		function randomIndex(): number {
			const random = Math.random() * tracks.length;
			const index = Math.floor(random) - 1;

			return index;
		}

		const start = shuffle ? randomIndex() : 0;

		player.setQueue(
			tracks.slice(0, start - 1),
			tracks[start],
			tracks.slice(start + 1),
			shuffle
		);
		player.resume();
	};
	const onPlay = (shuffle: boolean) => playArtist(artist, shuffle);

	const items = [
		{
			label: "Play",
			icon: <Play width={14} height={14} />,
			action: () => onPlay(false)
		},
		{
			label: "Shuffle",
			icon: <Shuffle width={14} height={14} />,
			action: () => onPlay(true)
		}
	];

	return (
		<ContextMenu
			x={x}
			y={y}

			title={artist.name}
			items={items}
		></ContextMenu>
	);
}
