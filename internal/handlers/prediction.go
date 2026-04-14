package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"soccer-stats/internal/debug"
	"soccer-stats/internal/services"
)

type PredictionHandler struct {
	footballService *services.FootballAPIService
}

type predictionResponse struct {
	TeamAName string  `json:"teamAName"`
	TeamA     float64 `json:"teamA"`
	TeamBName string  `json:"teamBName"`
	TeamB     float64 `json:"teamB"`
}

func NewPredictionHandler(footballService *services.FootballAPIService) *PredictionHandler {
	return &PredictionHandler{footballService: footballService}
}

func (h *PredictionHandler) GetPrediction(w http.ResponseWriter, r *http.Request) {
	debug.Logf("request %s %s", r.Method, r.URL.String())
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	teamAID, err := parseQueryInt(r, "teamA")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	teamBID, err := parseQueryInt(r, "teamB")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	debug.Logf("iniciando previsao teamA=%d teamB=%d", teamAID, teamBID)
	teamAMatches, err := h.footballService.GetTeamMatches(teamAID)
	if err != nil {
		debug.Logf("falha ao buscar partidas teamA=%d err=%v", teamAID, err)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	teamBMatches, err := h.footballService.GetTeamMatches(teamBID)
	if err != nil {
		debug.Logf("falha ao buscar partidas teamB=%d err=%v", teamBID, err)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	response, err := services.BuildPredictionFromMatches(teamAID, teamAMatches.Matches, teamBID, teamBMatches.Matches)
	if err != nil {
		debug.Logf("falha ao montar previsao: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	debug.Logf("previsao concluida teamA=%d teamB=%d", teamAID, teamBID)
	writeJSON(w, http.StatusOK, buildPredictionResponse(teamAID, teamAMatches.Matches, teamBID, teamBMatches.Matches, response))
}

func parseQueryInt(r *http.Request, key string) (int, error) {
	rawValue := r.URL.Query().Get(key)
	if rawValue == "" {
		return 0, &requestError{message: key + " is required"}
	}

	value, err := strconv.Atoi(rawValue)
	if err != nil || value <= 0 {
		return 0, &requestError{message: key + " must be a positive integer"}
	}

	return value, nil
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func buildPredictionResponse(teamAID int, teamAMatches []services.FootballMatch, teamBID int, teamBMatches []services.FootballMatch, prediction *services.MatchPredictionResponse) predictionResponse {
	teamAWin := prediction.Prediction.TeamAWinProb
	teamBWin := prediction.Prediction.TeamBWinProb
	total := teamAWin + teamBWin

	if total == 0 {
		return predictionResponse{
			TeamAName: resolveTeamName(teamAID, teamAMatches),
			TeamBName: resolveTeamName(teamBID, teamBMatches),
		}
	}

	return predictionResponse{
		TeamAName: resolveTeamName(teamAID, teamAMatches),
		TeamA:     teamAWin / total,
		TeamBName: resolveTeamName(teamBID, teamBMatches),
		TeamB:     teamBWin / total,
	}
}

func resolveTeamName(teamID int, matches []services.FootballMatch) string {
	for _, match := range matches {
		if match.HomeTeam.ID == teamID && match.HomeTeam.Name != "" {
			return match.HomeTeam.Name
		}
		if match.AwayTeam.ID == teamID && match.AwayTeam.Name != "" {
			return match.AwayTeam.Name
		}
	}

	return "Team " + strconv.Itoa(teamID)
}

type requestError struct {
	message string
}

func (e *requestError) Error() string {
	return e.message
}
