package presentation

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Dmytro871/crypto-market-analyzer/analyzer"
)

func TestRenderReport(t *testing.T) {
	prices := []float64{100.0, 2000.0, 100.0, 15000.0, 60000.0}
	dataset, err := analyzer.NewCryptoPrices("Bitcoin", prices)
	if err != nil {
		t.Fatalf("помилка підготовки даних: %v", err)
	}
	report := dataset.Analyze()

	t.Run("режим без кольорів (--no-color) не містить ANSI-послідовностей", func(t *testing.T) {
		var buf bytes.Buffer
		renderer := NewRenderer(true)

		if err := renderer.RenderReport(&buf, report, dataset.Prices()); err != nil {
			t.Fatalf("неочікувана помилка рендерингу: %v", err)
		}

		out := buf.String()
		if strings.Contains(out, "\x1b[") {
			t.Errorf("у режимі noColor вивід не повинен містити ANSI-кодів, отримано: %q", out)
		}
		if !strings.Contains(out, "Bitcoin") {
			t.Errorf("очікувалася назва активу Bitcoin у виводі")
		}
		if !strings.Contains(out, "77200.00") {
			t.Errorf("очікувалася сума 77200.00 у виводі")
		}
	})
}

func TestRenderComparison(t *testing.T) {
	var buf bytes.Buffer
	renderer := NewRenderer(true)
	generated := []float64{10, 20, 30}
	compared := []float64{5, 20, 40}

	if err := renderer.RenderComparison(&buf, generated, compared); err != nil {
		t.Fatalf("неочікувана помилка рендерингу порівняння: %v", err)
	}

	out := buf.String()
	for _, want := range []string{
		"5.00 менше за згенероване значення 10.00",
		"20.00 дорівнює згенерованому значенню 20.00",
		"40.00 більше за згенероване значення 30.00",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("очікувалося входження %q у виводі: %q", want, out)
		}
	}
}
