package analyzer

import (
	"math"
	"reflect"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestCryptoPricesAnalyze(t *testing.T) {
	tests := []struct {
		name           string
		asset          string
		prices         []float64
		wantErr        bool
		wantSum        float64
		wantMin        float64
		wantMax        float64
		wantAvg        float64
		wantAboveCount int
		wantAboveSum   float64
		wantCategories []CategoryStat
		wantDuplicates []DuplicateStat
	}{
		{
			name:    "коректний статичний набір з повторами",
			asset:   "Bitcoin",
			prices:  []float64{500.0, 2000.0, 500.0, 15000.0, 60000.0},
			wantErr: false,
			// Ручний розрахунок:
			// Сума = 500 + 2000 + 500 + 15000 + 60000 = 78000.0
			// Мін = 500.0, Макс = 60000.0
			// Середнє = 78000 / 5 = 15600.0
			// Вище середнього (> 15600.0): тільки 60000.0 -> кількість 1, сума 60000.0
			wantSum:        78000.0,
			wantMin:        500.0,
			wantMax:        60000.0,
			wantAvg:        15600.0,
			wantAboveCount: 1,
			wantAboveSum:   60000.0,
			wantCategories: []CategoryStat{
				{Category: CategoryLow, Count: 2},
				{Category: CategoryMedium, Count: 1},
				{Category: CategoryHigh, Count: 1},
				{Category: CategoryAnomalous, Count: 1},
			},
			wantDuplicates: []DuplicateStat{
				{Price: 500.0, Count: 2},
			},
		},
		{
			name:    "граничні значення категорій без повторів",
			asset:   "Ethereum",
			prices:  []float64{1.0, 999.9, 1000.0, 9999.9, 10000.0, 49999.9, 50000.0, 100000.0},
			wantErr: false,
			// Сума = 221999.7, Середнє = 221999.7 / 8 = 27749.9625
			// Вище середнього (> 27749.9625): 49999.9, 50000.0, 100000.0 -> кількість 3, сума 199999.9
			wantSum:        222000.7,
			wantMin:        1.0,
			wantMax:        100000.0,
			wantAvg:        27750.0875,
			wantAboveCount: 3,
			wantAboveSum:   199999.9,
			wantCategories: []CategoryStat{
				{Category: CategoryLow, Count: 2},       // 1.0, 999.9
				{Category: CategoryMedium, Count: 2},    // 1000.0, 9999.9
				{Category: CategoryHigh, Count: 2},      // 10000.0, 49999.9
				{Category: CategoryAnomalous, Count: 2}, // 50000.0, 100000.0
			},
			wantDuplicates: nil,
		},
		{
			name:    "порожній або недостатній набір (менше 5)",
			asset:   "Solana",
			prices:  []float64{100.0, 200.0, 300.0, 400.0},
			wantErr: true,
		},
		{
			name:    "порожній зріз",
			asset:   "Solana",
			prices:  []float64{},
			wantErr: true,
		},
		{
			name:    "значення нижче мінімальної межі (0.99)",
			asset:   "Cardano",
			prices:  []float64{0.99, 10.0, 20.0, 30.0, 40.0},
			wantErr: true,
		},
		{
			name:    "значення вище максимальної межі (100000.01)",
			asset:   "Bitcoin",
			prices:  []float64{100.0, 200.0, 300.0, 400.0, 100000.01},
			wantErr: true,
		},
		{
			name:    "порожня назва криптовалюти",
			asset:   "   ",
			prices:  []float64{10.0, 20.0, 30.0, 40.0, 50.0},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dataset, err := NewCryptoPrices(tc.asset, tc.prices)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалася помилка, але отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка конструктора: %v", err)
			}

			report := dataset.Analyze()

			if !almostEqual(report.Sum, tc.wantSum) {
				t.Errorf("Sum: очікувалося %.4f, отримано %.4f", tc.wantSum, report.Sum)
			}
			if !almostEqual(report.Min, tc.wantMin) {
				t.Errorf("Min: очікувалося %.4f, отримано %.4f", tc.wantMin, report.Min)
			}
			if !almostEqual(report.Max, tc.wantMax) {
				t.Errorf("Max: очікувалося %.4f, отримано %.4f", tc.wantMax, report.Max)
			}
			if !almostEqual(report.Average, tc.wantAvg) {
				t.Errorf("Average: очікувалося %.4f, отримано %.4f", tc.wantAvg, report.Average)
			}
			if report.AboveAverageCount != tc.wantAboveCount {
				t.Errorf("AboveAverageCount: очікувалося %d, отримано %d", tc.wantAboveCount, report.AboveAverageCount)
			}
			if !almostEqual(report.AboveAverageSum, tc.wantAboveSum) {
				t.Errorf("AboveAverageSum: очікувалося %.4f, отримано %.4f", tc.wantAboveSum, report.AboveAverageSum)
			}
			if !reflect.DeepEqual(report.Categories, tc.wantCategories) {
				t.Errorf("Categories: очікувалося %+v, отримано %+v", tc.wantCategories, report.Categories)
			}
			if !reflect.DeepEqual(report.Duplicates, tc.wantDuplicates) {
				t.Errorf("Duplicates: очікувалося %+v, отримано %+v", tc.wantDuplicates, report.Duplicates)
			}
		})
	}
}

func TestCryptoPricesImmutability(t *testing.T) {
	input := []float64{10.0, 20.0, 30.0, 40.0, 50.0}
	dataset, err := NewCryptoPrices("Toncoin", input)
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}

	// Зміна вихідного зрізу не повинна впливати на внутрішній стан структури
	input[0] = 99999.0
	got := dataset.Prices()
	if got[0] != 10.0 {
		t.Errorf("інваріант порушено: очікувалося 10.0, отримано %.2f", got[0])
	}
}
