import { useState } from "react";
import TrackView from "./components/TrackView";
import { type Track } from "../musica";
import { useEffect } from "preact/hooks";
import { getTrackMetadata } from "../lib/metadata/tracks";
import { formatSeconds } from "../lib/time";
import { formatBytes } from "../lib/size";

export default function Track() {
	const id = new URL(window.location.href).pathname.split("/")[2];

	const [track, setTrack] = useState<Track | undefined>(undefined);
	useEffect(() => {
		async function getTrack() {
			const track = await getTrackMetadata(id);

			setTrack(track);
		}

		getTrack();
	});

	return (
		<TrackView
			preTitle="Properties"
			backupTitle="Track Properties"
			trackId={id}
		>
			{track == undefined ? (
				<p>Loading track info...</p>
			) : (
				<>
					<h1>Properties</h1>
					<p>{`Duration: ${formatSeconds(track.duration)}`}</p>
					<p>{`Size: ${formatBytes(track.sizeBytes, 2)}`}</p>
				</>
			)}
		</TrackView>
	);
}
