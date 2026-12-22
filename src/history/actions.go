package history

import (
	"musica-server/src/indexer"
	"time"
)

func (history *HistoryManager) OnTrackPlay(track *indexer.Track, mark float64) {
	now := time.Now()
	dateStr := now.Format("2006-01-02")

	historyData := history.History.Tracks[track.ID]
	historyData.Actions = append(historyData.Actions, &HistoryAction{
		Time: time.Now(),
		Type: PlayHistoryAction,
		Mark: mark,
	})

	plays := historyData.Plays

	data, ok := plays[dateStr]
	if !ok {
		plays[dateStr] = 1
	} else {
		plays[dateStr] = data + 1
	}

	go history.store()
}
