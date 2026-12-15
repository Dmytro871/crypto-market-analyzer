package presentation

import (
	"fmt"
	"io"
	"strings"

	"github.com/Dmytro871/crypto-market-analyzer/analyzer"
	"github.com/charmbracelet/lipgloss"
)

// Renderer відповідає за форматування звіту аналізу у переданий io.Writer.
type Renderer struct {
	noColor bool
}

// NewRenderer створює компонент представлення з урахуванням режиму кольорів.
func NewRenderer(noColor bool) Renderer {
	return Renderer{noColor: noColor}
}

// RenderReport виводить відформатований звіт про аналіз цін криптовалюти.
func (r Renderer) RenderReport(w io.Writer, report analyzer.MarketReport, prices []float64) error {
	titleStyle := lipgloss.NewStyle().Bold(true)
	sectionStyle := lipgloss.NewStyle().Bold(true)
	accentStyle := lipgloss.NewStyle()
	mutedStyle := lipgloss.NewStyle()

	if !r.noColor {
		titleStyle = titleStyle.
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62")).
			Padding(0, 1)
		sectionStyle = sectionStyle.Foreground(lipgloss.Color("39"))
		accentStyle = accentStyle.Foreground(lipgloss.Color("42")).Bold(true)
		mutedStyle = mutedStyle.Foreground(lipgloss.Color("244"))
	}

	var b strings.Builder

	header := fmt.Sprintf("ЗВІТ АНАЛІЗУ КРИПТОВАЛЮТНОГО РИНКУ: %s", report.Asset)
	b.WriteString(titleStyle.Render(header))
	b.WriteString("\n\n")

	b.WriteString(sectionStyle.Render("1. Згенеровані ціни:"))
	b.WriteByte('\n')
	priceStrs := make([]string, len(prices))
	for i, p := range prices {
		priceStrs[i] = fmt.Sprintf("%.2f", p)
	}
	b.WriteString("   ")
	b.WriteString(strings.Join(priceStrs, ", "))
	b.WriteString("\n\n")

	b.WriteString(sectionStyle.Render("2. Основна статистика:"))
	b.WriteByte('\n')
	fmt.Fprintf(&b, "   %-35s %s\n", "Кількість значень:", accentStyle.Render(fmt.Sprintf("%d", report.Count)))
	fmt.Fprintf(&b, "   %-35s %s\n", "Сума значень:", accentStyle.Render(fmt.Sprintf("%.2f", report.Sum)))
	fmt.Fprintf(&b, "   %-35s %s\n", "Мінімальне значення:", accentStyle.Render(fmt.Sprintf("%.2f", report.Min)))
	fmt.Fprintf(&b, "   %-35s %s\n", "Максимальне значення:", accentStyle.Render(fmt.Sprintf("%.2f", report.Max)))
	fmt.Fprintf(&b, "   %-35s %s\n", "Середнє значення:", accentStyle.Render(fmt.Sprintf("%.2f", report.Average)))
	fmt.Fprintf(&b, "   %-35s %s\n", "Кількість вище середнього:", accentStyle.Render(fmt.Sprintf("%d", report.AboveAverageCount)))
	fmt.Fprintf(&b, "   %-35s %s\n\n", "Сума вище середнього:", accentStyle.Render(fmt.Sprintf("%.2f", report.AboveAverageSum)))

	b.WriteString(sectionStyle.Render("3. Розподіл за ціновими категоріями:"))
	b.WriteByte('\n')
	for _, c := range report.Categories {
		fmt.Fprintf(&b, "   %-22s %s\n", string(c.Category)+":", accentStyle.Render(fmt.Sprintf("%d", c.Count)))
	}
	b.WriteByte('\n')

	b.WriteString(sectionStyle.Render("4. Повторювані значення:"))
	b.WriteByte('\n')
	if len(report.Duplicates) == 0 {
		b.WriteString("   ")
		b.WriteString(mutedStyle.Render("Повторюваних значень не знайдено."))
		b.WriteByte('\n')
	} else {
		for _, d := range report.Duplicates {
			fmt.Fprintf(&b, "   • %.2f зустрічається %d раз(и)\n", d.Price, d.Count)
		}
	}

	_, err := io.WriteString(w, b.String())
	return err
}

// RenderComparison виводить порівняння переданих значень зі згенерованими за індексами.
func (r Renderer) RenderComparison(w io.Writer, generated, compared []float64) error {
	var b strings.Builder
	b.WriteString("5. Порівняння зі згенерованими значеннями:\n")
	if len(generated) != len(compared) {
		fmt.Fprintf(&b, "   Кількість значень різна: згенеровано %d, передано для порівняння %d. Порівнюються перші %d пар.\n",
			len(generated), len(compared), min(len(generated), len(compared)))
	}

	pairCount := min(len(generated), len(compared))
	for i := 0; i < pairCount; i++ {
		var relation string
		switch {
		case compared[i] < generated[i]:
			relation = "менше за згенероване значення"
		case compared[i] > generated[i]:
			relation = "більше за згенероване значення"
		default:
			relation = "дорівнює згенерованому значенню"
		}
		fmt.Fprintf(&b, "   Значення %d: %.2f %s %.2f\n", i+1, compared[i], relation, generated[i])
	}

	_, err := io.WriteString(w, b.String())
	return err
}
