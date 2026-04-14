package services

import (
	"fmt"
	"math"

	"soccer-stats/internal/debug"
)

const (
	formWeight    = 0.4
	attackWeight  = 0.3
	defenseWeight = 0.3
)

type TeamStrengthInput struct {
	Form    float64 `json:"form"`
	Attack  float64 `json:"attack"`
	Defense float64 `json:"defense"`
}

type MatchPrediction struct {
	TeamAStrength    float64 `json:"teamAStrength"`
	TeamBStrength    float64 `json:"teamBStrength"`
	DrawStrength     float64 `json:"drawStrength"`
	TeamAWinProb     float64 `json:"teamAWinProbability"`
	DrawProb         float64 `json:"drawProbability"`
	TeamBWinProb     float64 `json:"teamBWinProbability"`
}

type TeamPredictionMetrics struct {
	TeamID           int      `json:"teamId"`
	Form             []string `json:"form"`
	FormScore        float64  `json:"formScore"`
	AverageGoals     float64  `json:"averageGoals"`
	AverageConceded  float64  `json:"averageConcededGoals"`
	AttackStrength   float64  `json:"attackStrength"`
	DefenseStrength  float64  `json:"defenseStrength"`
	CalculatedWeight float64  `json:"calculatedWeight"`
}

type MatchPredictionResponse struct {
	TeamA      TeamPredictionMetrics `json:"teamA"`
	TeamB      TeamPredictionMetrics `json:"teamB"`
	Prediction MatchPrediction       `json:"prediction"`
}

func CalculateTeamStrength(form float64, attack float64, defense float64) float64 {
	return (form * formWeight) + (attack * attackWeight) + (defense * defenseWeight)
}

func WinProbability(teamA TeamStrengthInput, teamB TeamStrengthInput) (*MatchPrediction, error) {
	if err := validateStrengthInput(teamA); err != nil {
		return nil, fmt.Errorf("teamA invalido: %w", err)
	}
	if err := validateStrengthInput(teamB); err != nil {
		return nil, fmt.Errorf("teamB invalido: %w", err)
	}

	teamAStrength := CalculateTeamStrength(teamA.Form, teamA.Attack, teamA.Defense)
	teamBStrength := CalculateTeamStrength(teamB.Form, teamB.Attack, teamB.Defense)
	drawStrength := calculateDrawStrength(teamAStrength, teamBStrength)
	debug.Logf("forcas calculadas teamA=%.4f teamB=%.4f draw=%.4f", teamAStrength, teamBStrength, drawStrength)

	teamAExp := math.Exp(teamAStrength)
	drawExp := math.Exp(drawStrength)
	teamBExp := math.Exp(teamBStrength)
	denominator := teamAExp + drawExp + teamBExp
	if denominator == 0 {
		return nil, fmt.Errorf("nao foi possivel calcular softmax: denominador zerado")
	}

	return &MatchPrediction{
		TeamAStrength: teamAStrength,
		TeamBStrength: teamBStrength,
		DrawStrength:  drawStrength,
		TeamAWinProb:  teamAExp / denominator,
		DrawProb:      drawExp / denominator,
		TeamBWinProb:  teamBExp / denominator,
	}, nil
}

func BuildPredictionFromMatches(teamAID int, teamAMatches []FootballMatch, teamBID int, teamBMatches []FootballMatch) (*MatchPredictionResponse, error) {
	debug.Logf("montando previsao teamA=%d teamB=%d", teamAID, teamBID)
	teamAMetrics, err := buildTeamPredictionMetrics(teamAID, teamAMatches)
	if err != nil {
		return nil, fmt.Errorf("erro ao calcular metricas do timeA: %w", err)
	}

	teamBMetrics, err := buildTeamPredictionMetrics(teamBID, teamBMatches)
	if err != nil {
		return nil, fmt.Errorf("erro ao calcular metricas do timeB: %w", err)
	}

	prediction, err := WinProbability(
		TeamStrengthInput{
			Form:    teamAMetrics.FormScore,
			Attack:  teamAMetrics.AttackStrength,
			Defense: teamAMetrics.DefenseStrength,
		},
		TeamStrengthInput{
			Form:    teamBMetrics.FormScore,
			Attack:  teamBMetrics.AttackStrength,
			Defense: teamBMetrics.DefenseStrength,
		},
	)
	if err != nil {
		return nil, err
	}

	teamAMetrics.CalculatedWeight = prediction.TeamAStrength
	teamBMetrics.CalculatedWeight = prediction.TeamBStrength

	return &MatchPredictionResponse{
		TeamA:      *teamAMetrics,
		TeamB:      *teamBMetrics,
		Prediction: *prediction,
	}, nil
}

func validateStrengthInput(input TeamStrengthInput) error {
	if math.IsNaN(input.Form) || math.IsInf(input.Form, 0) {
		return fmt.Errorf("form invalido")
	}
	if math.IsNaN(input.Attack) || math.IsInf(input.Attack, 0) {
		return fmt.Errorf("attack invalido")
	}
	if math.IsNaN(input.Defense) || math.IsInf(input.Defense, 0) {
		return fmt.Errorf("defense invalido")
	}

	return nil
}

func buildTeamPredictionMetrics(teamID int, matches []FootballMatch) (*TeamPredictionMetrics, error) {
	form, err := CalculateForm(teamID, matches)
	if err != nil {
		return nil, err
	}

	averageGoals, err := AverageGoals(teamID, matches)
	if err != nil {
		return nil, err
	}

	averageConceded, err := AverageGoalsConceded(teamID, matches)
	if err != nil {
		return nil, err
	}

	formScore := FormScore(form)
	attackStrength := averageGoals
	defenseStrength := 1 / (1 + averageConceded)
	debug.Logf("metricas teamID=%d formScore=%.4f attack=%.4f defense=%.4f", teamID, formScore, attackStrength, defenseStrength)

	return &TeamPredictionMetrics{
		TeamID:          teamID,
		Form:            form,
		FormScore:       formScore,
		AverageGoals:    averageGoals,
		AverageConceded: averageConceded,
		AttackStrength:  attackStrength,
		DefenseStrength: defenseStrength,
	}, nil
}

func calculateDrawStrength(teamAStrength float64, teamBStrength float64) float64 {
	diff := math.Abs(teamAStrength - teamBStrength)
	return 1 - diff
}
