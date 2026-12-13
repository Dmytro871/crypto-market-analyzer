package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Dmytro871/crypto-market-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/cryptomarket"
)

func main() {
	var count int
	fmt.Print("Введіть кількість значень(5-100): ")
	if _, err := fmt.Scanf("%d", &count); err != nil {
		fmt.Fprintln(os.Stderr, "Помилка вводу:", err)
		os.Exit(1)
	}
	if count < analyzer.MinCount || count > analyzer.MaxCount {
		fmt.Fprintf(os.Stderr, "Некоректна кількість значень. Введіть число від %d до %d.\n", analyzer.MinCount, analyzer.MaxCount)
		os.Exit(1)
	}
	fmt.Scanln()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введіть назву криптовалюти: ")
	cryptocurrency, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка вводу:", err)
		os.Exit(1)
	}
	cryptocurrency = strings.TrimSpace(cryptocurrency)

	values, err := cryptomarket.Generate(count, cryptocurrency)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка генерації:", err)
		os.Exit(1)
	}

	dataset, err := analyzer.NewCryptoPrices(cryptocurrency, values)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Помилка даних:", err)
		os.Exit(1)
	}

	report := dataset.Analyze()

	fmt.Printf("Аналіз криптовалюти: %s\n", report.Asset)
	for _, v := range dataset.Prices() {
		fmt.Printf("%.2f\n", v)
	}

	fmt.Println("Кількість значень за категоріями:")
	for _, c := range report.Categories {
		fmt.Printf("%s: %d\n", c.Category, c.Count)
	}

	fmt.Println("Повторювані значення:")
	if len(report.Duplicates) == 0 {
		fmt.Println("Повторюваних значень не знайдено.")
	} else {
		for _, d := range report.Duplicates {
			fmt.Printf("%.2f зустрічається %d раз(и)\n", d.Price, d.Count)
		}
	}

	fmt.Printf("Сума значень: %.2f\n", report.Sum)
	fmt.Printf("Мінімальне значення: %.2f\n", report.Min)
	fmt.Printf("Максимальне значення: %.2f\n", report.Max)
	fmt.Printf("Середнє значення: %.2f\n", report.Average)
	fmt.Printf("Кількість значень вище середнього: %d\n", report.AboveAverageCount)
	fmt.Printf("Сума значень вище середнього: %.2f\n", report.AboveAverageSum)
}
