package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type stubGenerator struct {
	values []float64
	err    error
}

func (s stubGenerator) Generate(count int, subject string) ([]float64, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.values, nil
}

func (s stubGenerator) GenerateWithSeed(count int, subject string, seed int64) ([]float64, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.values, nil
}

func TestRunCLI(t *testing.T) {
	validPrices := []float64{500.0, 2000.0, 500.0, 15000.0, 60000.0}

	tests := []struct {
		name       string
		args       []string
		gen        PriceGenerator
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "підкоманда help",
			args:       []string{"help"},
			gen:        stubGenerator{},
			wantCode:   0,
			wantStdout: "Криптовалютний ринок",
		},
		{
			name:       "підкоманда version",
			args:       []string{"version"},
			gen:        stubGenerator{},
			wantCode:   0,
			wantStdout: "crypto-market-analyzer v1.0.0",
		},
		{
			name:       "успішний analyze з --no-color та --seed",
			args:       []string{"analyze", "--count", "5", "--subject", "Bitcoin", "--seed", "42", "--no-color"},
			gen:        stubGenerator{values: validPrices},
			wantCode:   0,
			wantStdout: "ЗВІТ АНАЛІЗУ КРИПТОВАЛЮТНОГО РИНКУ: Bitcoin",
		},
		{
			name:       "порівняння зі значеннями з --compare",
			args:       []string{"analyze", "--count", "5", "--subject", "Bitcoin", "--compare", "100,2000,100"},
			gen:        stubGenerator{values: validPrices},
			wantCode:   0,
			wantStdout: "2000.00 дорівнює згенерованому значенню 2000.00",
		},
		{
			name:       "різна кількість значень для порівняння",
			args:       []string{"analyze", "--count", "5", "--subject", "Bitcoin", "--compare", "100,2000"},
			gen:        stubGenerator{values: validPrices},
			wantCode:   0,
			wantStdout: "Кількість значень різна: згенеровано 5, передано для порівняння 2",
		},
		{
			name:       "некоректне значення у --compare",
			args:       []string{"analyze", "--count", "5", "--subject", "Bitcoin", "--compare", "100,abc"},
			gen:        stubGenerator{values: validPrices},
			wantCode:   2,
			wantStderr: "некоректний --compare",
		},
		{
			name:       "відсутній обов'язковий прапорець --count",
			args:       []string{"analyze", "--subject", "Bitcoin"},
			gen:        stubGenerator{},
			wantCode:   2,
			wantStderr: "--count не вказано",
		},
		{
			name:       "некоректний count=4",
			args:       []string{"analyze", "--count", "4", "--subject", "Bitcoin"},
			gen:        stubGenerator{},
			wantCode:   2,
			wantStderr: "в межах від 5 до 100",
		},
		{
			name:       "порожній --subject після пробілів",
			args:       []string{"analyze", "--count", "5", "--subject", "   "},
			gen:        stubGenerator{},
			wantCode:   2,
			wantStderr: "не може бути порожнім",
		},
		{
			name:       "невідома підкоманда",
			args:       []string{"unknown"},
			gen:        stubGenerator{},
			wantCode:   2,
			wantStderr: "невідома підкоманда",
		},
		{
			name:       "помилка генератора повертає код 1",
			args:       []string{"analyze", "--count", "5", "--subject", "Bitcoin"},
			gen:        stubGenerator{err: errors.New("генератор недоступний")},
			wantCode:   1,
			wantStderr: "Помилка отримання даних від генератора",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			gotCode := run(tc.args, tc.gen, &stdout, &stderr)

			if gotCode != tc.wantCode {
				t.Errorf("код завершення: очікувалося %d, отримано %d (stderr: %s)", tc.wantCode, gotCode, stderr.String())
			}
			if tc.wantStdout != "" && !strings.Contains(stdout.String(), tc.wantStdout) {
				t.Errorf("stdout: очікувалося входження %q, отримано %q", tc.wantStdout, stdout.String())
			}
			if tc.wantStderr != "" && !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Errorf("stderr: очікувалося входження %q, отримано %q", tc.wantStderr, stderr.String())
			}
		})
	}
}
