package webServer

import (
	"encoding/json"
	"fmt"
	"musica-server/src/indexer"
	"musica-server/src/playlists"
	"musica-server/src/scores"
	webTypes "musica-server/src/types"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (ws *WebServer) listTracks(w http.ResponseWriter, r *http.Request) {
	var list []string

	for id := range ws.indexer.Index.Tracks {
		list = append(list, id)
	}

	err := json.NewEncoder(w).Encode(list)
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}

}

func (ws *WebServer) trackInfo(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	track, ok := ws.indexer.Index.Tracks[id]
	if !ok {
		http.Error(w, "Track not found", 404)
		return
	}

	webExported := webTypes.TrackToWeb(track, ws.history)
	err := json.NewEncoder(w).Encode(webExported)
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}
}

func (ws *WebServer) bulkTracks(w http.ResponseWriter, r *http.Request) {
	tracksHeader := r.Header.Get("tracks")
	if tracksHeader == "" {
		http.Error(w, "Tracks to receive bulk properties for must be specified in the 'tracks' header.", http.StatusBadRequest)
		return
	}

	if len(tracksHeader) > 20000 {
		http.Error(w, "Too many characters in `tracks` header", http.StatusBadRequest)
		return
	}

	var ids []string
	if err := json.Unmarshal([]byte(tracksHeader), &ids); err != nil {
		http.Error(w, "Invalid tracks header: "+err.Error(), http.StatusBadRequest)
		return
	}

	result := []*webTypes.WebExportedTrack{}

	for _, id := range ids {
		if track, ok := ws.indexer.Index.Tracks[id]; ok {
			webExported := webTypes.TrackToWeb(track, ws.history)
			result = append(result, webExported)
		}
	}

	err := json.NewEncoder(w).Encode(result)
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}
}

func resolve(paths ...string) (string, error) {
	var result string

	for i := len(paths) - 1; i >= 0; i-- {
		if result == "" {
			result = paths[i]
		} else {
			result = filepath.Join(paths[i], result)
		}

		if filepath.IsAbs(paths[i]) {
			return filepath.Clean(result), nil
		}
	}

	return filepath.Abs(result)
}

func (ws *WebServer) trackFile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	track, ok := ws.indexer.Index.Tracks[id]
	if !ok {
		http.Error(w, "Track not found", 404)
		return
	}

	fullPath, err := resolve(ws.indexer.WorkingDirectory, track.Path)
	if err != nil {
		http.Error(w, "Track media file path could not be resolved", http.StatusInternalServerError)
	}

	file, err := os.Open(fullPath)
	if err != nil {
		ws.logger.Error(fmt.Errorf("failed to open track file for streaming: %w", err))
		http.Error(w, "Track media file does not exist. Server may need to restart to update index.", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	stat, _ := file.Stat()

	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Content-Encoding", "identity")
	w.Header().Set("Content-Length", strconv.FormatInt(stat.Size(), 10))

	http.ServeContent(w, r, stat.Name(), stat.ModTime(), file)
}

func (ws *WebServer) trackArt(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	track, ok := ws.indexer.Index.Tracks[id]
	if !ok {
		http.Error(w, "Track not found", http.StatusNotFound)
		return
	}

	cover, err := ws.indexer.GetCover(*track)
	if err != nil {
		ws.logger.Error("Error retrieving cover for ID '"+id+"': ", err)
		cover = indexer.FallbackCover
	}

	bytes, err := os.ReadFile(cover.Directory)
	if err != nil {
		ws.logger.Error("Error retrieving cover file for ID '"+id+"'': ", err)
		cover = indexer.FallbackCover
	}

	// don't re-request for a day
	w.Header().Set("Cache-Control", "public, max-age=86400, immutable")

	w.Header().Set("Content-Type", cover.Mime)
	w.WriteHeader(http.StatusOK)

	w.Write(bytes)
}

func (ws *WebServer) trackColour(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	track, ok := ws.indexer.Index.Tracks[id]
	if !ok {
		http.Error(w, "Track not found", http.StatusNotFound)
		return
	}

	cover, err := ws.indexer.GetCover(*track)
	if err != nil {
		ws.logger.Error("Error retrieving cover for ID '"+id+"': ", err)
		cover = indexer.FallbackCover
	}

	dominantColour, err := indexer.FindDominantColour(ws.logger, cover.Directory)
	if err != nil {
		ws.logger.Error("Failed to extract dominant colour:", err.Error())
		http.Error(w, "Failed to extract dominant colour.", http.StatusInternalServerError)
	}

	type DominantColourResponse struct {
		DominantColour string `json:"dominantColour"`
	}

	err = json.NewEncoder(w).Encode(DominantColourResponse{
		DominantColour: dominantColour,
	})
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}
}

type NewScoreValue struct {
	NewScore float64 `json:"newScore"`
}

func (ws *WebServer) userSpecificPlay(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	track, ok := ws.indexer.Index.Tracks[id]
	if !ok {
		http.Error(w, "Track not found", 404)
		return
	}

	ws.scores.SpecificPlay(track)

	err := json.NewEncoder(w).Encode(NewScoreValue{NewScore: ws.scores.TrackScore(track.ID)})
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}
}

func (ws *WebServer) trackPlayed(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	track, ok := ws.indexer.Index.Tracks[id]
	if !ok {
		http.Error(w, "Track not found", 404)
		return
	}

	listenedPercentHeader := r.Header.Get("listenedPercent")
	if listenedPercentHeader == "" {
		http.Error(w, "Track listened percentage must be specified in the 'listenedPercent' header.", http.StatusBadRequest)
		return
	}

	listenedPercent, err := strconv.ParseFloat(listenedPercentHeader, 64)
	if err != nil {
		ws.logger.Error("failed to decode listenedPercent header ("+listenedPercentHeader+"): ", err.Error())
		http.Error(w, "Invalid listened percentage (format error, see server console)", http.StatusBadRequest)
		return
	}

	ws.scores.Played(track, listenedPercent)

	err = json.NewEncoder(w).Encode(NewScoreValue{NewScore: ws.scores.TrackScore(track.ID)})
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}
}

func (ws *WebServer) trackSkipped(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	track, ok := ws.indexer.Index.Tracks[id]
	if !ok {
		http.Error(w, "Track not found", 404)
		return
	}

	ws.scores.Skipped(track)

	err := json.NewEncoder(w).Encode(NewScoreValue{NewScore: ws.scores.TrackScore(track.ID)})
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}
}

func (ws *WebServer) randomMixTrack(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	id := chi.URLParam(r, "id")

	var playlist *playlists.Playlist

	if id == "" {
		playlist = nil
	} else {
		p, err := ws.playlists.PlaylistById(id)
		if err != nil {
			ws.logger.Warn("playlist requested for randomMixTrack does not exist:", err)
			http.Error(w, "playlist does not exist", http.StatusNotFound)
			return
		}

		playlist = p
	}

	type RandomMixTrackResponse = struct {
		ID     string        `json:"id"`
		Subset scores.Subset `json:"subset"`
	}

	randomMixChoice, err := ws.scores.ChooseMixTrack(playlist)
	if err != nil {
		http.Error(w, "No tracks in library.", http.StatusNotFound)
		return
	}

	track := randomMixChoice.ID
	subset := randomMixChoice.Subset

	result := RandomMixTrackResponse{ID: track, Subset: subset}

	err = json.NewEncoder(w).Encode(result)
	if err != nil {
		ws.logger.Error("failed to encode JSON response: ", err.Error())
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
	}
}
