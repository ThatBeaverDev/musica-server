package history

func (history *HistoryManager) CalculateTrackScore(trackID string) float64 {
	store, ok := history.History.Tracks[trackID]

	if !ok {
		return 0 // no actions to average.
	}

	totalMark := 0.0
	for _, action := range store.Actions {
		totalMark += action.Mark
	}

	averageMark := totalMark / float64(len(store.Actions))

	return averageMark
}
