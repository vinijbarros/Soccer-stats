package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"soccer-stats/internal/debug"
	"soccer-stats/internal/services"
)

type CompetitionHandler struct {
	footballService *services.FootballAPIService
}

func NewCompetitionHandler(footballService *services.FootballAPIService) *CompetitionHandler {
	return &CompetitionHandler{footballService: footballService}
}

func (h *CompetitionHandler) GetCompetitions(w http.ResponseWriter, r *http.Request) {
	debug.Logf("request %s %s", r.Method, r.URL.String())
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	response, err := h.footballService.GetCompetitions()
	if err != nil {
		debug.Logf("falha ao listar competicoes: %v", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	debug.Logf("retornando %d competicoes para o cliente", len(response.Competitions))
	writeJSON(w, http.StatusOK, response)
}

func (h *CompetitionHandler) GetCompetitionCurrentMatches(w http.ResponseWriter, r *http.Request) {
	debug.Logf("request %s %s", r.Method, r.URL.String())
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/competitions/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	debug.Logf("rota de competicao parseada path=%s parts=%v", path, parts)
	if len(parts) != 3 || parts[1] != "matches" || parts[2] != "current" {
		debug.Logf("rota de competicao invalida path=%s", path)
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "route not found",
		})
		return
	}

	debug.Logf("buscando jogos da rodada atual para competition=%s", parts[0])
	response, err := h.footballService.GetCurrentMatchdayMatches(parts[0])
	if err != nil {
		debug.Logf("falha ao buscar jogos da rodada atual competition=%s err=%v", parts[0], err)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	debug.Logf("retornando %d jogos da rodada atual para competition=%s", len(response.Matches), parts[0])
	writeJSON(w, http.StatusOK, response)
}

func (h *CompetitionHandler) GetMatch(w http.ResponseWriter, r *http.Request) {
	debug.Logf("request %s %s", r.Method, r.URL.String())
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/matches/")
	matchID, err := strconv.Atoi(strings.Trim(path, "/"))
	if err != nil || matchID <= 0 {
		debug.Logf("match id invalido path=%s err=%v", path, err)
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "match id must be a positive integer",
		})
		return
	}

	debug.Logf("buscando detalhe da partida matchID=%d", matchID)
	response, err := h.footballService.GetMatch(matchID)
	if err != nil {
		debug.Logf("falha ao buscar detalhe da partida matchID=%d err=%v", matchID, err)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": err.Error(),
		})
		return
	}

	debug.Logf("retornando detalhe da partida matchID=%d home=%s away=%s", matchID, response.HomeTeam.Name, response.AwayTeam.Name)
	writeJSON(w, http.StatusOK, response)
}
