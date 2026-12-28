import { EllipsisVertical } from "lucide-react";
import { getTrackMetadata } from "../lib/metadata/tracks";
import { colourScore } from "../lib/score";
import { Track } from "../musica";
import { onTrackSearchAndPlay, player } from "../Player";
import styles from "./AlbumTrack.module.css";
import CheckBox from "./Checkbox";

export default function AlbumTrack({
	track,
	trackList,
	index,
	art: showArt = false,
	selectable
}: {
	track: Track;
	trackList: Track[];
	index: number;
	art?: boolean;
	selectable?: {
		has: (id: string) => boolean;
		IDs: () => string[];
		toggleId: (id: string) => void;
	};
}) {
	const durationMinutesComponent = Math.floor(track.duration / 60);
	const durationSecondsComponent = Math.floor(track.duration % 60);

	const minutesFormatted = `${durationMinutesComponent}`.padStart(2, "0");
	const secondsFormatted = `${durationSecondsComponent}`.padStart(2, "0");

	const isSelected = selectable?.has?.(track.id) ?? false;

	return (
		<div
			className={`${styles.track} ${isSelected ? styles.selected : ""}`}

			onClick={() => {
				onTrackSearchAndPlay(track.id);

				player.setQueue(
					trackList.slice(0, index - 1),
					trackList[index],
					trackList.slice(index + 1)
				);

				player.resume();
			}}
			onContextMenu={async (e) => {
				if (selectable && selectable.has(track.id)) {
					activateContextMenu(e, {
						type: "tracks",
						tracks: await Promise.all(
							selectable.IDs().map((id) => getTrackMetadata(id))
						),
						trackList,
						index
					});

					return;
				}

				// only do it for this track
				activateContextMenu(e, {
					type: "tracks",
					tracks: [track],
					trackList,
					index
				});
			}}
		>
			{selectable ? (
				<CheckBox
					checked={selectable.has(track.id)}
					onChange={() => {
						if (!selectable) return;

						selectable.toggleId(track.id);
					}}
				/>
			) : undefined}

			{showArt ? (
				<img
					className={styles.art}
					src={`/api/track/${track.id}/art`}
				/>
			) : (
				<span className={styles.trackNumber}>
					{track.number ? track.number : ""}
				</span>
			)}

			<div className={styles.trackInfo}>
				<p className={styles.title}>{track.title}</p>
				<div className={styles.artistScoreDiv}>
					<p className={styles.artist}>{track.artist}</p>

					<p
						className={styles.score}
						style={{ color: colourScore(track.score) }}
					>
						{`${Math.round(track.score)}`}
					</p>
				</div>
			</div>

			<p
				className={styles.duration}
			>{`${minutesFormatted}:${secondsFormatted}`}</p>

			<EllipsisVertical
				onClick={(e) => {
					e.stopPropagation();
					activateContextMenu(e, {
						type: "tracks",
						tracks: [track],
						allowPlay: true,
						trackList: trackList,
						index: index
					});
				}}
			/>
		</div>
	);
}
