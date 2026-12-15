package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/Dmytro871/crypto-market-analyzer/analyzer"
	"github.com/Dmytro871/crypto-market-analyzer/presentation"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/cryptomarket"
)

const (
	appName     = "crypto-market-analyzer"
	appVersion  = "1.0.0"
	variantInfo = "Варіант: Криптовалютний ринок (cryptomarket)"
)

// PriceGenerator — малий інтерфейс джерела даних для інверсії залежностей та тестування.
type PriceGenerator interface {
	Generate(count int, subject string) ([]float64, error)
	GenerateWithSeed(count int, subject string, seed int64) ([]float64, error)
}

type cryptoMarketSource struct{}

func (cryptoMarketSource) Generate(count int, subject string) ([]float64, error) {
	return cryptomarket.Generate(count, subject)
}

func (cryptoMarketSource) GenerateWithSeed(count int, subject string, seed int64) ([]float64, error) {
	return cryptomarket.GenerateWithSeed(count, subject, seed)
}

func main() {
	code := run(os.Args[1:], cryptoMarketSource{}, os.Stdout, os.Stderr)
	os.Exit(code)
}

func run(args []string, gen PriceGenerator, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду. Використовуйте: analyze, help або version.")
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда help не приймає додаткових аргументів.")
			return 2
		}
		printUsage(stdout)
		return 0

	case "version", "-v", "--version":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда version не приймає додаткових аргументів.")
			return 2
		}
		fmt.Fprintf(stdout, "%s v%s (%s)\n", appName, appVersion, variantInfo)
		return 0

	case "analyze":
		return runAnalyze(args[1:], gen, stdout, stderr)

	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runAnalyze(args []string, gen PriceGenerator, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		count   int
		subject string
		seed    int64
		noColor bool
		compare string
	)

	fs.IntVar(&count, "count", 0, "Кількість значень для генерації (від 5 до 100, обов'язковий)")
	fs.StringVar(&subject, "subject", "", "Назва криптовалюти (непорожній рядок до 100 символів, обов'язковий)")
	fs.Int64Var(&seed, "seed", 0, "Зерно генератора для відтворюваності (необов'язковий)")
	fs.BoolVar(&noColor, "no-color", false, "Вимкнути кольорове ANSI-оформлення виводу")
	fs.StringVar(&compare, "compare", "", "Значення через кому для порівняння зі згенерованими (необов'язковий)")

	fs.Usage = func() {
		fmt.Fprintf(stderr, "Використання: %s analyze --count <5..100> --subject <назва> [--seed <число>] [--no-color] [--compare <значення1,значення2,...>]\n\nПараметри:\n", appName)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: виявлено зайві позиційні аргументи: %v\n", fs.Args())
		return 2
	}

	provided := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})

	if !provided["count"] {
		fmt.Fprintln(stderr, "Помилка аргументів: обов'язковий прапорець --count не вказано.")
		return 2
	}
	if !provided["subject"] {
		fmt.Fprintln(stderr, "Помилка аргументів: обов'язковий прапорець --subject не вказано.")
		return 2
	}

	if count < analyzer.MinCount || count > analyzer.MaxCount {
		fmt.Fprintf(stderr, "Помилка аргументів: --count має бути в межах від %d до %d (отримано %d).\n", analyzer.MinCount, analyzer.MaxCount, count)
		return 2
	}

	cleanedSubject := strings.TrimSpace(subject)
	if cleanedSubject == "" {
		fmt.Fprintln(stderr, "Помилка аргументів: --subject не може бути порожнім або складатися лише з пробілів.")
		return 2
	}
	if len([]rune(cleanedSubject)) > analyzer.MaxSubjectLen {
		fmt.Fprintf(stderr, "Помилка аргументів: довжина --subject перевищує %d символів.\n", analyzer.MaxSubjectLen)
		return 2
	}

	var compareValues []float64
	if provided["compare"] {
		var err error
		compareValues, err = parseCompareValues(compare)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка аргументів: некоректний --compare: %v.\n", err)
			return 2
		}
	}

	var (
		values []float64
		err    error
	)
	if provided["seed"] {
		values, err = gen.GenerateWithSeed(count, cleanedSubject, seed)
	} else {
		values, err = gen.Generate(count, cleanedSubject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка отримання даних від генератора: %v\n", err)
		return 1
	}

	dataset, err := analyzer.NewCryptoPrices(cleanedSubject, values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка валідації даних аналізатором: %v\n", err)
		return 1
	}

	report := dataset.Analyze()

	renderer := presentation.NewRenderer(noColor)
	if err := renderer.RenderReport(stdout, report, dataset.Prices()); err != nil {
		fmt.Fprintf(stderr, "Помилка виведення звіту: %v\n", err)
		return 1
	}
	if provided["compare"] {
		if err := renderer.RenderComparison(stdout, dataset.Prices(), compareValues); err != nil {
			fmt.Fprintf(stderr, "Помилка виведення порівняння: %v\n", err)
			return 1
		}
	}

	return 0
}

func parseCompareValues(input string) ([]float64, error) {
	parts := strings.Split(input, ",")
	values := make([]float64, len(parts))
	for i, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("значення %q не є скінченним числом", strings.TrimSpace(part))
		}
		values[i] = value
	}
	return values, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, "%s — консольна утиліта для аналізу цін криптовалют\n", appName)
	fmt.Fprintf(w, "%s\n\n", variantInfo)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintf(w, "  %s <підкоманда> [параметри]\n\n", appName)
	fmt.Fprintln(w, "Доступні підкоманди:")
	fmt.Fprintln(w, "  analyze   Згенерувати та проаналізувати ціни криптовалюти")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми та інформацію про варіант")
	fmt.Fprintln(w, "\nПриклади:")
	fmt.Fprintf(w, "  go run . -- analyze --count 20 --subject \"Bitcoin\"\n")
	fmt.Fprintf(w, "  go run . -- analyze --count 15 --subject \"Ethereum\" --seed 42 --no-color\n")
}
