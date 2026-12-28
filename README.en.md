[Русская версия](README.md)

# de-robotize-ru

![de-robotize-ru: a skill for Russian texts and the mtlint linter](assets/banners/banner-stack.svg)

A skill for writing and editing Russian texts. It helps cut speech clichés and bureaucratic filler, keep a live rhythm, and avoid inventing details. The package includes `mtlint`, a command-line linter for mechanical checks.

## What is inside

- `.agents/skills/de-robotize-ru/SKILL.md`: the main skill file and the workflow.
- `.agents/skills/de-robotize-ru/references/`: rules for vocabulary, rhythm and typography, the pre-writing survey, linter instructions, and the checklist.
- `.agents/skills/de-robotize-ru/examples/`: a text before and after editing.
- `mtlint/`: Go source and tests for the linter.

The skill is made for agents that load `SKILL.md` together with its linked files. How you install it depends on the agent. The package is MIT licensed; the license text is in `LICENSE`.

## Install the skill

Copy `.agents/skills/de-robotize-ru/` into the same path in your project. For a global installation, put it in your agent's skills folder.

After installing, check that `references/` and `examples/` are still next to `SKILL.md`: the main file links to them.

## Build and run `mtlint`

You need Go with module support. From the repository root:

```bash
cd mtlint
go test ./...
go build -o mtlint .
```

Check a file and get suggestions:

```bash
./mtlint --prompt path/to/draft.md
```

### Add `mtlint` to `PATH`

To run `mtlint` from any folder, build the binary into a permanent location such as `~/.local/bin`:

```bash
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/mtlint" .
```

Add that folder to `PATH` for the current terminal:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

To keep the setting in new terminals, add the line to your shell startup file, usually `~/.bashrc` for Bash or `~/.zshrc` for Zsh. Then open a new terminal, or run `source ~/.bashrc` or `source ~/.zshrc` for your file.

Check that the shell finds the program:

```bash
command -v mtlint
mtlint --help
```

You can also ask an AI agent to build the program and set up `PATH`. For example:

> Build `mtlint`, make it available as a command from any directory, and check that it works.

Without suggestions:

```bash
./mtlint path/to/draft.md
```

Exit codes: `0` means no findings, `1` means findings were reported, and `2` means a usage or file error.

### Disable checks

Turn a rule off only when the wording is justified by the task:

```bash
./mtlint --disable EMDASH,QUOTES path/to/draft.md
```

The list of codes and how they map to user exceptions is in `.agents/skills/de-robotize-ru/references/linter-and-checklist.md`.

## How the text check works

The skill first asks about preferences if the user has not set any for the project or session. For a brief correction, a direct translation, or a task that already states its requirements, it skips the survey. Then it makes a structure pass and a meaning pass, and after that runs the linter on the file if `mtlint` is available. The linter does not replace a manual check of rhythm, stance, and factual accuracy.

If the linter is not built, or the text arrives right in the message, the skill walks the checklist by hand.

## Linter limits

`mtlint` checks a limited set of language and typography rules. It can be wrong on quotations, names, and deliberate stylistic choices. Judge each finding in context instead of fixing it automatically. A clean lint result on its own does not prove the text sounds natural or that its facts check out.
