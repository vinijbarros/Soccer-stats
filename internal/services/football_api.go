package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"soccer-stats/internal/cache"
	"soccer-stats/internal/debug"
)

const (
	footballAPIBaseURL          = "https://api.football-data.org/v4"
	footballAPIBrasileiraoSerie = "BSA"
	teamMatchesCacheTTL         = 10 * time.Minute
)

type FootballAPIService struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	cache      *cache.RedisClient
}

type FootballAPIError struct {
	Message string `json:"message"`
	Error   string `json:"error"`
}

type TeamMatchesResponse struct {
	Filters   TeamMatchesFilters   `json:"filters"`
	ResultSet TeamMatchesResultSet `json:"resultSet"`
	Matches   []FootballMatch      `json:"matches"`
}

type TeamMatchesFilters struct {
	Competitions string `json:"competitions"`
	Permission   string `json:"permission"`
	Limit        int    `json:"limit,omitempty"`
}

type TeamMatchesResultSet struct {
	Count        int    `json:"count"`
	Competitions string `json:"competitions"`
	First        string `json:"first"`
	Last         string `json:"last"`
	Played       int    `json:"played,omitempty"`
	Wins         int    `json:"wins,omitempty"`
	Draws        int    `json:"draws,omitempty"`
	Losses       int    `json:"losses,omitempty"`
}

type FootballMatch struct {
	ID          int                 `json:"id"`
	UTCDate     string              `json:"utcDate"`
	Status      string              `json:"status"`
	Matchday    int                 `json:"matchday"`
	HomeTeam    FootballMatchTeam   `json:"homeTeam"`
	AwayTeam    FootballMatchTeam   `json:"awayTeam"`
	Competition FootballCompetition `json:"competition"`
	Score       FootballMatchScore  `json:"score"`
}

type FootballMatchTeam struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
	TLA       string `json:"tla"`
	Crest     string `json:"crest"`
}

type FootballCompetition struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Type   string `json:"type"`
	Emblem string `json:"emblem"`
}

type FootballMatchScore struct {
	Winner   string             `json:"winner"`
	Duration string             `json:"duration"`
	FullTime FootballScoreValue `json:"fullTime"`
	HalfTime FootballScoreValue `json:"halfTime"`
}

type FootballScoreValue struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

func NewFootballAPIService(cacheClient *cache.RedisClient) (*FootballAPIService, error) {
	apiKey := strings.TrimSpace(os.Getenv("FOOTBALL_DATA_API_TOKEN"))
	if apiKey == "" {
		return nil, fmt.Errorf("FOOTBALL_DATA_API_TOKEN nao configurada")
	}

	debug.Logf("football api service inicializado baseURL=%s", footballAPIBaseURL)

	return &FootballAPIService{
		baseURL: footballAPIBaseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		cache: cacheClient,
	}, nil
}

func (s *FootballAPIService) GetTeamMatches(teamID int) (*TeamMatchesResponse, error) {
	if teamID <= 0 {
		return nil, fmt.Errorf("teamID invalido: %d", teamID)
	}

	debug.Logf("buscando partidas do time teamID=%d", teamID)

	if cached, err := s.getCachedTeamMatches(teamID); err == nil {
		debug.Logf("retornando partidas do cache teamID=%d", teamID)
		return cached, nil
	} else if !errors.Is(err, cache.ErrCacheMiss) {
		return nil, fmt.Errorf("erro ao buscar cache de partidas do time %d: %w", teamID, err)
	}

	endpoint, err := url.Parse(s.baseURL + "/teams/" + strconv.Itoa(teamID) + "/matches")
	if err != nil {
		return nil, fmt.Errorf("erro ao montar endpoint da API: %w", err)
	}

	query := endpoint.Query()
	query.Set("competitions", footballAPIBrasileiraoSerie)
	endpoint.RawQuery = query.Encode()
	debug.Logf("chamando football-data endpoint=%s", endpoint.String())

	req, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisicao HTTP: %w", err)
	}

	req.Header.Set("X-Auth-Token", s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao chamar football-data.org: %w", err)
	}
	defer resp.Body.Close()
	debug.Logf("football-data respondeu status=%s para teamID=%d", resp.Status, teamID)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler resposta da API: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr FootballAPIError
		if err := json.Unmarshal(body, &apiErr); err == nil && (apiErr.Message != "" || apiErr.Error != "") {
			return nil, fmt.Errorf("erro HTTP %d da football-data.org: %s %s", resp.StatusCode, apiErr.Error, apiErr.Message)
		}
		return nil, fmt.Errorf("erro HTTP %d da football-data.org: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var result TeamMatchesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("erro ao decodificar JSON da API: %w", err)
	}
	debug.Logf("football-data retornou %d partidas para teamID=%d", len(result.Matches), teamID)

	if err := s.cacheTeamMatches(teamID, &result); err != nil {
		return nil, fmt.Errorf("erro ao salvar partidas do time %d no cache: %w", teamID, err)
	}

	return &result, nil
}

func (s *FootballAPIService) getCachedTeamMatches(teamID int) (*TeamMatchesResponse, error) {
	if s.cache == nil {
		return nil, cache.ErrCacheMiss
	}

	cachedValue, err := s.cache.Get(s.teamMatchesCacheKey(teamID))
	if err != nil {
		return nil, err
	}

	var response TeamMatchesResponse
	if err := json.Unmarshal([]byte(cachedValue), &response); err != nil {
		debug.Logf("falha ao decodificar cache teamID=%d, ignorando cache: %v", teamID, err)
		return nil, cache.ErrCacheMiss
	}

	return &response, nil
}

func (s *FootballAPIService) cacheTeamMatches(teamID int, response *TeamMatchesResponse) error {
	if s.cache == nil {
		return nil
	}

	payload, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("erro ao serializar resposta para cache: %w", err)
	}

	debug.Logf("salvando partidas no cache teamID=%d ttl=%s", teamID, teamMatchesCacheTTL)
	return s.cache.Set(s.teamMatchesCacheKey(teamID), string(payload), teamMatchesCacheTTL)
}

func (s *FootballAPIService) teamMatchesCacheKey(teamID int) string {
	return fmt.Sprintf("team:%d:matches", teamID)
}
