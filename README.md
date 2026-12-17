# crypto-market-analyzer

## io.Writer та інтерфейс джерела

У main.go точка входу main() лише підключає реальні залежності та передає їх у run і runAnalyze:

- Де використовується: у сигнатурах run(args []string, gen PriceGenerator, stdout, stderr io.Writer), runAnalyze(args []string, gen PriceGenerator, stdout, stderr io.Writer) та printUsage(w io.Writer) у файлі main.go.
- Як працює io.Writer: під час звичайного запуску main() передає os.Stdout (основний вивід) і os.Stderr (помилки та діагностика). У тестах замість них передаються два bytes.Buffer, щоб перехопити вивід у пам'яті й окремо перевірити обидва канали та код повернення (0, 1 або 2).
- Як працює PriceGenerator: це малий інтерфейс із двома методами (Generate і GenerateWithSeed). У main() підставляється обгортка cryptoMarketSource{}, яка викликає пакет cryptomarket, а в тестах можна підставити заглушку з фіксованими даними або помилкою.
- Для чого це потрібно:
  - один і той самий код працює і в терміналі, і в unit-тестах (main_test.go) без запуску окремого процесу;
  - stdout і stderr не змішуються, а printUsage(w io.Writer) перевикористовується і для help (stdout, код 0), і для помилок аргументів (stderr, код 2);
  - оформлення звіту через presentation.NewRenderer(noColor) пише результат у той самий stdout (io.Writer), а --no-color вимикає ANSI-кольори.

  
  ## Оформлення виводу (lipgloss і пакет presentation)

 Використовується у пакеті presentation (структура Renderer, конструктор NewRenderer(noColor bool), метод RenderReport), підключена залежність github.com/charmbracelet/lipgloss.
 Як працює: усередині RenderReport створюються чотири стилі lipgloss.NewStyle():
 titleStyle — заголовок звіту (жирний; коли !r.noColor, додаються кольори ANSI 256 230 на фоні 62 та Padding(0, 1));
 sectionStyle — заголовки розділів 1–4 (жирний; із кольором 39 коли !r.noColor);
 accentStyle — числові показники статистики та лічильники категорій (колір 42 і жирний шрифт коли !r.noColor);
 mutedStyle — повідомлення про відсутність дублікатів (приглушений колір 244 коли !r.noColor).
 Як поєднується з io.Writer: увесь відформатований текст спочатку збирається в strings.Builder, а в кінці RenderReport і RenderComparison одним викликом io.WriteString(w, b.String()) записується в переданий io.Writer (stdout у роботі або bytes.Buffer у тестах).
 Особливість --no-color і RenderComparison: прапорець --no-color (r.noColor == true) прибирає кольори ANSI 256 та Padding(0, 1) у заголовку, залишаючи базове .Bold(true) на titleStyle і sectionStyle. Метод RenderComparison (розділ 5) формує текст без стилів lipgloss.

 