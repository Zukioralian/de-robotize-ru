import unittest

from mtlint import lint


class TestLintRules(unittest.TestCase):
    def test_rules(self):
        cases = [
            ("banned", "В современном мире это так работает, и тут длинный хвост текста.", "BANNED"),
            ("yavl", "Кот является домашним животным, которое любит спать на диване.", "YAVL"),
            ("conn", "Тем не менее, это так. Тем не менее, мы продолжаем работать дальше.", "CONN"),
            ("quotes", "Он сказал «привет» и пошёл домой по длинной дороге вечером.", "QUOTES"),
            ("emdash", "Это — тире в длинном предложении, чтобы не сработал финал.", "EMDASH"),
            ("ellipsis", "Ну вот... И снова мы возвращаемся к этой длинной истории.", "ELLIPSIS"),
            ("excl", "Привет! Как дела! Вот такой вот длинный итоговый абзац получился.", "EXCL"),
            ("spacing", "Два  пробела внутри достаточно длинного обычного предложения.", "SPACING"),
            ("yo_mix", "Ёжик и еще раз ежик бегали по большому зеленому лесу весь день.", "YO-MIX"),
            ("homoglyph", "Пpивет мир, это длинное предложение для проверки одной буквы.", "HOMOGLYPH"),
            ("latin_svc", "Пиши в Telegram, если вдруг не сможешь найти нужную ссылку.", "LATIN-SVC"),
            ("finale", "Первый абзац.\n\nИтак, мы разобрали эту длинную историю до самого конца.", "FINALE"),
            ("qa_finale", "Первый абзац.\n\nСтоило оно того? Да.", "QA-FINALE"),
            ("punch", "Первый абзац.\n\nИтог один.", "PUNCH"),
            ("notjust", "Это не просто тест, а пример. Это не просто код, а длинная строка.", "NOTJUST"),
            ("triple", "Быстро, качественно и недорого. Просто, легко и понятно для всех.", "TRIPLE"),
            ("emoji", "Привет 😀 мир, это длинное предложение для проверки эмодзи.", "EMOJI"),
        ]
        for name, text, want_code in cases:
            with self.subTest(name=name):
                codes = [issue.code for issue in lint(text)]
                self.assertIn(want_code, codes)

    def test_ignored_regions(self):
        text = "<!-- mtlint:ignore -->\nВ современном мире — «привет»!"
        self.assertEqual(lint(text), [])

        masked = "Обычный текст с примером `В современном мире` и длинным финалом без резюме."
        self.assertEqual(lint(masked), [])


if __name__ == "__main__":
    unittest.main()
