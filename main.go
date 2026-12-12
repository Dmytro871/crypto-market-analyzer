package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/cryptomarket"
)

func main() {
	var count int
	fmt.Print("Введіть кількість значень(5-100): ")
	_, err := fmt.Scanf("%d", &count)
	if err != nil {
		fmt.Println("Помилка вводу:", err)
		return
	}
	if count < 5 || count > 100 {
		fmt.Println("Некоректна кількість значень. Введіть число від 5 до 100.")
		return
	}
	fmt.Scanln()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введіть назву криптовалюти: ")
	cryptocurrency, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Помилка вводу:", err)
		return
	}
	cryptocurrency = strings.TrimSpace(cryptocurrency)

	if cryptocurrency == "" {
		fmt.Println("Назва криптовалюти не може бути порожньою.")
		return
	}
	values, err := cryptomarket.Generate(count, cryptocurrency)
	if err != nil {
		fmt.Println("Помилка генерації:", err)
		return
	}
	if len(values) != count {
		fmt.Println("Помилка: кількість згенерованих значень не відповідає очікуваній.")
		return
	}
	for _, value := range values {
		if value < 1 || value > 100000 {
			fmt.Println("Помилка: згенероване значення виходить за межі допустимого діапазону (1-100000).")
			return
		}
	}
	var sum float64
	for _, value := range values {
		fmt.Println(value)
		sum += value
	}
	categories := map[string]int{
		"низька":           0,
		"середня":          0,
		"висока":           0,
		"аномально висока": 0}
	for _, value := range values {
		if value <= 999.9 {
			categories["низька"]++
		} else if value >= 1000.0 && value <= 9999.9 {
			categories["середня"]++
		} else if value >= 10000.0 && value <= 49999.9 {
			categories["висока"]++
		} else if value >= 50000.0 {
			categories["аномально висока"]++
		} else {
			fmt.Println("Помилка: згенероване значення не відповідає жодній категорії.")
		}
	}
	fmt.Println("Кількість значень за категоріями:")
	fmt.Println("Низька:", categories["низька"])
	fmt.Println("Середня:", categories["середня"])
	fmt.Println("Висока:", categories["висока"])
	fmt.Println("Аномально висока:", categories["аномально висока"])
	fmt.Println("Повторювані значення:")
	foundDuplicates := false

	for i, value := range values {
		alreadySeen := false

		for j := 0; j < i; j++ {
			if values[j] == value {
				alreadySeen = true
				break
			}
		}
		if alreadySeen {
			continue
		}

		frequency := 0

		for _, other := range values {
			if other == value {
				frequency++
			}
		}

		if frequency > 1 {
			fmt.Printf("%.2f зустрічається %d раз(и)\n", value, frequency)
			foundDuplicates = true
		}
	}

	if !foundDuplicates {
		fmt.Println("Повторюваних значень не знайдено.")
	}
	frequencyMap := make(map[float64]int)
	for _, value := range values {
		frequencyMap[value]++
	}

	printed := make(map[float64]bool)
	foundDuplicates = false
	for _, value := range values {
		if frequencyMap[value] > 1 && !printed[value] {
			fmt.Printf("%.2f зустрічається %d раз(и)\n", value, frequencyMap[value])
			printed[value] = true
			foundDuplicates = true
		}
	}
	if !foundDuplicates {
		fmt.Println("Повторюваних значень не знайдено.")
	}
	min := values[0]
	max := values[0]

	for _, value := range values {
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
	var averageSum float64

	average := sum / float64(len(values))
	aboveAverage := 0
	for _, value := range values {
		if value > average {
			aboveAverage++
			averageSum += value
		}
	}
	fmt.Printf("Сума значень: %.2f\n", sum)
	fmt.Printf("Мінімальне значення: %.2f\n", min)
	fmt.Printf("Максимальне значення: %.2f\n", max)
	fmt.Printf("Середнє значення: %.2f\n", average)
	fmt.Printf("Кількість значень, що перевищують середнє: %d\n", aboveAverage)
	fmt.Printf("Сума значень, що перевищують середнє: %.2f\n", averageSum)
	fmt.Println("\nПеревірка GenerateWithSeed:")

	seedValues1, seedErr1 := cryptomarket.GenerateWithSeed(10, cryptocurrency, 42)
	seedValues2, seedErr2 := cryptomarket.GenerateWithSeed(10, cryptocurrency, 42)

	if seedErr1 != nil || seedErr2 != nil {
		fmt.Println("Помилка під час тестування seed.")
		return
	}

	same := true

	for i := range seedValues1 {
		if seedValues1[i] != seedValues2[i] {
			same = false
			break
		}
	}

	if same {
		fmt.Println("Успіх: однакові аргументи дали однакові результати.")
	} else {
		fmt.Println("Помилка: результати відрізняються.")
	}
	differentSeed, seedErr3 := cryptomarket.GenerateWithSeed(10, cryptocurrency, 43)

	if seedErr3 != nil {
		fmt.Println("Помилка під час зміни seed.")
		return
	}

	changed := false

	for i := range seedValues1 {
		if seedValues1[i] != differentSeed[i] {
			changed = true
			break
		}
	}

	if changed {
		fmt.Println("Успіх: зміна seed змінила послідовність.")
	} else {
		fmt.Println("Увага: послідовність не змінилася.")
	}
	differentCrypto, seedErr4 := cryptomarket.GenerateWithSeed(10, cryptocurrency+"_test", 42)

	if seedErr4 != nil {
		fmt.Println("Помилка під час зміни криптовалюти.")
		return
	}

	cryptoMap1 := make(map[float64]int)
	cryptoMap2 := make(map[float64]int)

	for _, value := range seedValues1 {
		cryptoMap1[value]++
	}

	for _, value := range differentCrypto {
		cryptoMap2[value]++
	}

	cryptoChanged := false

	for value, count := range cryptoMap1 {
		if cryptoMap2[value] != count {
			cryptoChanged = true
			break
		}
	}

	if cryptoChanged {
		fmt.Println("Успіх: зміна криптовалюти змінила набір.")
	} else {
		fmt.Println("Увага: набір значень не змінився.")
	}
}
