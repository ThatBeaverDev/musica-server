import { useState } from "react";
import { Track } from "../../musica";
import { useEffect } from "preact/hooks";
import { getTrackMetadata } from "../../lib/metadata/tracks";
import { getItemColours } from "../../lib/colour";
import { colourScore } from "../../lib/score";
import styles from "./trackView.module.css";

export default function TrackView({
	trackId: id,
	preTitle,
	backupTitle,
	trackAction,
	children
}: {
	trackId: string;
	preTitle: string;
	backupTitle?: string;
	trackAction?: string;
	children?: React.JSX.Element;
}) {
	const [track, setTrack] = useState<Track | undefined>();
	const [colours, setColours] = useState<[string, string] | undefined>();

	useEffect(() => {
		let isMounted = true;

		const fetchTrack = async () => {
			try {
				const track = await getTrackMetadata(id);

				if (isMounted) {
					setTrack(track);

					const [colour, darker] = await getItemColours("track", id);

					if (isMounted) {
						setColours([colour, darker]);
					}
				}
			} catch (error) {
				console.error("Error loading track:", error);
			}
		};

		fetchTrack();

		return () => {
			isMounted = false;
		};
	}, []);

	useEffect(() => {
		if (colours) {
			window.setBackground(
				`linear-gradient(to bottom, ${colours[0]}, ${colours[1]} 330px`
			);
		}

		return () => window.setBackground("transparent");
	}, [colours]);

	const icon = track ? `/api/track/${track.id}/art` : undefined;
	document.title = track
		? `${preTitle} ${track.title} by ${track.artist} - Musica`
		: `${backupTitle ?? preTitle} - Musica`;

	return (
		<>
			<div className={styles.hero}>
				<img className={styles.art} src={icon} />

				<div>
					<p
						className={styles.text}
					>{`Track${trackAction == undefined ? "" : " "}${trackAction ?? ""}`}</p>

					<h1 className={styles.title}>
						{track?.title ?? "Loading Track Metadata..."}
					</h1>

					<p className={styles.text}>
						{track ? (
							<>
								<span>{track.artist}</span>
								<span>
									{track.release
										? ` (${new Date(track.release).getFullYear()})`
										: ""}
								</span>
							</>
						) : undefined}
					</p>
					<p
						className={styles.text}

						style={{
							color: track ? colourScore(track.score) : ""
						}}
					>
						{track ? `Score: ${Math.round(track.score)}` : ""}
					</p>
				</div>
			</div>

			<div>{children}</div>
		</>
	);
}
