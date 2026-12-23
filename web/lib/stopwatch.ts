export default class Stopwatch {
	#elapsedMs?: number;
	#startTime?: number;

	start() {
		this.#startTime = performance.now();
		this.#elapsedMs = 0;
	}

	pause(): number {
		if (this.#elapsedMs == undefined) return 0; // hasn't started
		if (this.#startTime == undefined) return this.#elapsedMs;

		const now = performance.now();
		this.#elapsedMs += now - this.#startTime;
		this.#startTime = undefined;

		return this.#elapsedMs;
	}

	unpause() {
		if (this.#elapsedMs == undefined) return this.start(); // hasn't started
		if (this.#startTime != undefined) return; // already unpaused

		this.#startTime = performance.now();
	}

	stop(): number {
		if (this.#elapsedMs == undefined) return 0; // hasn't started
		if (this.#startTime == undefined) {
			const elapsedMs = this.#elapsedMs;
			this.#elapsedMs = 0;

			return elapsedMs;
		}

		const now = performance.now();
		const elapsedMs = this.#elapsedMs + (now - this.#startTime);
		this.#elapsedMs = 0;
		this.#startTime = undefined;

		return elapsedMs;
	}
}
