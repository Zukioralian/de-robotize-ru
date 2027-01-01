#!/usr/bin/env python3
"""mtlint: механические проверки русского текста по правилам de-robotize-ru.

Запуск: python3 mtlint.py [--prompt] [--disable CODE,CODE] <файл> [<файл>...]
Нужен только Python 3, сторонних пакетов нет.
"""

import re
import sys
import unicodedata
from dataclasses import dataclass

VERSION = "0.4.0"


@dataclass
class Issue:
    line: int
    col: int
    code: str
    severity: str  # "error" или "warn"
    message: str


def all_rule_codes():
    return [
        "BANNED", "CONN", "QUOTES", "EMDASH", "ELLIPSIS", "EXCL",
        "SPACING", "YO-MIX", "HOMOGLYPH", "LATIN-SVC", "FINALE",
        "QTRANS", "QA-FINALE", "PUNCH", "NOTJUST", "TRIPLE", "YAVL", "EMOJI",
    ]


BANNED_PHRASES = [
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
]

YAVL_WORDS = ["является", "являются", "являться", "являлся", "являлась", "являлось", "являлись"]
CONN_PHRASES = ["тем не менее", "более того", "кроме того"]
NOT_JUST_PHRASES = ["не просто", "это не ", "дело не в", "именно поэтому", "вот почему"]
LATIN_SERVICES = [
    "telegram", "youtube", "instagram", "tiktok", "twitch", "twitter", "pinterest", "reddit",
]
FINALE_STARTERS = ["итак", "подводя итог", "таким образом", "в заключение", "резюмируя"]

YO_DICT_WORDS = {
    "еще", "мое", "твое", "свое",
    "четкий", "жесткий", "легкий", "тяжелый", "теплый",
    "черный", "зеленый", "желтый", "идет", "дает",
    "берет", "живет", "зовет", "ведет", "несет",
    "везет", "учет", "расчет", "отчет", "полет",
    "прием", "объем", "разъем", "подъем", "съемка",
    "звезды", "слезы", "щеки", "шел", "пришел",
    "ушел", "нашел", "прошел", "вышел", "зашел",
}

_ADJ = r"[а-яё]{4,}(?:ый|ий|ой|ая|яя|ое|ее|ые|ие|ого|его|ому|ему|ым|им|ом|ем|ую|юю|о|е)"
RE_TRIPLE = re.compile(_ADJ + r",\s+" + _ADJ + r"\s+и\s+" + _ADJ)
RE_URL = re.compile(r"https?://\S+")
RE_QA_FINALE = re.compile(r"(?:^|\n)[^.!?\n]{1,50}\?\s+[^.!?\n]{1,30}[.!]?\s*$")
RE_QTRANS = re.compile(r"(?:^|[.!?]\s+)((?:А\s+что|А\s+зачем|А\s+почему|Что\s+же)[^.!?]*\?)")


def lint(text, disabled=None):
    """Проверяет текст по всем включённым правилам, возвращает список Issue."""
    disabled = disabled or set()
    if "<!-- mtlint:ignore -->" in text or "<!-- mtlint:ignore-->" in text:
        return []

    masked = _mask_ignored_regions(text)
    lines = masked.split("\n")
    issues = []

    def add(line, col, code, sev, msg):
        if code not in disabled:
            issues.append(Issue(line, col, code, sev, msg))

    has_yo = "ё" in masked or "Ё" in masked

    for idx, line in enumerate(lines):
        line_num = idx + 1
        lower = line.lower()

        for phrase in BANNED_PHRASES:
            for off in _find_all(lower, phrase):
                if _is_phrase_boundary(lower, off, len(phrase)):
                    orig = line[off:off + len(phrase)]
                    add(line_num, off + 1, "BANNED", "error", "запрещённая фраза: " + orig)

        for word in YAVL_WORDS:
            for off in _find_all(lower, word):
                if _is_phrase_boundary(lower, off, len(word)):
                    add(line_num, off + 1, "YAVL", "warn",
                        "является - переформулировать без этой конструкции")

        for off, ch in enumerate(line):
            col = off + 1
            if ch in "«»„“”‘’":
                add(line_num, col, "QUOTES", "error",
                    'не прямые кавычки: заменить на "..." или убрать кавычки')
            elif ch in "—–":
                add(line_num, col, "EMDASH", "error",
                    'длинное/среднее тире запрещено: убрать или заменить на "-"')
            elif ch == "…":
                add(line_num, col, "ELLIPSIS", "error", "многоточие запрещено")
            elif _is_emoji(ch):
                add(line_num, col, "EMOJI", "error", "эмодзи запрещены")

        for off in _find_all(line, "..."):
            add(line_num, off + 1, "ELLIPSIS", "error", "многоточие запрещено")

        trimmed_left = line.lstrip(" ")
        indent = len(line) - len(trimmed_left)
        for off in _find_all(trimmed_left, "  "):
            add(line_num, indent + off + 1, "SPACING", "error", "двойной пробел")

        line_no_url = _mask_urls(line)
        for start, word in _words(line_no_url):
            col = start + 1
            if _has_mixed_cyr_latin(word):
                add(line_num, col, "HOMOGLYPH", "error",
                    'латиница внутри кириллического слова: "%s"' % word)
            lw = word.lower()
            if has_yo and lw in YO_DICT_WORDS:
                add(line_num, col, "YO-MIX", "error",
                    'словарное слово без "ё" при смешении: "%s"' % word)
            if lw in LATIN_SERVICES:
                add(line_num, col, "LATIN-SVC", "error",
                    'сервис латиницей: "%s" - писать по-русски со строчной' % word)

    _check_counted_phrases(lines, CONN_PHRASES, 1, lambda line, col, i, total, phrase:
        add(line, col, "CONN", "error",
            'связка "%s" №%d из %d - допустима одна на текст' % (phrase, i, total)))
    _check_combined_phrases(lines, NOT_JUST_PHRASES, 1, lambda line, col, i, phrase:
        add(line, col, "NOTJUST", "error",
            'развязка "%s" №%d - допустима одна на текст' % (phrase, i)))

    excl_pos = []
    for idx, line in enumerate(lines):
        for off in _find_all(line, "!"):
            excl_pos.append((idx + 1, off + 1))
    if len(excl_pos) > 1:
        for i in range(1, len(excl_pos)):
            add(excl_pos[i][0], excl_pos[i][1], "EXCL", "error",
                "восклицательный знак №%d из %d - допустим только один на текст"
                % (i + 1, len(excl_pos)))

    triple_pos = []
    for idx, line in enumerate(lines):
        for m in RE_TRIPLE.finditer(line):
            triple_pos.append((idx + 1, m.start() + 1))
    if len(triple_pos) > 1:
        add(triple_pos[0][0], triple_pos[0][1], "TRIPLE", "error",
            "троек качественных прилагательных или наречий: %d - допустима одна"
            % len(triple_pos))

    qtrans_pos = []
    for idx, line in enumerate(lines):
        for m in RE_QTRANS.finditer(line):
            qtrans_pos.append((idx + 1, m.start(1) + 1))
    if len(qtrans_pos) > 1:
        for i in range(1, len(qtrans_pos)):
            add(qtrans_pos[i][0], qtrans_pos[i][1], "QTRANS", "error",
                "вопрос-переход №%d - допустим один на текст" % (i + 1))

    last_line_num, last_para = _find_last_paragraph(lines)
    if last_para:
        lower_para = last_para.lower()
        for starter in FINALE_STARTERS:
            if lower_para.startswith(starter):
                add(last_line_num, 1, "FINALE", "error",
                    'финал-резюме: предложение начинается с "%s"' % starter)
                break
        if RE_QA_FINALE.search(last_para):
            add(last_line_num, 1, "QA-FINALE", "error",
                "финал вопрос-ответ: закрывающий вопрос с мгновенным ответом")
        elif _is_short_single_sentence(last_para):
            add(last_line_num, 1, "PUNCH", "warn",
                "финал-панч: последний абзац - одно короткое предложение")

    issues.sort(key=lambda i: (i.line, i.col, i.code))
    return issues


def _mask_ignored_regions(text):
    lines = text.split("\n")
    in_fence = False
    fence_char = ""
    in_frontmatter = bool(lines) and lines[0].strip() == "---"

    for i, line in enumerate(lines):
        trimmed = line.strip()
        if i == 0 and in_frontmatter:
            lines[i] = "\x00" * len(line)
            continue
        if in_frontmatter:
            lines[i] = "\x00" * len(line)
            if trimmed == "---":
                in_frontmatter = False
            continue
        if trimmed.startswith("```") or trimmed.startswith("~~~"):
            fc = trimmed[:3]
            if not in_fence:
                in_fence = True
                fence_char = fc
            elif fc == fence_char:
                in_fence = False
            lines[i] = "\x00" * len(line)
            continue
        if in_fence:
            lines[i] = "\x00" * len(line)
            continue
        lines[i] = _mask_inline_backticks(line)
    return "\n".join(lines)


def _mask_inline_backticks(line):
    out = []
    in_code = False
    for ch in line:
        if ch == "`":
            in_code = not in_code
            out.append("\x00")
        elif in_code:
            out.append("\x00")
        else:
            out.append(ch)
    return "".join(out)


def _mask_urls(line):
    return RE_URL.sub(lambda m: "\x00" * len(m.group(0)), line)


def _find_all(s, sub):
    res = []
    start = 0
    while True:
        idx = s.find(sub, start)
        if idx < 0:
            return res
        res.append(idx)
        start = idx + len(sub)


def _is_phrase_boundary(s, start, length):
    if start > 0 and (s[start - 1].isalpha() or s[start - 1].isdigit()):
        return False
    end = start + length
    if end < len(s) and (s[end].isalpha() or s[end].isdigit()):
        return False
    return True


def _words(s):
    """Слова из букв и цифр с позициями, аналог [\\p{L}\\p{N}]+."""
    start = None
    for i, ch in enumerate(s):
        if ch.isalpha() or ch.isnumeric():
            if start is None:
                start = i
        elif start is not None:
            yield start, s[start:i]
            start = None
    if start is not None:
        yield start, s[start:]


def _has_mixed_cyr_latin(word):
    has_cyr = has_lat = False
    for ch in word:
        name = unicodedata.name(ch, "")
        if name.startswith("CYRILLIC"):
            has_cyr = True
        elif name.startswith("LATIN"):
            has_lat = True
        if has_cyr and has_lat:
            return True
    return False


def _is_emoji(ch):
    code = ord(ch)
    return 0x1F300 <= code <= 0x1FAFF or 0x2600 <= code <= 0x27BF


def _check_counted_phrases(lines, phrases, max_allowed, on_exceed):
    for phrase in phrases:
        matches = []
        for idx, line in enumerate(lines):
            lower = line.lower()
            for off in _find_all(lower, phrase):
                if _is_phrase_boundary(lower, off, len(phrase)):
                    matches.append((idx + 1, off + 1))
        if len(matches) > max_allowed:
            for i in range(max_allowed, len(matches)):
                on_exceed(matches[i][0], matches[i][1], i + 1, len(matches), phrase)


def _check_combined_phrases(lines, phrases, max_allowed, on_exceed):
    hits = []
    for idx, line in enumerate(lines):
        lower = line.lower()
        for phrase in phrases:
            for off in _find_all(lower, phrase):
                if _is_phrase_boundary(lower, off, len(phrase)):
                    hits.append((idx + 1, off + 1, phrase))
    hits.sort(key=lambda h: (h[0], h[1]))
    if len(hits) > max_allowed:
        for i in range(max_allowed, len(hits)):
            on_exceed(hits[i][0], hits[i][1], i + 1, hits[i][2])


def _find_last_paragraph(lines):
    i = len(lines) - 1
    while i >= 0 and lines[i].strip() == "":
        i -= 1
    if i < 0:
        return 0, ""
    end = i
    while i >= 0 and lines[i].strip() != "":
        i -= 1
    start = i + 1
    return start + 1, " ".join(lines[start:end + 1]).strip()


def _is_short_single_sentence(para):
    if len(para) > 45:
        return False
    if len(para.split()) > 5:
        return False
    terms = sum(1 for ch in para if ch in ".!?")
    return terms <= 1


def print_help():
    print("использование: mtlint <файл> [<файл>...]")
    print("  --no-emoji            не проверять эмодзи (то же, что --disable EMOJI)")
    print("  --disable CODE,CODE   выключить проверки по кодам: " + ",".join(all_rule_codes()))
    print("  --prompt              вместо отчёта вывести в stdout промпт для нейронки на исправление")
    print("  --help, -h            справка")
    print("  --version             версия")


def run(args):
    disabled = set()
    prompt_mode = False
    files = []

    i = 0
    while i < len(args):
        arg = args[i]
        if arg in ("--help", "-h"):
            print_help()
            return 0
        elif arg == "--version":
            print("mtlint " + VERSION)
            return 0
        elif arg == "--no-emoji":
            disabled.add("EMOJI")
        elif arg == "--prompt":
            prompt_mode = True
        elif arg == "--disable":
            if i + 1 >= len(args):
                print("mtlint: ожидается список кодов после --disable", file=sys.stderr)
                return 1
            i += 1
            _add_disabled(disabled, args[i])
        elif arg.startswith("--disable="):
            _add_disabled(disabled, arg[len("--disable="):])
        elif arg.startswith("-"):
            print("mtlint: неизвестный флаг: %s" % arg, file=sys.stderr)
            return 1
        else:
            files.append(arg)
        i += 1

    if not files:
        print_help()
        return 1

    has_error = False
    for path in files:
        try:
            with open(path, "rb") as fh:
                text = fh.read().decode("utf-8", errors="surrogateescape")
        except OSError as err:
            print("mtlint: %s: %s" % (path, err), file=sys.stderr)
            has_error = True
            continue
        issues = lint(text, disabled)
        if not issues:
            print("%s: чисто" % path)
            continue

        err_count = sum(1 for iss in issues if iss.severity == "error")
        warn_count = len(issues) - err_count
        if err_count > 0:
            has_error = True

        if prompt_mode:
            _print_prompt(path, text, issues, err_count, warn_count)
        else:
            for iss in issues:
                print("%s:%d:%d: %s[%s]: %s"
                      % (path, iss.line, iss.col, iss.code, iss.severity, iss.message),
                      file=sys.stderr)
            print("%s: замечаний: %d (ошибок: %d, предупреждений: %d)"
                  % (path, len(issues), err_count, warn_count), file=sys.stderr)

    return 1 if has_error else 0


def _add_disabled(disabled, value):
    for code in value.split(","):
        code = code.strip().upper()
        if code:
            disabled.add(code)


def _print_prompt(path, text, issues, err_count, warn_count):
    print("%s: замечаний: %d (ошибок: %d, предупреждений: %d)"
          % (path, len(issues), err_count, warn_count))
    print("Исправь текст ниже по списку замечаний линтера. Правила работы:")
    print("1. Исправь каждое замечание, не меняя смысл и остальной текст без необходимости.")
    print("2. Замечания BANNED (запрещённая фраза) и YAVL (является): перестрой предложение целиком, а не просто удали слова.")
    print('3. Замечания EMDASH (длинное тире), QUOTES (кавычки-ёлочки), EMOJI: замени механически - тире на дефис "-", ёлочки на прямые кавычки "..." или убери, эмодзи удали.')
    print("4. Замечания EXCL, ELLIPSIS, FINALE, TRIPLE, YO-MIX, CONN, QTRANS, QA-FINALE, PUNCH: исправь по смыслу, сохранив информацию.")
    print("5. Замечания HOMOGLYPH, SPACING: замени латинскую букву на кириллическую, поставь или убери пробел.")
    print("6. Замечание LATIN-SVC: замени латинское название сервиса русским словом со строчной (Telegram -> телеграм).")
    print("7. Верни только исправленный полный текст без комментариев и пояснений.")
    print()
    print("Список замечаний (формат файл:строка:колонка: КОД: сообщение):")
    for iss in issues:
        print("%s:%d:%d: %s: %s" % (path, iss.line, iss.col, iss.code, iss.message))
    print()
    print("Исходный текст:")
    print()
    print("````")
    print(text.rstrip("\n"))
    print("````")


def main():
    for stream in (sys.stdout, sys.stderr):
        try:
            stream.reconfigure(errors="surrogateescape")
        except (AttributeError, ValueError):
            pass
    sys.exit(run(sys.argv[1:]))


if __name__ == "__main__":
    main()
