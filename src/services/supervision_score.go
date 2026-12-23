package services

import (
	"sort"

	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
)

// calculateFinalScore menghitung skor akhir dari komponen yang benar-benar dinilai.
// final_score = (SUM(score) / SUM(weight komponen yang dinilai)) * 100.
func calculateFinalScore(scores []models.SupervisionScore, components []models.Component) (float64, error) {
	weights := make(map[uuid.UUID]float64, len(components))
	for _, component := range components {
		weights[component.ID] = component.Weight
	}

	var totalScore, totalWeight float64
	for _, score := range scores {
		weight, ok := weights[score.ComponentID]
		if !ok {
			continue
		}

		totalScore += score.Score
		totalWeight += weight
	}

	if totalWeight <= 0 {
		return 0, helper.BadRequest("Total bobot komponen yang dinilai harus lebih dari 0")
	}

	return totalScore / totalWeight * 100, nil
}

// matchRubric memilih rubrik untuk skor akhir.
// Skor yang jatuh di celah antar rentang tetap dipetakan ke rubrik terdekat, tidak pernah NULL.
func matchRubric(score float64, rubrics []models.Rubric) (*models.Rubric, error) {
	active := make([]models.Rubric, 0, len(rubrics))
	for _, rubric := range rubrics {
		if rubric.IsActive {
			active = append(active, rubric)
		}
	}

	if len(active) == 0 {
		return nil, helper.BadRequest("Belum ada rubrik aktif")
	}

	sort.Slice(active, func(i, j int) bool {
		return active[i].MinScore < active[j].MinScore
	})

	for i := range active {
		if score >= active[i].MinScore && score <= active[i].MaxScore {
			return &active[i], nil
		}
	}

	best := &active[0]
	bestDistance := rubricDistance(score, best)
	for i := 1; i < len(active); i++ {
		distance := rubricDistance(score, &active[i])
		if distance < bestDistance {
			best = &active[i]
			bestDistance = distance
		}
	}

	return best, nil
}

func rubricDistance(score float64, rubric *models.Rubric) float64 {
	if score < rubric.MinScore {
		return rubric.MinScore - score
	}
	if score > rubric.MaxScore {
		return score - rubric.MaxScore
	}

	return 0
}
