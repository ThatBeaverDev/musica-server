import { useState } from "react";
import { RandomMixTrackResult, Track } from "./musica";
import { getTrackMetadata, loadTrack } from "./lib/metadata/tracks";
import { useEffect } from "preact/hooks";
import { getItemColours } from "./lib/colour";
import MobilePlayer from "./players/player.mobile";
import DesktopPlayer from "./players/player.desktop";
import FullscreenPlayer from "./players/player.fullscreen";
import styles from "./player.module.css";
import { getScoreSubset } from "./lib/subset";
import Stopwatch from "./lib/stopwatch";

const willDebug = true;
function debug(...data: any[]) {
	if (willDebug) console.debug(...data);
}

export enum LoopState {
	none = 0,
	one = 1,
	all = 2
}

export interface StandardQueue {
	readonly isDynamic: false;

	readonly loop: LoopState;
	readonly shuffle: boolean;

	playlist: Track[];
	playOrder: number[];
	isInitiated: boolean;

	currentPlayOrderIndex: number;
}

export interface DynamicQueue {
	readonly isDynamic: true;

	readonly loop: LoopState;

	playlist: Track[];
	playOrder: number[];
	isInitiated: boolean;

	currentPlayOrderIndex: number;
}

export type Queue = StandardQueue | DynamicQueue;

async function getRandomMix() {
	const nextIdFetch = await fetch("/api/tracks/randomMixTrack", {
		priority: "high"
	});
	const { id, subset }: RandomMixTrackResult = await nextIdFetch.json();
	const track = await getTrackMetadata(id);

	return { track, subset };
}

class AudioPlayer {
	audio: HTMLAudioElement;
	stopwatch = new Stopwatch();

	queue: Queue = {
		isDynamic: false,

		loop: LoopState.none,
		shuffle: false,

		playlist: [],
		playOrder: [],
		isInitiated: false,

		currentPlayOrderIndex: 0
	};

	currentInitiated: boolean = false;

	// Callbacks
	// current track played fully
	onTrackPlayed?: (track: Track, durationPercent: number) => void;

	// for updating the UI
	onTrackUpdate?: (track: Track | undefined) => void;
	onQueueUpdate?: (queue: Queue) => void;
	onLoopUpdate?: (loop: LoopState) => void;
	onShuffleUpdate?: (shuffle: boolean) => void;
	onProgressBarUpdate?: (current: number, duration: number) => void;
	onPlaybackStateChange?: (isPlaying: boolean) => void;

	refreshDynamicQueueInterval?: ReturnType<typeof setInterval>;

	constructor(audio?: HTMLAudioElement) {
		this.audio =
			audio ??
			(document.querySelector("audio#player") as HTMLAudioElement);

		/* ----- Audio rollover when finished ----- */

		this.audio.addEventListener("playing", () => {
			this.stopwatch.unpause();
		});
		// user pauses it
		this.audio.addEventListener("pause", () => {
			this.stopwatch.pause();
		});
		// starts buffering after playing before
		this.audio.addEventListener("waiting", () => {
			this.stopwatch.pause();
		});

		this.audio.addEventListener("ended", () => {
			// broadcast finish
			if (this.currentTrack) {
				debug("Event: Track played to 100%", this.currentTrack);
				this.#concludeCurrentTrackPlayback(this.currentTrack);
			}

			if (navigator.mediaSession) {
				navigator.mediaSession.metadata = null;
			}

			this.rollover();
		});

		/* ----- Keyboard controls ----- */

		window.addEventListener("keydown", (event) => {
			if (document.activeElement instanceof HTMLInputElement) return; // don't catch spaces there

			switch (event.key) {
				case " ":
					this.toggle();
					event.preventDefault();
					break;
			}
		});

		this.refreshDynamicQueueInterval = setInterval(() => {
			this.#insureDynamicQueueLength(false); // do one only
		}, 250);

		this.#renderQueue();

		// media session
		if (navigator.mediaSession) {
			navigator.mediaSession.setActionHandler("play", () =>
				this.resume()
			);
			navigator.mediaSession.setActionHandler("pause", () =>
				this.pause()
			);
			navigator.mediaSession.setActionHandler("nexttrack", () =>
				this.skipForward()
			);
			navigator.mediaSession.setActionHandler("previoustrack", () =>
				this.skipBack()
			);
			navigator.mediaSession.setActionHandler("stop", () => this.stop());
		}
	}

	#concludeCurrentTrackPlayback(track: Track) {
		const durationMs = this.stopwatch.stop();
		const listeningDurationSeconds = durationMs / 1000;
		const trackDur = Math.min(this.audio.duration, 6 * 60);
		const percentage = listeningDurationSeconds / trackDur; // use lowest of track duration and 6 mins.

		if (this.audio.duration == Infinity) {
			debug("No rating: track duration was infinity");
			return; // it hadn't loaded
		}
		if (this.audio.duration == 0) {
			debug("No rating: track duration was zero");
			return; // clearly not right.
		}

		debug(
			"Conclusion:",
			track.title,
			"percent",
			percentage * 100 + "%",
			listeningDurationSeconds + "/" + trackDur
		);

		this.onTrackPlayed?.(track, percentage);
	}

	get currentTrack(): Track | undefined {
		return this.queue.playlist[
			this.queue.playOrder[this.queue.currentPlayOrderIndex]
		];
	}

	async #insureDynamicQueueLength(repeat: boolean = true) {
		if (!this.queue.isDynamic) return;

		// amount of tracks we want to have infront of us
		const targetLookahead = 15;

		const targetLastIndex =
			this.queue.currentPlayOrderIndex + targetLookahead;
		const targetLength = targetLastIndex + 1;

		let isTooShort = this.queue.playlist.length < targetLength;

		if (isTooShort) {
			while (isTooShort) {
				const { track: randomTrack } = await getRandomMix();

				const index = this.queue.playlist.push(randomTrack) - 1;
				this.queue.playOrder.push(index);

				isTooShort = this.queue.playlist.length < targetLength;

				if (!repeat) {
					isTooShort = false;
				}
			}

			this.#renderQueue();
		}
	}

	async #getNextTrack(number: number): Promise<Track | undefined> {
		switch (this.queue.loop) {
			case LoopState.one:
				return this.currentTrack;

			case LoopState.none:
				this.queue.currentPlayOrderIndex += number;
				this.currentInitiated = false;

				if (
					this.queue.currentPlayOrderIndex < 0 ||
					this.queue.currentPlayOrderIndex >=
						this.queue.playOrder.length
				) {
					return undefined;
				}

				return this.currentTrack;

			case LoopState.all:
				const len = this.queue.playOrder.length;
				if (len === 0) return undefined;

				this.queue.currentPlayOrderIndex =
					(((this.queue.currentPlayOrderIndex + number) % len) +
						len) %
					len;

				this.currentInitiated = false;

				return this.currentTrack;
		}
	}

	async rollover(number: number = 1) {
		const next = await this.#getNextTrack(number);

		debug("next", next);

		if (!next) {
			this.stop();
			this.resetQueue();
			return;
		}

		this.#renderQueue();
		await this.#playTrack(next);
	}

	async #playTrack(track: Track) {
		this.currentInitiated = true;

		this.onTrackUpdate?.(track);

		if (navigator.mediaSession && window.MediaMetadata) {
			navigator.mediaSession.metadata = new MediaMetadata({
				title: track.title,
				artist: track.artist,
				album: track.album,
				artwork: [
					{
						src: `/api/track/${track.id}/art`,
						type: "image/png"
					}
				]
			});
		}

		this.audio.src = `/api/track/${track.id}/get`;

		this.onPlaybackStateChange?.(true);

		try {
			await this.audio.play();
		} catch (err) {
			console.error(err);
		}
	}

	resetQueue() {
		debug("reset");
		this.stop();

		const oldTrack = this.currentTrack;
		if (oldTrack != undefined) {
			this.#concludeCurrentTrackPlayback(oldTrack);
		}

		this.queue = {
			isDynamic: false,

			loop: LoopState.none,
			shuffle: false,

			playlist: [],
			playOrder: [],
			isInitiated: false,

			currentPlayOrderIndex: 0
		};
		this.currentInitiated = false;

		this.#renderQueue();
	}

	#renderQueue() {
		this.onTrackUpdate?.(this.currentTrack);
		this.onQueueUpdate?.({
			...this.queue,
			playlist: [...this.queue.playlist],
			playOrder: [...this.queue.playOrder]
		});
	}

	addToQueue(track: Track) {
		debug("add", track);

		if (this.queue.isDynamic) return;

		this.queue.playlist.push(track);
		const index = this.queue.playlist.length - 1;
		this.queue.playOrder.push(index);

		this.#renderQueue();
	}

	setQueue(
		before: Track[],
		now: Track,
		after: Track[],
		shuffle: boolean = false
	) {
		this.resetQueue();

		const playlist = [...before, now, ...after];

		this.queue = {
			isDynamic: false,

			playlist,
			playOrder: playlist.map((_, i) => i),
			isInitiated: false,

			currentPlayOrderIndex: before.length,

			loop: LoopState.none,
			shuffle: false
		};

		this.currentInitiated = false;
		if (shuffle) this.toggleShuffle();

		this.#renderQueue();
	}

	async startDynamicQueue(tracks?: Track[]) {
		this.resetQueue();

		let i = 0;

		this.queue = {
			isDynamic: true,

			loop: LoopState.none,

			playlist: tracks ? tracks : [],
			playOrder: tracks ? tracks.map(() => i++) : [],
			isInitiated: false,

			currentPlayOrderIndex: 0
		};

		if (!tracks || tracks.length == 0) {
			// make sure there is at least one track ready to play, the populator loop can finish it
			await this.#insureDynamicQueueLength(false);
		}

		debug("start dynamic queue", this.queue.playlist);

		this.#renderQueue();
		this.resume();
	}

	pause() {
		debug("pause");

		this.onPlaybackStateChange?.(false);
		this.audio.pause();
	}

	async resume() {
		debug("resume");

		if (!this.queue.isDynamic && this.queue.playOrder.length === 0) return;

		if (!this.currentInitiated) {
			await this.rollover(this.queue.isInitiated ? 1 : 0); // don't skip if the queue is brand new
		} else {
			this.onPlaybackStateChange?.(true);
			await this.audio.play();
		}

		this.#renderQueue();
	}

	toggle() {
		if (this.audio.paused) {
			debug("toggle (playing)");
			this.resume();
		} else {
			debug("toggle (pausing)");
			this.pause();
		}
	}

	#setLoopState(state: LoopState) {
		// @ts-expect-error // this is an intended way to modify
		this.queue.loop = state;

		this.onLoopUpdate?.(state);
	}

	toggleLoop() {
		switch (this.queue.loop) {
			case LoopState.none:
				debug("Toggling Loop (Setting all)");
				this.#setLoopState(LoopState.all);
				break;

			case LoopState.all:
				debug("Toggling Loop (Setting one)");
				this.#setLoopState(LoopState.one);
				break;

			case LoopState.one:
				debug("Toggling Loop (Setting off)");
				this.#setLoopState(LoopState.none);
				break;
		}
	}

	#setShuffleState(state: boolean) {
		if (this.queue.isDynamic || this.queue.shuffle === state) return;

		function shuffleArray<T>(array: T[]): T[] {
			let currentIndex = array.length;
			while (currentIndex !== 0) {
				let randomIndex = Math.floor(Math.random() * currentIndex);
				currentIndex--;
				[array[currentIndex], array[randomIndex]] = [
					array[randomIndex],
					array[currentIndex]
				];
			}
			return array;
		}

		if (state) {
			const currentTrack = this.currentTrack;
			// clean clone
			const cleanIndices = this.queue.playlist.map((_, i) => i);

			const currentPlaylistIndex = currentTrack
				? this.queue.playlist.indexOf(currentTrack)
				: 0;

			// remove the current index and shuffle
			const remaining = cleanIndices.filter(
				(i) => i !== currentPlaylistIndex
			);
			const shuffledRemaining = shuffleArray(remaining);

			// rebuild playOrder
			this.queue.playOrder = [currentPlaylistIndex, ...shuffledRemaining];
			this.queue.currentPlayOrderIndex = 0;

			// @ts-expect-error // this is an intended way to modify
			this.queue.shuffle = true;
		} else {
			const track = this.currentTrack;

			if (track) {
				this.queue.currentPlayOrderIndex =
					this.queue.playlist.indexOf(track);
			}

			this.queue.playOrder = this.queue.playlist.map((_, i) => i);

			// @ts-expect-error // this is an intended way to modify
			this.queue.shuffle = false;
		}

		this.#renderQueue();
		this.onShuffleUpdate?.(state);
	}

	toggleShuffle() {
		if (this.queue.isDynamic) return;

		if (this.queue.shuffle) {
			debug("Toggling Shuffle (Setting off)");
			this.#setShuffleState(false);
		} else {
			debug("Toggling Shuffle (Setting on)");
			this.#setShuffleState(true);
		}
	}

	async skipBack() {
		debug("back");

		if (this.audio.currentTime > 5 || this.queue.loop === LoopState.one) {
			this.audio.currentTime = 0;
			return;
		}

		const current = this.currentTrack;
		if (current && !this.audio.ended) {
			debug("Event: track skipped back", current);
			this.#concludeCurrentTrackPlayback(current);
		}

		await this.rollover(-1);
	}

	async skipForward(number: number = 1) {
		debug("next (user action)");

		const current = this.currentTrack;
		if (current && !this.audio.ended) {
			debug("Event: track manually skipped", current);
			this.#concludeCurrentTrackPlayback(current);
		}

		this.audio.pause();
		this.audio.currentTime = 0;
		await this.rollover(number);
	}

	stop() {
		debug("stop");

		this.audio.pause();
		this.audio.currentTime = 0;
		this.onPlaybackStateChange?.(false);
	}

	seek(seconds: number) {
		debug("seek to", seconds);

		this.audio.currentTime = seconds;
	}

	set volume(volume: number) {
		debug("setVolume", volume);
		this.audio.volume = Math.max(0, Math.min(1, volume));
	}

	get volume(): number {
		return this.audio.volume;
	}

	get isPlaying() {
		debug("playingQuery");
		return !this.audio.paused;
	}
}

export const player = new AudioPlayer();
// @ts-expect-error
globalThis.player = player;
player.onTrackPlayed = async (track, durationPercent) => {
	const headers = new Headers();
	headers.set("listenedPercent", String(durationPercent));

	const request = await fetch(`/api/track/${track.id}/played`, { headers });
	const { newScore } = await request.json();

	track.score = newScore;
	track.subset = getScoreSubset(track.score);
	loadTrack(track);
};

export async function onTrackSearchAndPlay(id: string) {
	const request = await fetch(`/api/track/${id}/explicitPlay`);
	const { newScore } = await request.json();

	const track = await getTrackMetadata(id);
	track.score = newScore;
	track.subset = getScoreSubset(track.score);
	loadTrack(track);
}

export function playerHooks() {
	const [track, setTrack] = useState(player.currentTrack);
	player.onTrackUpdate = setTrack;

	const [queue, setQueue] = useState(player.queue);
	player.onQueueUpdate = setQueue;

	const [shuffle, setShuffle] = useState(false);
	player.onShuffleUpdate = setShuffle;

	const [loop, setLoop] = useState(LoopState.none);
	player.onLoopUpdate = setLoop;

	const [isPlaying, setIsPlaying] = useState(player.isPlaying);
	player.onPlaybackStateChange = setIsPlaying;

	const playlist = queue.playOrder
		.slice(queue.currentPlayOrderIndex + 1)
		.map((index) => queue.playlist[index]);

	const [trackColour, setTrackColour] = useState<string | undefined>();
	const [darkerColour, setDarkerColour] = useState<string | undefined>();
	useEffect(() => {
		const track = player.currentTrack;
		if (!track) {
			setTrackColour(undefined);
			setDarkerColour(undefined);
			return;
		}

		let isMounted = true;

		const fetchColours = async () => {
			try {
				const [colour, darker] = await getItemColours(
					"track",
					track.id
				);

				if (isMounted) {
					setTrackColour(colour);
					setDarkerColour(darker);
				}
			} catch (error) {
				console.error("Error loading albums:", error);
			}
		};

		fetchColours();

		return () => {
			isMounted = false;
		};
	}, [player.currentTrack]);

	return {
		track,
		queue,
		shuffle,
		loop,
		isPlaying,
		playlist,
		trackColour,
		darkerColour
	};
}

export default function Player({ mobile }: { mobile: boolean }) {
	const {
		track,
		queue,
		loop,
		shuffle,
		isPlaying,
		playlist,
		trackColour,
		darkerColour
	} = playerHooks();

	const [isFullscreen, setIsFullscreen] = useState(false);

	const BasePlayer = mobile ? MobilePlayer : DesktopPlayer;

	if (track == undefined && isFullscreen) {
		setIsFullscreen(false);
	}

	return (
		<>
			<BasePlayer
				track={track}
				queue={queue}
				shuffle={shuffle}
				loop={loop}
				isPlaying={isPlaying}
				playlist={playlist}
				trackColour={trackColour}
				darkerColour={darkerColour}
				setIsFullscreen={setIsFullscreen}
			/>

			<div
				className={`${styles.fullscreenPlayer} ${isFullscreen ? styles.open : ""}`}
			>
				<FullscreenPlayer
					track={track}
					queue={queue}
					shuffle={shuffle}
					loop={loop}
					isPlaying={isPlaying}
					playlist={playlist}
					trackColour={trackColour}
					darkerColour={darkerColour}
					setIsFullscreen={setIsFullscreen}
				/>
			</div>
		</>
	);
}
