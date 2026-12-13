package analyzer

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinCount      = 5
	MaxCount      = 100
	MaxSubjectLen = 100
	MinPriceValue = 1.0
	MaxPriceValue = 100000.0
)

// PriceCategory — власний предметний тип для категорії вартості криптовалюти.
type PriceCategory string

const (
	CategoryLow       PriceCategory = "низька"
	CategoryMedium    PriceCategory = "середня"
	CategoryHigh      PriceCategory = "висока"
	CategoryAnomalous PriceCategory = "аномально висока"
)

// CategoryStat зберігає кількість значень для конкретної категорії.
type CategoryStat struct {
	Category PriceCategory
	Count    int
}

// DuplicateStat зберігає повторювану ціну та кількість її появ.
type DuplicateStat struct {
	Price float64
	Count int
}

// CryptoPrices — структура вхідних даних (назва активу та зріз цін).
type CryptoPrices struct {
	asset  string
	prices []float64
}

// NewCryptoPrices — конструктор, що перевіряє всі інваріанти вхідних даних.
func NewCryptoPrices(asset string, prices []float64) (CryptoPrices, error) {
	cleanedAsset := strings.TrimSpace(asset)
	if cleanedAsset == "" {
		return CryptoPrices{}, errors.New("назва криптовалюти не може бути порожньою")
	}
	if len([]rune(cleanedAsset)) > MaxSubjectLen {
		return CryptoPrices{}, fmt.Errorf("назва криптовалюти перевищує %d символів", MaxSubjectLen)
	}
	if len(prices) < MinCount || len(prices) > MaxCount {
		return CryptoPrices{}, fmt.Errorf("кількість значень має бути від %d до %d, отримано %d", MinCount, MaxCount, len(prices))
	}

	copied := make([]float64, len(prices))
	for i, p := range prices {
		if p < MinPriceValue || p > MaxPriceValue {
			return CryptoPrices{}, fmt.Errorf("значення %.2f виходить за межі допустимого діапазону (%.0f–%.0f)", p, MinPriceValue, MaxPriceValue)
		}
		copied[i] = p
	}

	return CryptoPrices{
		asset:  cleanedAsset,
		prices: copied,
	}, nil
}

// Asset повертає назву криптовалюти (value receiver, не змінює стан).
func (cp CryptoPrices) Asset() string {
	return cp.asset
}

// Prices повертає копію зрізу цін для захисту внутрішнього інваріанту.
func (cp CryptoPrices) Prices() []float64 {
	res := make([]float64, len(cp.prices))
	copy(res, cp.prices)
	return res
}

// MarketReport — структура результату аналізу криптовалютного ринку.
type MarketReport struct {
	Asset             string
	Count             int
	Sum               float64
	Min               float64
	Max               float64
	Average           float64
	AboveAverage      []float64
	AboveAverageCount int
	AboveAverageSum   float64
	Categories        []CategoryStat
	Duplicates        []DuplicateStat
}

// Analyze виконує повний аналіз набору цін (value receiver).
func (cp CryptoPrices) Analyze() MarketReport {
	sum, minVal, maxVal := cp.calculateStats()
	avg := sum / float64(len(cp.prices))
	aboveAvg, aboveAvgSum := cp.findAboveAverage(avg)

	return MarketReport{
		Asset:             cp.asset,
		Count:             len(cp.prices),
		Sum:               sum,
		Min:               minVal,
		Max:               maxVal,
		Average:           avg,
		AboveAverage:      aboveAvg,
		AboveAverageCount: len(aboveAvg),
		AboveAverageSum:   aboveAvgSum,
		Categories:        cp.countCategories(),
		Duplicates:        cp.findDuplicates(),
	}
}

func (cp CryptoPrices) calculateStats() (sum, minVal, maxVal float64) {
	minVal = cp.prices[0]
	maxVal = cp.prices[0]

	for _, v := range cp.prices {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	return sum, minVal, maxVal
}

func (cp CryptoPrices) findAboveAverage(avg float64) ([]float64, float64) {
	var above []float64
	var aboveSum float64
	for _, v := range cp.prices {
		if v > avg {
			above = append(above, v)
			aboveSum += v
		}
	}
	return above, aboveSum
}

func classifyPrice(value float64) PriceCategory {
	switch {
	case value <= 999.9:
		return CategoryLow
	case value <= 9999.9:
		return CategoryMedium
	case value <= 49999.9:
		return CategoryHigh
	default:
		return CategoryAnomalous
	}
}
func (cp CryptoPrices) countCategories() []CategoryStat {
	counts := map[PriceCategory]int{
		CategoryLow:       0,
		CategoryMedium:    0,
		CategoryHigh:      0,
		CategoryAnomalous: 0,
	}

	for _, v := range cp.prices {
		cat := classifyPrice(v)
		counts[cat]++
	}

	return []CategoryStat{
		{Category: CategoryLow, Count: counts[CategoryLow]},
		{Category: CategoryMedium, Count: counts[CategoryMedium]},
		{Category: CategoryHigh, Count: counts[CategoryHigh]},
		{Category: CategoryAnomalous, Count: counts[CategoryAnomalous]},
	}
}

func (cp CryptoPrices) findDuplicates() []DuplicateStat {
	freq := make(map[float64]int)
	for _, v := range cp.prices {
		freq[v]++
	}

	seen := make(map[float64]bool)
	var duplicates []DuplicateStat

	for _, v := range cp.prices {
		if freq[v] > 1 && !seen[v] {
			duplicates = append(duplicates, DuplicateStat{
				Price: v,
				Count: freq[v],
			})
			seen[v] = true
		}
	}
	return duplicates
}
