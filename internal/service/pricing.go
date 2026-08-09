package service

import "math"

func CalculateCost(purchasePricePerTon, tareKg, grossKg, availableTons float64) float64 {
	net := grossKg - tareKg
	if net <= 0 {
		return 0
	}
	density := net / 1000.0
	margin := determineMargin(availableTons)
	pricePerTon := purchasePricePerTon * (1 + margin)
	return math.Round(pricePerTon*density*100) / 100
}

func determineMargin(availableTons float64) float64 {
	if availableTons <= 20 {
		return 0.20
	}
	if availableTons <= 50 {
		return 0.15
	}
	if availableTons <= 100 {
		return 0.10
	}
	return 0.05
}
