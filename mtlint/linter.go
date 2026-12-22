package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Issue struct {
	Line     int
	Col      int
	Code     string
	Severity string // "error" or "warn"
	Message  string
}

func allRuleCodes() []string {
	return []string{
		"BANNED", "CONN", "QUOTES", "EMDASH", "ELLIPSIS", "EXCL",
		"SPACING", "YO-MIX", "HOMOGLYPH", "LATIN-SVC", "FINALE",
		"QTRANS", "QA-FINALE", "PUNCH", "NOTJUST", "TRIPLE", "YAVL", "EMOJI",
	}
}

var bannedPhrases = []string{
	"в современном мире", "в наше время", "в эпоху цифровых технологий",
	"не секрет, что", "стоит отметить", "важно отметить", "необходимо подчеркнуть",
	"давайте разберёмся", "давайте разберемся", "давайте рассмотрим", "давайте погрузимся",
	"играет важную роль", "играют важную роль", "играет ключевую роль", "является неотъемлемой частью",
	"на сегодняшний день", "в настоящее время",
	"огромное значение", "ключевой момент", "основополагающий принцип",
	"это целая наука", "это целое искусство",
	"погрузиться в тему", "раскрыть потенциал", "открыть новые горизонты", "вывести на новый уровень",
	"в заключение", "подводя итог", "таким образом", "резюмируя",
	"данный", "данная", "данное", "указанный", "вышеизложенный", "настоящий",
	"осуществлять", "осуществляет", "осуществляют", "осуществить", "осуществление",
	"широкий спектр", "широкий ассортимент", "богатый выбор",
	"уникальный", "эксклюзивный", "инновационный", "эффективный", "качественный",
	"надёжный", "надежный", "идеальный", "безупречный", "незаменимый",
	"многие считают", "многие люди", "как известно", "как показывает практика",
	"в сфере", "в рамках", "в целях", "в соответствии с",
	"простыми словами", "если говорить простым языком",
	"запомните это", "берите на заметку", "сохраните себе", "делитесь с друзьями",
	"в конце концов", "самое главное: помнить",
	"можно с уверенностью сказать", "однозначно можно сказать",
	"подчёркивая", "подчеркивая", "свидетельствуя о", "подчёркивает важность", "подчеркивает важность",
	"представляет собой", "выступает в роли",
	"интересно, что", "примечательно, что",
	"и это нормально", "в этом нет ничего страшного", "ты не один",
	"в этой статье мы", "несмотря на трудности",
	"эксперты считают", "специалисты отмечают",
	"удачи!",
	"как языковая модель", "написан с заботой",
}

var yavlWords = []string{"является", "являются", "являться", "являлся", "являлась", "являлось", "являлись"}
var connPhrases = []string{"тем не менее", "более того", "кроме того"}
var notJustPhrases = []string{"не просто", "это не ", "дело не в", "именно поэтому", "вот почему"}
var latinServices = []string{
	"telegram", "youtube", "instagram", "tiktok", "twitch", "twitter", "pinterest", "reddit",
}
var finaleStarters = []string{"итак", "подводя итог", "таким образом", "в заключение", "резюмируя"}

var yoDictWords = map[string]bool{
	"еще": true, "мое": true, "твое": true, "свое": true,
	"четкий": true, "жесткий": true, "легкий": true, "тяжелый": true, "теплый": true,
	"черный": true, "зеленый": true, "желтый": true, "идет": true, "дает": true,
	"берет": true, "живет": true, "зовет": true, "ведет": true, "несет": true,
	"везет": true, "учет": true, "расчет": true, "отчет": true, "полет": true,
	"прием": true, "объем": true, "разъем": true, "подъем": true, "съемка": true,
	"звезды": true, "слезы": true, "щеки": true, "шел": true, "пришел": true,
	"ушел": true, "нашел": true, "прошел": true, "вышел": true, "зашел": true,
}

var (
	reWord      = regexp.MustCompile(`[\p{L}\p{N}]+`)
	reTriple    = regexp.MustCompile(`[а-яё]{4,}(?:ый|ий|ой|ая|яя|ое|ее|ые|ие|ого|его|ому|ему|ым|им|ом|ем|ую|юю|о|е),\s+[а-яё]{4,}(?:ый|ий|ой|ая|яя|ое|ее|ые|ие|ого|его|ому|ему|ым|им|ом|ем|ую|юю|о|е)\s+и\s+[а-яё]{4,}(?:ый|ий|ой|ая|яя|ое|ее|ые|ие|ого|его|ому|ему|ым|им|ом|ем|ую|юю|о|е)`)
	reURL       = regexp.MustCompile(`https?://\S+`)
	reQAFinale  = regexp.MustCompile(`(?:^|\n)[^.!?\n]{1,50}\?\s+[^.!?\n]{1,30}[.!]?\s*$`)
	reQTrans    = regexp.MustCompile(`(?:^|[.!?]\s+)((?:А\s+что|А\s+зачем|А\s+почему|Что\s+же)[^.!?]*\?)`)
)

// Lint checks text against all enabled rules and returns sorted issues.
func Lint(text string, disabled map[string]bool) []Issue {
	if strings.Contains(text, "<!-- mtlint:ignore -->") || strings.Contains(text, "<!-- mtlint:ignore-->") {
		return nil
	}

	masked := maskIgnoredRegions(text)
	lines := strings.Split(masked, "\n")
	var issues []Issue

	add := func(line, col int, code, sev, msg string) {
		if disabled[code] {
			return
		}
		issues = append(issues, Issue{Line: line, Col: col, Code: code, Severity: sev, Message: msg})
	}

	hasYo := strings.ContainsAny(masked, "ёЁ")

	// Per-line checks
	for idx, line := range lines {
		lineNum := idx + 1
		lower := strings.ToLower(line)

		// BANNED
		for _, phrase := range bannedPhrases {
			for _, byteOff := range findAllSubstr(lower, phrase) {
				if isPhraseBoundary(lower, byteOff, len(phrase)) {
					orig := sliceByByteLen(line, byteOff, len(phrase))
					add(lineNum, runeCol(line, byteOff), "BANNED", "error", "запрещённая фраза: "+orig)
				}
			}
		}

		// YAVL
		for _, w := range yavlWords {
			for _, byteOff := range findAllSubstr(lower, w) {
				if isPhraseBoundary(lower, byteOff, len(w)) {
					add(lineNum, runeCol(line, byteOff), "YAVL", "warn", "является - переформулировать без этой конструкции")
				}
			}
		}

		// QUOTES, EMDASH, EMOJI
		for byteOff, r := range line {
			col := runeCol(line, byteOff)
			switch r {
			case '«', '»', '„', '“', '”', '‘', '’':
				add(lineNum, col, "QUOTES", "error", `не прямые кавычки: заменить на "..." или убрать кавычки`)
			case '—', '–':
				add(lineNum, col, "EMDASH", "error", `длинное/среднее тире запрещено: убрать или заменить на "-"`)
			case '…':
				add(lineNum, col, "ELLIPSIS", "error", "многоточие запрещено")
			default:
				if isEmoji(r) {
					add(lineNum, col, "EMOJI", "error", "эмодзи запрещены")
				}
			}
		}

		// ELLIPSIS ("...")
		for _, byteOff := range findAllSubstr(line, "...") {
			add(lineNum, runeCol(line, byteOff), "ELLIPSIS", "error", "многоточие запрещено")
		}

		// SPACING (double space outside leading indent)
		trimmedLeft := strings.TrimLeft(line, " ")
		indentBytes := len(line) - len(trimmedLeft)
		for _, byteOff := range findAllSubstr(trimmedLeft, "  ") {
			add(lineNum, runeCol(line, indentBytes+byteOff), "SPACING", "error", "двойной пробел")
		}

		// HOMOGLYPH & YO-MIX & LATIN-SVC
		lineNoURL := maskURLs(line)
		for _, loc := range reWord.FindAllStringIndex(lineNoURL, -1) {
			word := lineNoURL[loc[0]:loc[1]]
			col := runeCol(line, loc[0])
			if hasMixedCyrLatin(word) {
				add(lineNum, col, "HOMOGLYPH", "error", fmt.Sprintf("латиница внутри кириллического слова: %q", word))
			}
			lw := strings.ToLower(word)
			if hasYo && yoDictWords[lw] {
				add(lineNum, col, "YO-MIX", "error", fmt.Sprintf("словарное слово без \"ё\" при смешении: %q", word))
			}
			for _, svc := range latinServices {
				if lw == svc {
					add(lineNum, col, "LATIN-SVC", "error", fmt.Sprintf("сервис латиницей: %q - писать по-русски со строчной", word))
				}
			}
		}
	}

	// File-wide threshold checks: CONN (per-phrase > 1), NOTJUST (combined > 1)
	checkCountedPhrases(lines, connPhrases, 1, func(line, col, idx, total int, phrase string) {
		add(line, col, "CONN", "error", fmt.Sprintf("связка %q №%d из %d - допустима одна на текст", phrase, idx, total))
	})
	checkCombinedPhrases(lines, notJustPhrases, 1, func(line, col, idx int, phrase string) {
		add(line, col, "NOTJUST", "error", fmt.Sprintf("развязка %q №%d - допустима одна на текст", phrase, idx))
	})

	// EXCL (>1 across file)
	var exclPos [][2]int
	for idx, line := range lines {
		for _, off := range findAllSubstr(line, "!") {
			exclPos = append(exclPos, [2]int{idx + 1, runeCol(line, off)})
		}
	}
	if len(exclPos) > 1 {
		for i := 1; i < len(exclPos); i++ {
			add(exclPos[i][0], exclPos[i][1], "EXCL", "error",
				fmt.Sprintf("восклицательный знак №%d из %d - допустим только один на текст", i+1, len(exclPos)))
		}
	}

	// TRIPLE (>1 across file)
	var triplePos [][2]int
	for idx, line := range lines {
		for _, loc := range reTriple.FindAllStringIndex(line, -1) {
			triplePos = append(triplePos, [2]int{idx + 1, runeCol(line, loc[0])})
		}
	}
	if len(triplePos) > 1 {
		add(triplePos[0][0], triplePos[0][1], "TRIPLE", "error",
			fmt.Sprintf("троек качественных прилагательных или наречий: %d - допустима одна", len(triplePos)))
	}

	// QTRANS (>1 across file)
	var qtransPos [][2]int
	for idx, line := range lines {
		for _, loc := range reQTrans.FindAllStringSubmatchIndex(line, -1) {
			qtransPos = append(qtransPos, [2]int{idx + 1, runeCol(line, loc[2])})
		}
	}
	if len(qtransPos) > 1 {
		for i := 1; i < len(qtransPos); i++ {
			add(qtransPos[i][0], qtransPos[i][1], "QTRANS", "error",
				fmt.Sprintf("вопрос-переход №%d - допустим один на текст", i+1))
		}
	}

	// Last-paragraph checks: FINALE, QA-FINALE, PUNCH
	lastLineNum, lastPara := findLastParagraph(lines)
	if lastPara != "" {
		lowerPara := strings.ToLower(lastPara)
		for _, st := range finaleStarters {
			if strings.HasPrefix(lowerPara, st) {
				add(lastLineNum, 1, "FINALE", "error", fmt.Sprintf("финал-резюме: предложение начинается с %q", st))
				break
			}
		}
		if reQAFinale.MatchString(lastPara) {
			add(lastLineNum, 1, "QA-FINALE", "error", "финал вопрос-ответ: закрывающий вопрос с мгновенным ответом")
		} else if isShortSingleSentence(lastPara) {
			add(lastLineNum, 1, "PUNCH", "warn", "финал-панч: последний абзац - одно короткое предложение")
		}
	}

	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Line != issues[j].Line {
			return issues[i].Line < issues[j].Line
		}
		if issues[i].Col != issues[j].Col {
			return issues[i].Col < issues[j].Col
		}
		return issues[i].Code < issues[j].Code
	})
	return issues
}

func maskIgnoredRegions(text string) string {
	lines := strings.Split(text, "\n")
	inFence := false
	fenceChar := ""
	inFrontmatter := len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if i == 0 && inFrontmatter {
			lines[i] = maskSpaces(line)
			continue
		}
		if inFrontmatter {
			lines[i] = maskSpaces(line)
			if trimmed == "---" {
				inFrontmatter = false
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fc := trimmed[:3]
			if !inFence {
				inFence = true
				fenceChar = fc
			} else if fc == fenceChar {
				inFence = false
			}
			lines[i] = maskSpaces(line)
			continue
		}
		if inFence {
			lines[i] = maskSpaces(line)
			continue
		}
		lines[i] = maskInlineBackticks(line)
	}
	return strings.Join(lines, "\n")
}

func maskInlineBackticks(line string) string {
	var b strings.Builder
	inCode := false
	for _, r := range line {
		if r == '`' {
			inCode = !inCode
			b.WriteRune('\x00')
			continue
		}
		if inCode {
			b.WriteRune('\x00')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func maskSpaces(s string) string {
	return strings.Repeat("\x00", utf8.RuneCountInString(s))
}

func maskURLs(line string) string {
	return reURL.ReplaceAllStringFunc(line, func(m string) string {
		return strings.Repeat("\x00", utf8.RuneCountInString(m))
	})
}

func findAllSubstr(s, sub string) []int {
	var res []int
	start := 0
	for {
		idx := strings.Index(s[start:], sub)
		if idx < 0 {
			break
		}
		res = append(res, start+idx)
		start += idx + len(sub)
	}
	return res
}

func isPhraseBoundary(s string, start, length int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:start])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	end := start + length
	if end < len(s) {
		r, _ := utf8.DecodeRuneInString(s[end:])
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func sliceByByteLen(s string, start, length int) string {
	end := start + length
	if end > len(s) {
		end = len(s)
	}
	return s[start:end]
}

func runeCol(line string, byteOff int) int {
	if byteOff > len(line) {
		byteOff = len(line)
	}
	return utf8.RuneCountInString(line[:byteOff]) + 1
}

func hasMixedCyrLatin(word string) bool {
	hasCyr, hasLat := false, false
	for _, r := range word {
		if unicode.In(r, unicode.Cyrillic) {
			hasCyr = true
		} else if unicode.In(r, unicode.Latin) {
			hasLat = true
		}
		if hasCyr && hasLat {
			return true
		}
	}
	return false
}

func isEmoji(r rune) bool {
	return (r >= 0x1F300 && r <= 0x1FAFF) ||
		(r >= 0x2600 && r <= 0x27BF)
}

func checkCountedPhrases(lines []string, phrases []string, maxAllowed int, onExceed func(line, col, idx, total int, phrase string)) {
	for _, phrase := range phrases {
		var matches [][2]int
		for idx, line := range lines {
			lower := strings.ToLower(line)
			for _, off := range findAllSubstr(lower, phrase) {
				if isPhraseBoundary(lower, off, len(phrase)) {
					matches = append(matches, [2]int{idx + 1, runeCol(line, off)})
				}
			}
		}
		if len(matches) > maxAllowed {
			for i := maxAllowed; i < len(matches); i++ {
				onExceed(matches[i][0], matches[i][1], i+1, len(matches), phrase)
			}
		}
	}
}

func checkCombinedPhrases(lines []string, phrases []string, maxAllowed int, onExceed func(line, col, idx int, phrase string)) {
	type hit struct {
		line   int
		col    int
		phrase string
	}
	var all []hit
	for idx, line := range lines {
		lower := strings.ToLower(line)
		for _, phrase := range phrases {
			for _, off := range findAllSubstr(lower, phrase) {
				if isPhraseBoundary(lower, off, len(phrase)) {
					all = append(all, hit{line: idx + 1, col: runeCol(line, off), phrase: phrase})
				}
			}
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].line != all[j].line {
			return all[i].line < all[j].line
		}
		return all[i].col < all[j].col
	})
	if len(all) > maxAllowed {
		for i := maxAllowed; i < len(all); i++ {
			onExceed(all[i].line, all[i].col, i+1, all[i].phrase)
		}
	}
}

func findLastParagraph(lines []string) (int, string) {
	i := len(lines) - 1
	for i >= 0 && strings.TrimSpace(lines[i]) == "" {
		i--
	}
	if i < 0 {
		return 0, ""
	}
	end := i
	for i >= 0 && strings.TrimSpace(lines[i]) != "" {
		i--
	}
	start := i + 1
	return start + 1, strings.TrimSpace(strings.Join(lines[start:end+1], " "))
}

func isShortSingleSentence(para string) bool {
	if utf8.RuneCountInString(para) > 45 {
		return false
	}
	if len(strings.Fields(para)) > 5 {
		return false
	}
	// Count sentence terminators
	terms := 0
	for _, r := range para {
		if r == '.' || r == '!' || r == '?' {
			terms++
		}
	}
	return terms <= 1
}
