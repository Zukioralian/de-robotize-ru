package main

import (
	"fmt"
	"os"
	"strings"
)

const version = "0.3.0"

func printHelp() {
	fmt.Println("использование: mtlint <файл> [<файл>...]")
	fmt.Println("  --no-emoji            не проверять эмодзи (то же, что --disable EMOJI)")
	fmt.Println("  --disable CODE,CODE   выключить проверки по кодам: " + strings.Join(allRuleCodes(), ","))
	fmt.Println("  --prompt              вместо отчёта вывести в stdout промпт для нейронки на исправление")
	fmt.Println("  --help, -h            справка")
	fmt.Println("  --version             версия")
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	disabled := make(map[string]bool)
	promptMode := false
	var files []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			printHelp()
			return 0
		case arg == "--version":
			fmt.Println("mtlint " + version)
			return 0
		case arg == "--no-emoji":
			disabled["EMOJI"] = true
		case arg == "--prompt":
			promptMode = true
		case arg == "--disable":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "mtlint: ожидается список кодов после --disable")
				return 1
			}
			i++
			for _, code := range strings.Split(args[i], ",") {
				c := strings.TrimSpace(strings.ToUpper(code))
				if c != "" {
					disabled[c] = true
				}
			}
		case strings.HasPrefix(arg, "--disable="):
			val := strings.TrimPrefix(arg, "--disable=")
			for _, code := range strings.Split(val, ",") {
				c := strings.TrimSpace(strings.ToUpper(code))
				if c != "" {
					disabled[c] = true
				}
			}
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(os.Stderr, "mtlint: неизвестный флаг: %s\n", arg)
			return 1
		default:
			files = append(files, arg)
		}
	}

	if len(files) == 0 {
		printHelp()
		return 1
	}

	hasError := false
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mtlint: %s: %v\n", path, err)
			hasError = true
			continue
		}
		text := string(data)
		issues := Lint(text, disabled)
		if len(issues) == 0 {
			fmt.Printf("%s: чисто\n", path)
			continue
		}

		errCount, warnCount := countSeverities(issues)
		if errCount > 0 {
			hasError = true
		}

		if promptMode {
			printPrompt(path, text, issues, errCount, warnCount)
		} else {
			for _, iss := range issues {
				fmt.Fprintf(os.Stderr, "%s:%d:%d: %s[%s]: %s\n",
					path, iss.Line, iss.Col, iss.Code, iss.Severity, iss.Message)
			}
			fmt.Fprintf(os.Stderr, "%s: замечаний: %d (ошибок: %d, предупреждений: %d)\n",
				path, len(issues), errCount, warnCount)
		}
	}

	if hasError {
		return 1
	}
	return 0
}

func countSeverities(issues []Issue) (int, int) {
	errs, warns := 0, 0
	for _, iss := range issues {
		if iss.Severity == "error" {
			errs++
		} else {
			warns++
		}
	}
	return errs, warns
}

func printPrompt(path, text string, issues []Issue, errCount, warnCount int) {
	fmt.Printf("%s: замечаний: %d (ошибок: %d, предупреждений: %d)\n",
		path, len(issues), errCount, warnCount)
	fmt.Println("Исправь текст ниже по списку замечаний линтера. Правила работы:")
	fmt.Println("1. Исправь каждое замечание, не меняя смысл и остальной текст без необходимости.")
	fmt.Println("2. Замечания BANNED (запрещённая фраза) и YAVL (является): перестрой предложение целиком, а не просто удали слова.")
	fmt.Println("3. Замечания EMDASH (длинное тире), QUOTES (кавычки-ёлочки), EMOJI: замени механически - тире на дефис \"-\", ёлочки на прямые кавычки \"...\" или убери, эмодзи удали.")
	fmt.Println("4. Замечания EXCL, ELLIPSIS, FINALE, TRIPLE, YO-MIX, CONN, QTRANS, QA-FINALE, PUNCH: исправь по смыслу, сохранив информацию.")
	fmt.Println("5. Замечания HOMOGLYPH, SPACING: замени латинскую букву на кириллическую, поставь или убери пробел.")
	fmt.Println("6. Замечание LATIN-SVC: замени латинское название сервиса русским словом со строчной (Telegram -> телеграм).")
	fmt.Println("7. Верни только исправленный полный текст без комментариев и пояснений.")
	fmt.Println()
	fmt.Println("Список замечаний (формат файл:строка:колонка: КОД: сообщение):")
	for _, iss := range issues {
		fmt.Printf("%s:%d:%d: %s: %s\n", path, iss.Line, iss.Col, iss.Code, iss.Message)
	}
	fmt.Println()
	fmt.Println("Исходный текст:")
	fmt.Println()
	fmt.Println("````")
	fmt.Println(strings.TrimRight(text, "\n"))
	fmt.Println("````")
}
