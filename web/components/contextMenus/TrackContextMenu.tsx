import { useNavigate } from "react-router-dom";
import { Track } from "../../musica";
import ContextMenu from "./ContextMenu";
import { onTrackSearchAndPlay, player } from "../../Player";
import PlaylistAdditionModal from "../modals/PlaylistAdditionModal";
import {
	DiscAlbum,
	Info,
	ListPlus,
	Pen,
	Play,
	Plus,
	Route,
	User
} from "lucide-react";

export default function TrackContextMenu({
	x,
	y,

	tracks,
	allowPlay = true,
	onPlay
}: {
	x: number;
	y: number;

	tracks: Track[];
	allowPlay?: boolean;
	onPlay: (shuffle?: boolean) => void;
}) {
	const navigation = useNavigate();

	const oneTrack = tracks.length == 1 ? tracks[0] : undefined;

	function dynamicQueueFromHere() {
		tracks.forEach((track) => () => {
			onTrackSearchAndPlay(track.id);
		});

		player.startDynamicQueue(tracks);
	}

	const items = [
		oneTrack && allowPlay
			? {
					label: "Play",
					icon: <Play width={14} height={14} />,
					action: () => {
						onTrackSearchAndPlay(oneTrack.id);
						onPlay(false);
					}
				}
			: undefined,
		oneTrack
			? {
					label: "Edit Metadata",
					icon: <Pen width={14} height={14} />,
					action: () => navigation(`/edit/track/${oneTrack.id}`)
				}
			: undefined,
		{
			label: "Add to Playlist",
			icon: <ListPlus width={14} height={14} />,
			action: () => {
				window.setModal(<PlaylistAdditionModal tracks={tracks} />);
			}
		},
		{
			label: "Add to Queue",
			icon: <Plus width={14} height={14} />,
			action: () => onPlay(false)
		},
		{
			label: "Start Dynamic Queue Here",
			icon: <Route width={14} height={14} />,
			action: () => dynamicQueueFromHere()
		},
		oneTrack
			? {
					label: "Show Album",
					icon: <DiscAlbum width={14} height={14} />,
					action: () => {
						navigation(`/album/${oneTrack.albumId}`);
					}
				}
			: undefined,
		oneTrack
			? {
					label: "Show Artist",
					icon: <User width={14} height={14} />,
					action: () => {
						navigation(`/artist/${oneTrack.albumArtistId}`);
					}
				}
			: undefined,
		oneTrack
			? {
					label: "Show Track Information",
					icon: <Info width={14} height={14} />,
					action: () => {
						navigation(`/track/${oneTrack.id}`);
					}
				}
			: undefined
	].filter((item) => item !== undefined);

	return (
		<ContextMenu
			x={x}
			y={y}

			title={
				oneTrack
					? `${oneTrack.title} by ${oneTrack.artist}`
					: `${tracks.length} Tracks`
			}
			items={items}
		></ContextMenu>
	);
}
