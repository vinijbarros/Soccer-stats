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
	competitionCacheTTL         = 30 * time.Minute
	matchCacheTTL               = 10 * time.Minute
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

type CompetitionListResponse struct {
	Count        int                   `json:"count"`
	Competitions []CompetitionResource `json:"competitions"`
}

type CompetitionMatchesResponse struct {
	Filters     CompetitionMatchFilter `json:"filters"`
	ResultSet   TeamMatchesResultSet   `json:"resultSet"`
	Competition CompetitionResource    `json:"competition"`
	Matches     []FootballMatch        `json:"matches"`
}

type TeamMatchesFilters struct {
	Competitions string `json:"competitions"`
	Permission   string `json:"permission"`
	Limit        int    `json:"limit,omitempty"`
}

type CompetitionMatchFilter struct {
	Season   FlexibleValue `json:"season,omitempty"`
	Matchday FlexibleValue `json:"matchday,omitempty"`
	Status   string        `json:"status,omitempty"`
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
	Stage       string              `json:"stage"`
	Venue       string              `json:"venue"`
	LastUpdated string              `json:"lastUpdated"`
	HomeTeam    FootballMatchTeam   `json:"homeTeam"`
	AwayTeam    FootballMatchTeam   `json:"awayTeam"`
	Competition FootballCompetition `json:"competition"`
	Season      CompetitionSeason   `json:"season"`
	Goals       []MatchGoal         `json:"goals"`
	Bookings    []MatchBooking      `json:"bookings"`
	Substitutions []MatchSubstitution `json:"substitutions"`
	Score       FootballMatchScore  `json:"score"`
}

type FootballMatchTeam struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
	TLA       string `json:"tla"`
	Crest     string `json:"crest"`
	Coach     MatchCoach `json:"coach"`
	LeagueRank *int      `json:"leagueRank"`
	Formation string     `json:"formation"`
	Lineup    []MatchPlayer `json:"lineup"`
	Bench     []MatchPlayer `json:"bench"`
	Statistics MatchStatistics `json:"statistics"`
}

type FootballCompetition struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Type   string `json:"type"`
	Emblem string `json:"emblem"`
}

type MatchCoach struct {
	ID          *int   `json:"id"`
	Name        string `json:"name"`
	Nationality string `json:"nationality"`
}

type MatchPlayer struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Position    string `json:"position"`
	ShirtNumber *int   `json:"shirtNumber"`
}

type MatchStatistics struct {
	CornerKicks   *int `json:"corner_kicks"`
	FreeKicks     *int `json:"free_kicks"`
	GoalKicks     *int `json:"goal_kicks"`
	Offsides      *int `json:"offsides"`
	Fouls         *int `json:"fouls"`
	BallPossession *int `json:"ball_possession"`
	Saves         *int `json:"saves"`
	ThrowIns      *int `json:"throw_ins"`
	Shots         *int `json:"shots"`
	ShotsOnGoal   *int `json:"shots_on_goal"`
	ShotsOffGoal  *int `json:"shots_off_goal"`
	YellowCards   *int `json:"yellow_cards"`
	YellowRedCards *int `json:"yellow_red_cards"`
	RedCards      *int `json:"red_cards"`
}

type MatchGoal struct {
	Minute     int              `json:"minute"`
	InjuryTime *int             `json:"injuryTime"`
	Type       string           `json:"type"`
	Team       MatchEventTeam   `json:"team"`
	Scorer     MatchEventPerson `json:"scorer"`
	Assist     *MatchEventPerson `json:"assist"`
}

type MatchBooking struct {
	Minute     int              `json:"minute"`
	InjuryTime *int             `json:"injuryTime"`
	Card       string           `json:"card"`
	Team       MatchEventTeam   `json:"team"`
	Player     MatchEventPerson `json:"player"`
}

type MatchSubstitution struct {
	Minute      int              `json:"minute"`
	InjuryTime  *int             `json:"injuryTime"`
	Team        MatchEventTeam   `json:"team"`
	PlayerOut   MatchEventPerson `json:"playerOut"`
	PlayerIn    MatchEventPerson `json:"playerIn"`
}

type MatchEventTeam struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type MatchEventPerson struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CompetitionResource struct {
	ID            int               `json:"id"`
	Name          string            `json:"name"`
	Code          string            `json:"code"`
	Type          string            `json:"type"`
	Emblem        string            `json:"emblem"`
	Area          CompetitionArea   `json:"area"`
	CurrentSeason CompetitionSeason `json:"currentSeason"`
}

type CompetitionArea struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Flag string `json:"flag"`
}

type CompetitionSeason struct {
	ID              int      `json:"id"`
	StartDate       string   `json:"startDate"`
	EndDate         string   `json:"endDate"`
	CurrentMatchday int      `json:"currentMatchday"`
	Stages          []string `json:"stages"`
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

type FlexibleValue string

func (v *FlexibleValue) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		debug.Logf("flexible value recebeu null")
		*v = ""
		return nil
	}

	var stringValue string
	if err := json.Unmarshal(data, &stringValue); err == nil {
		debug.Logf("flexible value decodificado como string valor=%s", stringValue)
		*v = FlexibleValue(stringValue)
		return nil
	}

	var intValue int
	if err := json.Unmarshal(data, &intValue); err == nil {
		debug.Logf("flexible value decodificado como int valor=%d", intValue)
		*v = FlexibleValue(strconv.Itoa(intValue))
		return nil
	}

	var floatValue float64
	if err := json.Unmarshal(data, &floatValue); err == nil {
		debug.Logf("flexible value decodificado como float valor=%f", floatValue)
		*v = FlexibleValue(strconv.FormatFloat(floatValue, 'f', -1, 64))
		return nil
	}

	return fmt.Errorf("valor flexivel invalido: %s", string(data))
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

func (s *FootballAPIService) GetCompetitions() (*CompetitionListResponse, error) {
	debug.Logf("buscando lista de competicoes")

	const cacheKey = "competitions:list"
	debug.Logf("cache key para competicoes=%s", cacheKey)

	if cached, err := s.getCachedJSON(cacheKey, &CompetitionListResponse{}); err == nil {
		response := cached.(*CompetitionListResponse)
		debug.Logf("retornando lista de competicoes do cache total=%d", len(response.Competitions))
		return response, nil
	} else if !errors.Is(err, cache.ErrCacheMiss) {
		return nil, fmt.Errorf("erro ao buscar cache de competicoes: %w", err)
	}

	var response CompetitionListResponse
	if err := s.apiGet("/competitions", nil, &response); err != nil {
		return nil, err
	}

	if err := s.cacheJSON(cacheKey, &response, competitionCacheTTL); err != nil {
		return nil, fmt.Errorf("erro ao salvar competicoes no cache: %w", err)
	}

	debug.Logf("football-data retornou %d competicoes", len(response.Competitions))
	return &response, nil
}

func (s *FootballAPIService) GetCompetition(code string) (*CompetitionResource, error) {
	code = strings.TrimSpace(strings.ToUpper(code))
	if code == "" {
		return nil, fmt.Errorf("competition code invalido")
	}

	cacheKey := fmt.Sprintf("competition:%s:detail", code)
	debug.Logf("buscando detalhe da competicao code=%s cacheKey=%s", code, cacheKey)
	if cached, err := s.getCachedJSON(cacheKey, &CompetitionResource{}); err == nil {
		response := cached.(*CompetitionResource)
		debug.Logf("retornando competicao do cache code=%s", code)
		return response, nil
	} else if !errors.Is(err, cache.ErrCacheMiss) {
		return nil, fmt.Errorf("erro ao buscar cache da competicao %s: %w", code, err)
	}

	var response CompetitionResource
	if err := s.apiGet("/competitions/"+code, nil, &response); err != nil {
		return nil, err
	}
	debug.Logf("competicao carregada code=%s nome=%s rodadaAtual=%d inicioTemporada=%s", response.Code, response.Name, response.CurrentSeason.CurrentMatchday, response.CurrentSeason.StartDate)

	if err := s.cacheJSON(cacheKey, &response, competitionCacheTTL); err != nil {
		return nil, fmt.Errorf("erro ao salvar competicao %s no cache: %w", code, err)
	}

	return &response, nil
}

func (s *FootballAPIService) GetCurrentMatchdayMatches(code string) (*CompetitionMatchesResponse, error) {
	debug.Logf("iniciando busca da rodada atual para competition=%s", code)
	competition, err := s.GetCompetition(code)
	if err != nil {
		return nil, err
	}

	if competition.CurrentSeason.CurrentMatchday <= 0 {
		return nil, fmt.Errorf("competicao %s sem rodada atual definida", competition.Code)
	}
	debug.Logf("rodada atual resolvida competition=%s matchday=%d", competition.Code, competition.CurrentSeason.CurrentMatchday)

	seasonYear, err := seasonStartYear(competition.CurrentSeason.StartDate)
	if err != nil {
		return nil, err
	}
	debug.Logf("ano da temporada resolvido competition=%s season=%s", competition.Code, seasonYear)

	cacheKey := fmt.Sprintf("competition:%s:matchday:%d", competition.Code, competition.CurrentSeason.CurrentMatchday)
	debug.Logf("cache key para jogos da rodada competition=%s key=%s", competition.Code, cacheKey)
	if cached, err := s.getCachedJSON(cacheKey, &CompetitionMatchesResponse{}); err == nil {
		response := cached.(*CompetitionMatchesResponse)
		debug.Logf("retornando jogos da rodada atual do cache code=%s matchday=%d", competition.Code, competition.CurrentSeason.CurrentMatchday)
		return response, nil
	} else if !errors.Is(err, cache.ErrCacheMiss) {
		return nil, fmt.Errorf("erro ao buscar cache dos jogos da competicao %s: %w", competition.Code, err)
	}

	params := map[string]string{
		"matchday": strconv.Itoa(competition.CurrentSeason.CurrentMatchday),
	}
	if seasonYear != "" {
		params["season"] = seasonYear
	}
	debug.Logf("parametros de busca dos jogos competition=%s params=%v", competition.Code, params)

	var response CompetitionMatchesResponse
	if err := s.apiGet("/competitions/"+competition.Code+"/matches", params, &response); err != nil {
		return nil, err
	}
	debug.Logf("filtros recebidos da API competition=%s season=%s matchday=%s status=%s", competition.Code, response.Filters.Season, response.Filters.Matchday, response.Filters.Status)

	if err := s.cacheJSON(cacheKey, &response, teamMatchesCacheTTL); err != nil {
		return nil, fmt.Errorf("erro ao salvar jogos da competicao %s no cache: %w", competition.Code, err)
	}

	debug.Logf("football-data retornou %d jogos para code=%s matchday=%d", len(response.Matches), competition.Code, competition.CurrentSeason.CurrentMatchday)
	return &response, nil
}

func (s *FootballAPIService) GetMatch(matchID int) (*FootballMatch, error) {
	if matchID <= 0 {
		return nil, fmt.Errorf("matchID invalido: %d", matchID)
	}
	debug.Logf("buscando detalhe da partida matchID=%d", matchID)

	cacheKey := fmt.Sprintf("match:v2:%d:detail", matchID)
	debug.Logf("cache key para detalhe da partida matchID=%d key=%s", matchID, cacheKey)
	if cached, err := s.getCachedJSON(cacheKey, &FootballMatch{}); err == nil {
		response := cached.(*FootballMatch)
		debug.Logf("retornando detalhe da partida do cache matchID=%d", matchID)
		return response, nil
	} else if !errors.Is(err, cache.ErrCacheMiss) {
		return nil, fmt.Errorf("erro ao buscar cache da partida %d: %w", matchID, err)
	}

	var response FootballMatch
	headers := map[string]string{
		"X-Unfold-Lineups":  "true",
		"X-Unfold-Bookings": "true",
		"X-Unfold-Subs":     "true",
		"X-Unfold-Goals":    "true",
	}
	if err := s.apiGetWithHeaders("/matches/"+strconv.Itoa(matchID), nil, headers, &response); err != nil {
		return nil, err
	}
	debug.Logf("detalhe da partida carregado matchID=%d home=%s away=%s status=%s lineupHome=%d lineupAway=%d bookings=%d subs=%d", matchID, response.HomeTeam.Name, response.AwayTeam.Name, response.Status, len(response.HomeTeam.Lineup), len(response.AwayTeam.Lineup), len(response.Bookings), len(response.Substitutions))

	if err := s.cacheJSON(cacheKey, &response, matchCacheTTL); err != nil {
		return nil, fmt.Errorf("erro ao salvar partida %d no cache: %w", matchID, err)
	}

	return &response, nil
}

func (s *FootballAPIService) apiGet(path string, params map[string]string, target any) error {
	return s.apiGetWithHeaders(path, params, nil, target)
}

func (s *FootballAPIService) apiGetWithHeaders(path string, params map[string]string, extraHeaders map[string]string, target any) error {
	endpoint, err := url.Parse(s.baseURL + path)
	if err != nil {
		return fmt.Errorf("erro ao montar endpoint da API: %w", err)
	}

	if len(params) > 0 {
		query := endpoint.Query()
		for key, value := range params {
			if strings.TrimSpace(value) != "" {
				query.Set(key, value)
			}
		}
		endpoint.RawQuery = query.Encode()
	}

	debug.Logf("chamando football-data endpoint=%s extraHeaders=%v", endpoint.String(), extraHeaders)

	req, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return fmt.Errorf("erro ao criar requisicao HTTP: %w", err)
	}

	req.Header.Set("X-Auth-Token", s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	for key, value := range extraHeaders {
		if strings.TrimSpace(value) != "" {
			req.Header.Set(key, value)
		}
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro ao chamar football-data.org: %w", err)
	}
	defer resp.Body.Close()

	debug.Logf("football-data respondeu status=%s endpoint=%s", resp.Status, endpoint.String())

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("erro ao ler resposta da API: %w", err)
	}
	debug.Logf("football-data body bytes=%d endpoint=%s", len(body), endpoint.String())

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr FootballAPIError
		if err := json.Unmarshal(body, &apiErr); err == nil && (apiErr.Message != "" || apiErr.Error != "") {
			return fmt.Errorf("erro HTTP %d da football-data.org: %s %s", resp.StatusCode, apiErr.Error, apiErr.Message)
		}
		return fmt.Errorf("erro HTTP %d da football-data.org: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("erro ao decodificar JSON da API: %w", err)
	}
	debug.Logf("json decodificado com sucesso para target=%T endpoint=%s", target, endpoint.String())

	return nil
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

func (s *FootballAPIService) getCachedJSON(key string, target any) (any, error) {
	if s.cache == nil {
		debug.Logf("cache indisponivel para key=%s", key)
		return nil, cache.ErrCacheMiss
	}

	debug.Logf("tentando ler cache key=%s", key)
	cachedValue, err := s.cache.Get(key)
	if err != nil {
		return nil, err
	}
	debug.Logf("cache bruto lido key=%s bytes=%d", key, len(cachedValue))

	if err := json.Unmarshal([]byte(cachedValue), target); err != nil {
		debug.Logf("falha ao decodificar cache key=%s, ignorando cache: %v", key, err)
		return nil, cache.ErrCacheMiss
	}

	return target, nil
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

func (s *FootballAPIService) cacheJSON(key string, value any, ttl time.Duration) error {
	if s.cache == nil {
		debug.Logf("cache indisponivel para escrita key=%s", key)
		return nil
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("erro ao serializar valor para cache: %w", err)
	}

	debug.Logf("salvando cache key=%s ttl=%s bytes=%d", key, ttl, len(payload))
	return s.cache.Set(key, string(payload), ttl)
}

func (s *FootballAPIService) teamMatchesCacheKey(teamID int) string {
	return fmt.Sprintf("team:%d:matches", teamID)
}

func seasonStartYear(startDate string) (string, error) {
	if len(startDate) < 4 {
		debug.Logf("nao foi possivel extrair ano da temporada startDate=%s", startDate)
		return "", nil
	}

	if _, err := strconv.Atoi(startDate[:4]); err != nil {
		return "", fmt.Errorf("erro ao extrair ano da temporada %q: %w", startDate, err)
	}

	debug.Logf("ano da temporada extraido startDate=%s year=%s", startDate, startDate[:4])
	return startDate[:4], nil
}
