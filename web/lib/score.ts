import { getScoreSubset, getSubsetColour } from "./subset";

export function clampScore(score: number) {
	if (score > 50) {
		return 50;
	}

	if (score < -50) {
		return -50;
	}

	return score;
}

export function colourScore(score: number) {
	score = clampScore(score);
	const subset = getScoreSubset(score);
	return getSubsetColour(subset);
}
