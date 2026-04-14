package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const (
	baseURL         = "https://api.football-data.org/v4"
	competitionCode = "BSA"
	defaultAPIToken = "d52123fcd31e4323abaab33e4034e3c2"
)

type apiError struct {
	Message string `json:"message"`
	Error   string `json:"error"`
}

type competitionResponse struct {
	Name          string        `json:"name"`
	Code          string        `json:"code"`
	CurrentSeason currentSeason `json:"currentSeason"`
}

type currentSeason struct {
	StartDate       string `json:"startDate"`
	EndDate         string `json:"endDate"`
	CurrentMatchday int    `json:"currentMatchday"`
}

type standingsResponse struct {
	Standings []standing `json:"standings"`
}

type standing struct {
	Type  string     `json:"type"`
	Table []tableRow `json:"table"`
}

type tableRow struct {
	Position       int  `json:"position"`
	Team           team `json:"team"`
	Points         int  `json:"points"`
	PlayedGames    int  `json:"playedGames"`
	Won            int  `json:"won"`
	Draw           int  `json:"draw"`
	Lost           int  `json:"lost"`
	GoalDifference int  `json:"goalDifference"`
}

type matchesResponse struct {
	Matches []match `json:"matches"`
}

type match struct {
	UTCTime  string     `json:"utcDate"`
	Status   string     `json:"status"`
	HomeTeam team       `json:"homeTeam"`
	AwayTeam team       `json:"awayTeam"`
	Score    matchScore `json:"score"`
}

type team struct {
	ShortName string `json:"shortName"`
}

type matchScore struct {
	FullTime fullTimeScore `json:"fullTime"`
}

type fullTimeScore struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

func debugf(format string, args ...any) {
	fmt.Printf("[DEBUG] "+format+"\n", args...)
}

func apiToken() string {
	if token := strings.TrimSpace(os.Getenv("FOOTBALL_DATA_API_TOKEN")); token != "" {
		debugf("usando token da variavel de ambiente FOOTBALL_DATA_API_TOKEN")
		return token
	}
	debugf("usando token padrao embutido no codigo")
	return defaultAPIToken
}

func apiGet(path string, params map[string]string, target any) error {
	endpoint, err := url.Parse(baseURL + path)
	if err != nil {
		return fmt.Errorf("erro ao montar URL %s: %w", path, err)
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

	debugf("preparando requisicao GET %s", endpoint.String())
	if len(params) > 0 {
		debugf("parametros enviados: %v", params)
	}

	req, err := http.NewRequest(http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return fmt.Errorf("erro ao criar requisicao para %s: %w", endpoint.String(), err)
	}

	req.Header.Set("X-Auth-Token", apiToken())
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro de conexao ao acessar %s: %w", endpoint.String(), err)
	}
	defer resp.Body.Close()

	debugf("resposta recebida: status=%d %s", resp.StatusCode, resp.Status)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("erro ao ler resposta de %s: %w", endpoint.String(), err)
	}

	debugf("corpo recebido com %d bytes", len(body))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr apiError
		if json.Unmarshal(body, &apiErr) == nil && (apiErr.Message != "" || apiErr.Error != "") {
			return fmt.Errorf("erro HTTP %d ao acessar %s: %s %s", resp.StatusCode, endpoint.String(), apiErr.Error, apiErr.Message)
		}
		return fmt.Errorf("erro HTTP %d ao acessar %s: %s", resp.StatusCode, endpoint.String(), strings.TrimSpace(string(body)))
	}

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("erro ao decodificar resposta de %s: %w", endpoint.String(), err)
	}

	debugf("JSON decodificado com sucesso para %T", target)

	return nil
}

func getCompetition() (competitionResponse, error) {
	debugf("buscando dados da competicao %s", competitionCode)
	var competition competitionResponse
	err := apiGet("/competitions/"+competitionCode, nil, &competition)
	if err == nil {
		debugf("competicao carregada: nome=%s codigo=%s", competition.Name, competition.Code)
	}
	return competition, err
}

func getStandings(season *int) (standingsResponse, error) {
	params := map[string]string{}
	if season != nil {
		params["season"] = strconv.Itoa(*season)
	}

	var standings standingsResponse
	debugf("buscando classificacao da competicao %s", competitionCode)
	err := apiGet("/competitions/"+competitionCode+"/standings", params, &standings)
	if err == nil {
		debugf("classificacao carregada: %d blocos de standings", len(standings.Standings))
	}
	return standings, err
}

func getMatches(season *int, status string, limit *int) (matchesResponse, error) {
	params := map[string]string{}
	if season != nil {
		params["season"] = strconv.Itoa(*season)
	}
	if strings.TrimSpace(status) != "" {
		params["status"] = status
	}
	if limit != nil {
		params["limit"] = strconv.Itoa(*limit)
	}

	var matches matchesResponse
	debugf("buscando partidas: status=%s", status)
	err := apiGet("/competitions/"+competitionCode+"/matches", params, &matches)
	if err == nil {
		debugf("partidas carregadas: %d jogos", len(matches.Matches))
	}
	return matches, err
}

func truncate(text string, size int) string {
	runes := []rune(text)
	if len(runes) <= size {
		return text
	}
	return string(runes[:size])
}

func formatStandingsTable(payload standingsResponse) string {
	if len(payload.Standings) == 0 {
		debugf("nenhuma classificacao encontrada para formatacao")
		return "Nenhuma classificacao encontrada."
	}

	selected := payload.Standings[0]
	for _, standing := range payload.Standings {
		if standing.Type == "TOTAL" {
			selected = standing
			break
		}
	}

	debugf("formatando tabela de classificacao com %d linhas", len(selected.Table))

	lines := []string{}
	header := fmt.Sprintf("%-4s%-26s%5s%5s%4s%4s%4s%5s", "Pos", "Time", "Pts", "PJ", "V", "E", "D", "SG")
	lines = append(lines, header)
	lines = append(lines, strings.Repeat("-", len(header)))

	for _, row := range selected.Table {
		teamName := truncate(row.Team.ShortName, 25)
		lines = append(lines, fmt.Sprintf(
			"%-4d%-26s%5d%5d%4d%4d%4d%5d",
			row.Position,
			teamName,
			row.Points,
			row.PlayedGames,
			row.Won,
			row.Draw,
			row.Lost,
			row.GoalDifference,
		))
	}

	return strings.Join(lines, "\n")
}

func formatMatches(payload matchesResponse, title string, maxItems int) string {
	if len(payload.Matches) == 0 {
		debugf("nenhuma partida encontrada para %s", title)
		return title + "\nNenhuma partida encontrada."
	}

	limit := maxItems
	if len(payload.Matches) < limit {
		limit = len(payload.Matches)
	}

	debugf("formatando %d partidas para %s", limit, title)

	lines := []string{title}
	for _, match := range payload.Matches[:limit] {
		result := "x"
		if match.Score.FullTime.Home != nil && match.Score.FullTime.Away != nil {
			result = fmt.Sprintf("%d x %d", *match.Score.FullTime.Home, *match.Score.FullTime.Away)
		}

		lines = append(lines, fmt.Sprintf(
			"- %s | %s %s %s | %s",
			match.UTCTime,
			match.HomeTeam.ShortName,
			result,
			match.AwayTeam.ShortName,
			match.Status,
		))
	}

	return strings.Join(lines, "\n")
}

func extractSeasonStartYear(startDate string) (*int, error) {
	if len(startDate) < 4 {
		debugf("startDate vazio ou invalido: %q", startDate)
		return nil, nil
	}

	year, err := strconv.Atoi(startDate[:4])
	if err != nil {
		return nil, fmt.Errorf("erro ao converter temporada %q: %w", startDate, err)
	}
	debugf("temporada extraida do startDate %s: %d", startDate, year)
	return &year, nil
}

func main() {
	debugf("inicio da execucao do programa")

	competition, err := getCompetition()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	season, err := extractSeasonStartYear(competition.CurrentSeason.StartDate)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	debugf("imprimindo resumo da competicao")

	fmt.Printf("Competicao: %s (%s)\n", competition.Name, competition.Code)
	if competition.CurrentSeason.StartDate != "" {
		fmt.Printf(
			"Temporada atual: %s ate %s | rodada atual: %d\n",
			competition.CurrentSeason.StartDate,
			competition.CurrentSeason.EndDate,
			competition.CurrentSeason.CurrentMatchday,
		)
	}
	fmt.Println()

	standings, err := getStandings(season)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	debugf("imprimindo classificacao")
	fmt.Println("Classificacao da Serie A")
	fmt.Println(formatStandingsTable(standings))
	fmt.Println()

	recentMatches, err := getMatches(season, "FINISHED", nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	debugf("imprimindo ultimos resultados")
	fmt.Println(formatMatches(recentMatches, "Ultimos resultados", 5))
	fmt.Println()

	upcomingMatches, err := getMatches(season, "SCHEDULED", nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	debugf("imprimindo proximos jogos")
	fmt.Println(formatMatches(upcomingMatches, "Proximos jogos", 5))
	debugf("execucao finalizada")
}
