package history

func (history *HistoryManager) CalculateTrackScore(trackID string) float64 {
	store, ok := history.History.Tracks[trackID]

	if !ok {
		return 0 // no actions to average.
	}

	totalMark := 0.0
	actions := len(store.Actions)
	counted := min(actions, 30)
	for i := range counted {
		idx := actions - (i + 1)
		totalMark += store.Actions[idx].Mark

		if i >= 29 {
			break
		}
	}

	divisor := max(counted, 5)
	averageMark := totalMark / float64(divisor)

	return averageMark
}
