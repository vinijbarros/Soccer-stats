package services

import (
	"fmt"

	"soccer-stats/internal/debug"
)

type TeamStats struct {
	Form         []string `json:"form"`
	AverageGoals float64  `json:"averageGoals"`
	Wins         int      `json:"wins"`
	Draws        int      `json:"draws"`
	Losses       int      `json:"losses"`
}

type HeadToHeadStats struct {
	TeamAID   int `json:"teamAId"`
	TeamBID   int `json:"teamBId"`
	TeamAWins int `json:"teamAWins"`
	TeamBWins int `json:"teamBWins"`
	Draws     int `json:"draws"`
}

func CalculateForm(teamID int, matches []FootballMatch) ([]string, error) {
	if teamID <= 0 {
		return nil, fmt.Errorf("teamID invalido: %d", teamID)
	}

	form := make([]string, 0, len(matches))

	for _, match := range matches {
		if match.Status != "FINISHED" {
			continue
		}

		result, err := resolveMatchResult(teamID, match)
		if err != nil {
			return nil, err
		}

		form = append(form, result)
	}

	debug.Logf("form calculado teamID=%d jogos=%d resultados=%v", teamID, len(form), form)

	return form, nil
}

func AverageGoals(teamID int, matches []FootballMatch) (float64, error) {
	if teamID <= 0 {
		return 0, fmt.Errorf("teamID invalido: %d", teamID)
	}

	totalGoals := 0
	finishedMatches := 0

	for _, match := range matches {
		if match.Status != "FINISHED" {
			continue
		}

		goals, err := resolveTeamGoals(teamID, match)
		if err != nil {
			return 0, err
		}

		totalGoals += goals
		finishedMatches++
	}

	if finishedMatches == 0 {
		return 0, nil
	}

	average := float64(totalGoals) / float64(finishedMatches)
	debug.Logf("media de gols teamID=%d media=%.4f jogos=%d", teamID, average, finishedMatches)
	return average, nil
}

func AverageGoalsConceded(teamID int, matches []FootballMatch) (float64, error) {
	if teamID <= 0 {
		return 0, fmt.Errorf("teamID invalido: %d", teamID)
	}

	totalGoalsConceded := 0
	finishedMatches := 0

	for _, match := range matches {
		if match.Status != "FINISHED" {
			continue
		}

		_, opponentGoals, err := resolveScorePerspective(teamID, match)
		if err != nil {
			return 0, err
		}

		totalGoalsConceded += opponentGoals
		finishedMatches++
	}

	if finishedMatches == 0 {
		return 0, nil
	}

	average := float64(totalGoalsConceded) / float64(finishedMatches)
	debug.Logf("media de gols sofridos teamID=%d media=%.4f jogos=%d", teamID, average, finishedMatches)
	return average, nil
}

func CalculateWinsDrawsLosses(teamID int, matches []FootballMatch) (wins int, draws int, losses int, err error) {
	if teamID <= 0 {
		return 0, 0, 0, fmt.Errorf("teamID invalido: %d", teamID)
	}

	for _, match := range matches {
		if match.Status != "FINISHED" {
			continue
		}

		result, resolveErr := resolveMatchResult(teamID, match)
		if resolveErr != nil {
			return 0, 0, 0, resolveErr
		}

		switch result {
		case "W":
			wins++
		case "D":
			draws++
		case "L":
			losses++
		default:
			return 0, 0, 0, fmt.Errorf("resultado invalido calculado: %s", result)
		}
	}

	debug.Logf("wins/draws/losses teamID=%d wins=%d draws=%d losses=%d", teamID, wins, draws, losses)
	return wins, draws, losses, nil
}

func BuildTeamStats(teamID int, matches []FootballMatch) (*TeamStats, error) {
	form, err := CalculateForm(teamID, matches)
	if err != nil {
		return nil, err
	}

	averageGoals, err := AverageGoals(teamID, matches)
	if err != nil {
		return nil, err
	}

	wins, draws, losses, err := CalculateWinsDrawsLosses(teamID, matches)
	if err != nil {
		return nil, err
	}

	return &TeamStats{
		Form:         form,
		AverageGoals: averageGoals,
		Wins:         wins,
		Draws:        draws,
		Losses:       losses,
	}, nil
}

func FormScore(form []string) float64 {
	if len(form) == 0 {
		return 0
	}

	total := 0.0
	for _, result := range form {
		switch result {
		case "W":
			total += 1.0
		case "D":
			total += 0.5
		case "L":
			total += 0.0
		}
	}

	return total / float64(len(form))
}

func GetHeadToHead(teamA int, teamB int, matches []FootballMatch) (*HeadToHeadStats, error) {
	if teamA <= 0 {
		return nil, fmt.Errorf("teamA invalido: %d", teamA)
	}
	if teamB <= 0 {
		return nil, fmt.Errorf("teamB invalido: %d", teamB)
	}
	if teamA == teamB {
		return nil, fmt.Errorf("teamA e teamB nao podem ser iguais: %d", teamA)
	}

	stats := &HeadToHeadStats{
		TeamAID: teamA,
		TeamBID: teamB,
	}

	for _, match := range matches {
		if match.Status != "FINISHED" {
			continue
		}

		if !isHeadToHeadMatch(teamA, teamB, match) {
			continue
		}

		result, err := resolveMatchResult(teamA, match)
		if err != nil {
			return nil, err
		}

		switch result {
		case "W":
			stats.TeamAWins++
		case "L":
			stats.TeamBWins++
		case "D":
			stats.Draws++
		default:
			return nil, fmt.Errorf("resultado invalido calculado: %s", result)
		}
	}

	return stats, nil
}

func resolveMatchResult(teamID int, match FootballMatch) (string, error) {
	teamGoals, opponentGoals, err := resolveScorePerspective(teamID, match)
	if err != nil {
		return "", err
	}

	switch {
	case teamGoals > opponentGoals:
		return "W", nil
	case teamGoals < opponentGoals:
		return "L", nil
	default:
		return "D", nil
	}
}

func resolveTeamGoals(teamID int, match FootballMatch) (int, error) {
	teamGoals, _, err := resolveScorePerspective(teamID, match)
	if err != nil {
		return 0, err
	}

	return teamGoals, nil
}

func isHeadToHeadMatch(teamA int, teamB int, match FootballMatch) bool {
	return (match.HomeTeam.ID == teamA && match.AwayTeam.ID == teamB) ||
		(match.HomeTeam.ID == teamB && match.AwayTeam.ID == teamA)
}

func resolveScorePerspective(teamID int, match FootballMatch) (int, int, error) {
	if match.Score.FullTime.Home == nil || match.Score.FullTime.Away == nil {
		return 0, 0, fmt.Errorf("placar final ausente para a partida %d", match.ID)
	}

	switch teamID {
	case match.HomeTeam.ID:
		return *match.Score.FullTime.Home, *match.Score.FullTime.Away, nil
	case match.AwayTeam.ID:
		return *match.Score.FullTime.Away, *match.Score.FullTime.Home, nil
	default:
		return 0, 0, fmt.Errorf("time %d nao encontrado na partida %d", teamID, match.ID)
	}
}
