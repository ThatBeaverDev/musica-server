export default class Stopwatch {
	elapsedMs: number = 0;
	#startTime?: number;

	start() {
		this.#startTime = performance.now();
		this.elapsedMs = 0;
	}

	pause(): number {
		if (this.#startTime == undefined) return 0;

		const now = performance.now();
		this.elapsedMs += now - this.#startTime;
		this.#startTime = undefined;

		return this.elapsedMs;
	}

	unpause() {
		this.#startTime = performance.now();
	}

	stop(): number {
		if (this.#startTime == undefined) return this.elapsedMs;

		const now = performance.now();
		const elapsedMs = this.elapsedMs + (now - this.#startTime);
		this.elapsedMs = 0;
		this.#startTime = undefined;

		return elapsedMs;
	}
}
