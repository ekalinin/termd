# termd

A terminal markdown viewer that renders tables and diagrams correctly.

Existing terminal viewers often break tables (truncated headers, words split in the middle, misaligned rows with emoji or CJK text, cut-off URLs) and show mermaid diagrams as raw source. termd lays out tables by the real display width of every character and draws mermaid diagrams as text.

## Features

- **Tables** - widths are measured by grapheme clusters, so emoji (including ZWJ sequences and variation selectors) and CJK text keep columns aligned. Words are never split, headers are never truncated, and free width goes to the columns with long text. Column alignment from the markdown source is kept. A table that does not fit even at its minimum widths is emitted in full and can be scrolled horizontally in the pager.
- **Mermaid and PlantUML diagrams as text** - `sequenceDiagram`, `flowchart`/`graph` and `erDiagram` are drawn with box-drawing characters, `stateDiagram` as flowcharts, `mindmap` as an indented tree, and `gantt` as bars on a time axis. PlantUML sequence diagrams, state diagrams and mindmaps are drawn the same way, without Java or PlantUML. Any other diagram is shown as its source in a labelled frame instead of failing.
- **Frontmatter** - a YAML frontmatter block is shown as a table of its keys and values at the top of the document.
- **Syntax highlighting** - fenced code blocks with a known language are highlighted, with a dark or light theme chosen by the terminal background.
- **Color themes** - `dark` and `light` follow the color scheme of the terminal; ten named themes such as `dracula`, `nord` or `catppuccin-mocha` color headings, links, inline code, markers, alerts, tables and code with the palette of their scheme.
- **Clickable links** - links are OSC 8 terminal hyperlinks, so a table cell shows `docs` instead of a long URL.
- **Emoji shortcodes** - GitHub shortcodes such as `:rocket:` or `:white_check_mark:` are shown as their emoji. A shortcode right after a letter or a digit, as in `a:b:c`, stays text, as on GitHub, and shortcodes in code, link destinations, image alt text, HTML blocks and frontmatter are not replaced.
- **Paging** - long or wide output opens in `less -RS`.
- **Pipe-friendly** - when stdout is not a terminal, the output is plain text without escape sequences.

## Color themes

The same document in every [theme](#themes) at `--width 60`:

| `dark` | `light` | `dracula` |
|---|---|---|
| ![dark theme](docs/themes/dark.png) | ![light theme](docs/themes/light.png) | ![dracula theme](docs/themes/dracula.png) |

| `nord` | `onedark` | `monokai` |
|---|---|---|
| ![nord theme](docs/themes/nord.png) | ![onedark theme](docs/themes/onedark.png) | ![monokai theme](docs/themes/monokai.png) |

| `solarized-dark` | `solarized-light` | `gruvbox` |
|---|---|---|
| ![solarized-dark theme](docs/themes/solarized-dark.png) | ![solarized-light theme](docs/themes/solarized-light.png) | ![gruvbox theme](docs/themes/gruvbox.png) |

| `gruvbox-light` | `catppuccin-mocha` | `catppuccin-latte` |
|---|---|---|
| ![gruvbox-light theme](docs/themes/gruvbox-light.png) | ![catppuccin-mocha theme](docs/themes/catppuccin-mocha.png) | ![catppuccin-latte theme](docs/themes/catppuccin-latte.png) |

## Install

With Go 1.27 or later:

```sh
go install github.com/ekalinin/termd/cmd/termd@latest
```

Prebuilt binaries for Linux, macOS and Windows on amd64 and arm64 are attached to every [release](https://github.com/ekalinin/termd/releases). Unpack the archive for your platform and put `termd` on your `PATH`; `checksums.txt` holds the SHA-256 of every archive. On macOS, a binary downloaded with a browser is quarantined by Gatekeeper; `xattr -d com.apple.quarantine termd` removes the attribute. The Windows binaries are best-effort: termd does not enable virtual terminal processing in the console and was not tested on Windows.

From source:

```sh
git clone https://github.com/ekalinin/termd.git
cd termd
make build    # produces ./termd
```

`less` is optional. It is used for paging; version 566 or later is needed for clickable links inside the pager. Without `less`, termd prints directly.

## Usage

```sh
termd README.md             # render a file
termd docs/                 # render the README of a directory
cat README.md | termd       # render standard input
termd - < README.md         # same, explicitly
termd --width 60 doc.md     # lay out for 60 columns
termd doc.md > doc.txt      # plain text, 80 columns
termd main.go               # show a source file as code
termd --version             # print the version
```

| Flag | Values | Default | Description |
|---|---|---|---|
| `--width` | positive number | terminal width, or 80 when not a terminal | output width in columns |
| `--no-pager` | | off | print directly instead of paging through `less` |
| `--hyperlinks` | `auto`, `always`, `never` | `auto` | terminal hyperlinks; `auto` enables them only when stdout is a terminal |
| `--theme` | `auto` or a theme name | `TERMD_THEME`, or `auto` when it is not set | color theme, see [Themes](#themes); `auto` asks the terminal for its background color |
| `--html` | `render`, `source` | `render` | HTML in the document: `render` interprets its tags, see [HTML](#html); `source` shows it as written |
| `--base-url` | absolute URL | | base URL for relative links and images, see [Links](#links) |
| `--ascii` | | off | draw tables, lines, markers and diagrams with ASCII characters only, see [ASCII mode](#ascii-mode) |
| `--version` | | | print the version and exit |

Exit status: `0` when the document was rendered (even if some diagrams were shown as source), `1` when the file cannot be read, `2` on a usage error.

## Examples

A table at `--width 60`: short columns keep their full width, only the description wraps.

```text
Option  │ Type   │ Default │ Description
────────┼────────┼─────────┼────────────────────────────────
--width │ int    │ 80      │ Maximum output width in
        │        │         │ terminal columns, after which
        │        │         │ text wraps
--theme │ string │ auto    │ Color theme: auto or the name
        │        │         │ of a built-in theme
```

A mermaid sequence diagram with `autonumber`, activation and a note:

```text
┌────────┐     ┌─────┐
│ Client │     │ API │
└────┬───┘     └──┬──┘
     │            │
     │ 1. GET /doc│
     ├───────────►│
     │            ┃
     │            ┃ ┌─────────────┐
     │            ┃ │ check token │
     │            ┃ └─────────────┘
     │            ┃
     │ 2. 200 OK  ┃
     │◄┈┈┈┈┈┈┈┈┈┈┈┨
     │            │
```

A diagram type that is not supported yet:

```text
┌─ mermaid - classDiagram - not supported ┐
│ classDiagram                            │
│     class User                          │
└─────────────────────────────────────────┘
```

## How it works

### Output width and modes

In a terminal, termd lays the document out for the terminal width and emits styles, colors and hyperlinks. When stdout is not a terminal, it uses 80 columns and emits plain text. `--width` overrides the width in both cases, and `--hyperlinks=always` forces hyperlinks into a pipe.

### ASCII mode

termd draws tables, quote markers, lines, list bullets, frames and diagrams with Unicode characters, also in plain mode. With `--ascii`, every character that termd draws itself is ASCII, in a terminal and in a pipe:

| Element | Unicode | ASCII |
|---|---|---|
| table separators and rule | `│`, `─`, `┼` | `\|`, `-`, `+` |
| quote and alert marker | `│` | `\|` |
| thematic break and footnote line | `─` | `-` |
| list bullet | `•` | `*` |
| frame of diagram source and invalid frontmatter | `┌`, `─`, `┐`, `│`, `└`, `┘` | `+`, `-`, `\|` |
| `details` marker | `▾` | `v` |
| mindmap branches | `├──`, `│`, `└──` | `\|--`, `\|`, `` `-- `` |
| gantt bars: task, active task, done task, milestone | `█`, `▓`, `░`, `◆` | `#`, `=`, `-`, `*` |
| state diagram start, end, choice, fork and join | `●`, `◉`, `◇`, `━━━` | `*`, `(*)`, `<>`, `===` |
| line between concurrent regions of a state | `┈` | `.` |

Flowcharts, sequence diagrams, ER diagrams and the flowcharts of state diagrams are drawn by mermaid-ascii in its ASCII mode. In the text of a state, a `-` after a `-` and a `>` after a `-` or a `=` get a space before them instead of a look-alike character, so `a --> b` is shown as `a - - > b`. Styles, themes and hyperlinks do not change. The text of the document does not change: its non-ASCII characters, the emoji of shortcodes such as `:tada:`, the characters of references such as `&copy;` and the control pictures of control characters stay as they are. termd never turns the mode on by itself, also when the locale is not UTF-8.

### Control characters

The control characters of a document reach the terminal as visible characters, so a document cannot change the window title, write the clipboard or redraw the screen. Every C0 control character except tab and line feed, and DEL, is shown as its Unicode control picture, one column wide: ESC as `␛`, BEL as `␇`, NUL as `␀`, DEL as `␡`. C1 control characters and bytes that are not valid UTF-8 are shown as `�`. This applies to all text of the document, including code blocks, link destinations, frontmatter and diagrams, and to control characters written as character references (`&#27;`) or YAML escapes (`"\e"`). CRLF and a lone CR are line endings, as in CommonMark. The styles and hyperlinks termd emits itself do not change.

### Paging

When stdout is a terminal and the output is taller than the screen, or has a line wider than the screen, termd shows it in `less -RS`: `-R` passes styles and hyperlinks through, `-S` keeps wide tables and diagrams unwrapped so they scroll horizontally with the arrow keys. `$PAGER` is not used, because a pager without these two behaviors breaks wide blocks and links.

### Links

With hyperlinks enabled, a link shows only its text and opens its destination when clicked (Cmd+click in iTerm2). With hyperlinks disabled, a link is written as `text (url)`, and images as `[image: alt] (url)`, or `[image] (url)` when the image has no alt text. URLs are never truncated.

With hyperlinks enabled, a bare URL or a URL in `<` and `>` of a GitHub issue, pull request, discussion or commit is shown the way GitHub shows it, and a click opens the full URL: `https://github.com/ekalinin/termd/pull/19` as `ekalinin/termd#19`, a link to a comment (`#issuecomment-...`, `#discussion_r...`, `#discussioncomment-...`) as `owner/repo#N (comment)`, a link to a review (`#pullrequestreview-...`) as `owner/repo#N (review)`, and a commit (`/commit/SHA`, `/pull/N/commits/SHA`) as `owner/repo@` and the first 7 characters of the SHA. Links with their own text, other hosts and other GitHub pages, such as repositories and files, are shown as written. With hyperlinks disabled, the URL is shown in full.

With hyperlinks disabled, a link or an image in a table cell shows its text and a marker such as `[1]` instead of the URL, so a long URL does not widen its column. The URLs are listed below the table after a blank line, one per line, as `[1] https://...`; links with the same URL share a marker, and every table starts from `[1]`. A bare URL in a cell is shown as its GitHub text, such as `ekalinin/termd#19`, or else as its host, such as `example.com`. An email address stays in the cell as written.

When the document is read from a file and `--base-url` is not given, relative destinations of links and images, such as `docs/guide.md` or `../img/arch.png`, are resolved against the directory of the file and become `file://` URLs with the host name of the machine, for example `file://myhost/home/me/project/docs/guide.md`, so a click opens the target with the default application of the system. The fragment of a destination (`guide.md#setup`) is kept, its query (`logo.png?raw=true`) is dropped. Absolute URLs, `#section` links and destinations that start with `/` are left as written; GitHub reads `/docs/x.md` as relative to the repository root, which termd does not know. A document read from stdin has no directory, so without `--base-url` its links are left as written too. With hyperlinks disabled, `text (url)` always shows the destination as written in the document.

With `--base-url URL` and hyperlinks enabled, relative destinations of a document from a file or from stdin are resolved against `URL` instead of the directory of the file, for example `curl -s https://raw.githubusercontent.com/o/r/main/README.md | termd --base-url https://github.com/o/r/blob/main/`. The URL is resolved as in a browser: a directory must end with `/`, while the URL of the document itself works as is, so with `--base-url https://raw.githubusercontent.com/o/r/main/README.md` the link `docs/guide.md` opens `https://raw.githubusercontent.com/o/r/main/docs/guide.md`. A destination that starts with `/` loses the `/` and is resolved the same way, which matches GitHub when the base is the root of the repository, and `//host/x` gets the scheme of the base. The fragment and the query of a destination are kept; absolute URLs and `#section` links are left as written. The value must be an absolute URL with a host, or a `file:` URL with an absolute path such as `file:///home/me/project/`. With hyperlinks disabled, the flag changes nothing.

### Footnotes

A footnote reference is shown as `[1]`. Footnotes are numbered in the order of their first reference, not by their labels. The definitions are shown at the end of the document, after a horizontal line, as a numbered list in the order of their numbers; a definition with several paragraphs is laid out like a list item. A definition that is never referenced is not shown. The reference is not a hyperlink, because a terminal hyperlink cannot jump to another place of the output, and there are no back-references from a definition to its reference.

### Definition lists

A paragraph followed by lines that start with a colon and a space is a definition list, as in PHP Markdown Extra:

```markdown
Term
: Definition of the term.
```

Every line of the paragraph is a term of its own, so two lines followed by one definition give two terms that share it. A term can have several definitions, each starting with its own `: ` line, and indented lines after a definition continue it, including further paragraphs and code blocks. A line that starts with `:` without a space after it, such as `:not`, stays text.

Each term is shown on its own line, in bold in a terminal, and its definitions follow it indented by 4 columns, with wrapped lines and further blocks indented the same way. No theme colors a term; inline code and links in it keep their colors. The list has no blank lines, unless a definition has a blank line before it in the source or consists of more than one block: then a blank line separates the definitions from each other and from the term that follows them.

GitHub does not support definition lists and renders such text as one paragraph, `Term : Definition of the term.`

### HTML

HTML in a document, such as the centered logo and the row of badges at the top of many READMEs, is shown by its tags instead of its source:

| Tag | Output |
|---|---|
| `img` | `[image: alt]` linked to `src`, like a markdown image; `[image]` without `alt` |
| `a href` | a link around its content, like a markdown link |
| `p`, `div` | paragraphs; `align` and other attributes are ignored |
| `br` | a line break, also in a table cell |
| `h1` to `h6` | a heading |
| `details`, `summary` | `▾` and the summary on one line, or `▾ Details` without a summary, and the content below it indented by 2 columns; the content is always shown |
| `kbd`, `code` | the inline code style |
| `b`, `strong`, `i`, `em` | bold, italic |

Any other tag is removed and its text is kept: `x<sup>2</sup>` reads `x2`, and `<picture>` shows the `img` inside it. The content of `script` and `style` and HTML comments are removed. A placeholder in text such as `ssh user@<host>` is read as a tag and removed as well, as on GitHub. Links and images from HTML follow the rules of [Links](#links).

Markdown inside an HTML block is not parsed, as in CommonMark: `<div>**bold**</div>` reads `**bold**`. A `details` holds the markdown blocks between the lines `<details>` and `</details>` when blank lines separate them from the tags; a `details` that is never closed ends with the list item, the block quote or the document it is in. Text that cannot be read as a tag, such as an unclosed `<p align="center`, is shown as text.

`--html=source` shows HTML as written in the document.

### Themes

A theme sets the colors of the whole document. `--theme` selects it; without the flag, the `TERMD_THEME` environment variable does, and without both termd uses `auto`. A `--theme` on the command line, `--theme=auto` included, wins over the variable, and the variable is then not checked. An unknown name in the value that is used is a usage error with exit status 2, also when the output goes to a pipe; the message names the flag or the variable and lists the valid values, which `termd --help` lists too.

`dark` and `light` use the attributes and the basic colors of the terminal, so they follow its color scheme: bold headings, cyan inline code, underlined blue links, faint list markers, horizontal lines and quote markers, alerts in their colors, bold table headers and frontmatter keys. They differ only in the colors of code blocks, chroma's `github-dark` and `github` styles. `auto` picks one of them, see "Code highlighting".

The other themes use 24-bit colors from the palette of their color scheme, and the chroma style of the same name for code blocks: `dracula`, `nord`, `onedark`, `monokai`, `solarized-dark`, `solarized-light`, `gruvbox`, `gruvbox-light`, `catppuccin-mocha` and `catppuccin-latte`. Headings, table headers and frontmatter keys are bold in the heading color of the theme, links are underlined in its link color, list markers, horizontal lines, quote markers and table borders take its marker color without being faint, and alerts take its blue, green, purple, yellow and red. These themes never query the terminal and do not adapt to its background: `solarized-light`, `gruvbox-light` and `catppuccin-latte` are made for a light background, the others for a dark one.

In every theme, the style of an inner element wins: inline code in a link keeps the inline code color, a link in a heading takes the link color and stays bold. No theme colors paragraph text, emphasis, footnote references, task checkboxes or diagrams, and no theme sets a background color. In a pipe, the output is the same with every theme.

### Code highlighting

A fenced code block is highlighted when the first word of its info string names a language known to [chroma](https://github.com/alecthomas/chroma) (names and common aliases such as `js`, `sh`, `yml`). Blocks without a language or with an unknown one are shown without colors; the text of a block is never changed.

With `--theme=auto`, termd asks the terminal for its background color (OSC 11) and waits at most 100 ms for the answer; a light background selects the `light` theme, anything else the `dark` one. Since the two differ only in code colors, the query is sent only when the document has a code block to highlight. A theme name never sends the query. Code colors and the colors of the named themes are 24-bit when `COLORTERM` is `truecolor` or `24bit`, and the nearest 256-color palette colors otherwise.

### Code files

When chroma recognizes the name of the input file as a language other than markdown or plain text, by its extension or by its whole name (`main.go`, `config.yaml`, `Makefile`, `Dockerfile`), termd shows the whole file as one code block instead of parsing it as markdown: every line as it is in the file, never wrapped, highlighted in a terminal, and scrolled horizontally in the pager when a line is wider than the screen. In a pipe, the output is the text of the file, with control characters and line endings handled as described in "Control characters".

Markdown files, plain text files such as `notes.txt`, files with a name chroma does not recognize (for example `README` without an extension) and standard input are rendered as markdown. The choice is made by the file name only, never by the content.

### Diagrams

Fenced blocks with the info string `mermaid`, `plantuml` or `puml` are treated as diagrams. Supported mermaid diagrams are drawn with [mermaid-ascii](https://github.com/AlexanderGrooff/mermaid-ascii):

- `sequenceDiagram`: participants and actors with aliases, messages, self-messages, notes (`left of`, `right of`, `over`), `loop`, `alt`/`else`, `opt`, `par`/`and`, `critical`, `break`, `rect`, activation (`activate`/`deactivate` and `+`/`-`), `autonumber`, `box`.
- `flowchart` and `graph`: directions, subgraphs, edge labels, node shapes including decisions.
- `erDiagram`: entities and relationships with cardinality markers and labels.

termd draws a `mindmap` itself, as an indented tree like the output of the `tree` command: the root on the first line and every other node after `├── ` or `└── `. A node is a child of the nearest node before it with less indentation, as in Mermaid. Only the text of a node is shown: shapes such as `((circle))` or `[square]`, `::icon(...)` and `:::class` lines are dropped, and so are the `**` and `*` markers of a markdown string. `<br>` and a line break in a markdown string continue the text on the next line, and a long text wraps under the start of its text. A mindmap with more than one root is shown as source.

termd also draws a `gantt` chart itself, as bars on a time axis: the task names on the left under their sections, and a bar for every task on the right, scaled to the output width. The line above the bars shows the start and the end of the chart in the `axisFormat`, or only the start when the bars are too narrow for both. The dates follow Mermaid: a start date, `after`, or the end of the task before; an end date, a duration such as `3d` or `24h`, or `until`; `dateFormat`, `excludes` with `weekends`, weekday names and dates, `includes`, `weekend` and `inclusiveEndDates`. Dates are read in UTC. A `done` task is drawn with `░`, an `active` one with `▓`, the other tasks with `█`, and a milestone as `◆`; `crit` does not change the bar. Long task names wrap so that the bars keep at least 20 columns. A chart with an unknown task in `after` or `until` is shown as source, where Mermaid would place the task at today's date.

A `stateDiagram` or `stateDiagram-v2` is drawn as a flowchart, with the same renderer and width fitting: a state is a box with its description or its id, and a transition is an arrow with its label. `[*]` is a box `●` at the start and `◉` at the end, a `<<choice>>` is `◇`, and a `<<fork>>` or a `<<join>>` is `━━━`. A composite state (`state X { ... }`) is a box in the diagram around it, and its inside is drawn as a separate diagram below, under a line with its name; every concurrent region (`--`) is a separate diagram, and the regions are divided by a line of `┈`. A transition into a state inside a composite state ends at the composite state. Notes are listed under the diagram of their state, as `State: text`. `direction` sets the direction of the diagrams; `classDef`, `class`, `style` and `:::class` are ignored.

In flowcharts and state diagrams, arrows between the same two nodes in opposite directions can share the same space. If a label is lost in the drawing, termd lists the labels for that pair below the diagram with their directions, for example `Done --> Error: fallback` and `Error --> Done: ignore`. When boxes have the same caption, termd uses the original IDs to distinguish states referenced by notes, including links into a nested state. It checks names across the whole state diagram, including the start and end symbols for `[*]`. If the resulting name is already taken, termd adds a number such as `#2`. Line breaks in the boxes are preserved. Labels on separate paths stay on the arrows, even when they share the same text.

A frontmatter `title` is printed above the diagram. A flowchart that is too wide is first compacted. If compacting fails, termd retries with normal spacing. If a horizontal graph still does not fit, termd tries a top-to-bottom layout. Redrawing overlapping labels keeps the selected direction. To keep neighbouring labels and arrowheads visible, termd can put IDs on a separate line and use a wider drawing. A diagram that still does not fit is emitted in full and scrolls horizontally in the pager.

PlantUML sequence diagrams are translated into mermaid sequence diagrams and drawn the same way; no external program runs. Constructs without a mermaid counterpart are approximated: `boundary`, `control`, `entity`, `database`, `collections` and `queue` are participants, arrow decorations such as `->x` or `-[#red]>` and the box of a `group` are dropped, the label of a `group`, a divider `== ... ==`, `ref over` and `note across` become notes, and the lines of a multi-line note are joined. Layout and style lines such as `skinparam`, `hide footbox`, `...` and `|||` are ignored. A line that termd cannot read shows the diagram as source labelled with its number, for example `unsupported line 7`. PlantUML mindmaps (`@startmindmap`, with `*`, `+` or `-` for the depth) are drawn as the same indented tree as mermaid mindmaps. PlantUML state diagrams are drawn as mermaid state diagrams: arrow directions such as `-down->`, styles such as `-[#red]->` and colors are ignored, `||` separates regions like `--`, `<<start>>` and `<<end>>` are drawn as `●` and `◉`, `[H]` and `[H*]` are states `H` and `H*` in their composite state, `left to right direction` lays the diagrams out from left to right, and a `note on link` is listed with the states of its transition. The type of a PlantUML block comes from its `@start` line and its keywords, so a class or activity diagram is shown as source labelled with its type.

Everything else (other mermaid and PlantUML types, a diagram with a syntax error) is shown as source in a frame labelled with the language, the diagram type and the reason. One broken diagram never stops the rest of the document from rendering.

### Frontmatter

A document whose first line is `---`, which has a closing `---` or `...` line and holds a YAML mapping between them, starts with a table of the keys and their values, in source order and without a header row. A list is shown as its items separated by commas, a nested mapping as one `key: value` line per entry, a multi-line string with its line breaks, and deeper nesting as one-line YAML. The table is laid out like any other table.

A block that is not valid YAML is shown as source in a frame labelled `frontmatter - invalid YAML`, and the rest of the document is rendered as usual. An empty or comment-only block is omitted. Anything else that starts with `---`, for example a horizontal rule followed by text, is rendered as markdown.

### Alerts

A block quote whose first line is `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]`, alone on the line and in any case, is shown as a GitHub alert: the marker line is replaced by the title `Note`, `Tip`, `Important`, `Warning` or `Caution`, and the rest of the quote follows under it. In a terminal the title is bold, and the title and the quote marker take the color of the alert type: with the `dark` and `light` themes from the terminal palette, blue for a note, green for a tip, purple for important, yellow for a warning and red for a caution, and with the other themes from the palette of the theme. In plain text the title follows the usual quote marker. A quote with another marker, such as `[!FOO]`, or with text after the marker on the same line stays a regular quote. Alerts have no icons, because terminals disagree on the width of emoji.

## Limitations

- `classDiagram` and PlantUML diagrams other than sequence diagrams, state diagrams and mindmaps are shown as source.
- Emoji inside diagram labels can misalign, because the diagram library measures text by code points.
- The `box` group frame in sequence diagrams overlaps message lines visually; the diagram stays correct.
- Terminals disagree on the width of emoji with a variation selector (for example `⚠️`). termd follows Unicode and counts 2 columns; in iTerm2 this matches the "Use Unicode version 9+ widths" setting.
- GNU screen does not support hyperlinks; use `--hyperlinks=never` there.
- Background detection works on macOS, Linux and the BSDs; elsewhere the dark theme is used unless `--theme` or `TERMD_THEME` is given.
- TOML (`+++`) frontmatter is rendered as markdown.
- HTML tags without a row in the [HTML](#html) table lose their layout: `<hr>` is not shown, the whitespace of `<pre>` collapses, the items of `<ul>` and `<li>` run together and HTML tables lose their columns. `--html=source` shows such HTML as written.

## Roadmap

- A built-in pager as an option instead of `less`.
- Inline images and a built-in TUI.

## Development

```sh
make          # list targets
make check    # format check, go.mod tidiness check, go vet (host and Windows) and tests
make run      # render testdata/regression.md
make run FILE=README.md
make golden   # regenerate golden files after an intended output change
make screenshots  # render the theme screenshots into docs/themes
```

| Path | Contents |
|---|---|
| `cmd/termd/` | CLI: flags, input, width and terminal detection, pager |
| `internal/render/` | markdown AST walk and block layout |
| `internal/text/` | display width, word wrapping, styled spans |
| `internal/table/` | table layout |
| `internal/diagram/` | diagram detection, mermaid-ascii adapter, framed-source fallback |
| `internal/highlight/` | syntax highlighting |
| `internal/theme/` | color themes |
| `internal/style/` | SGR and OSC 8 escape sequences |
| `internal/termbg/` | terminal background color query |
| `internal/golden/` | golden-file test helper |
| `testdata/` | markdown fixtures and golden outputs |
| `docs/themes/` | theme screenshots for the README |
| `openspec/` | specifications and change proposals |

### Golden files

A golden file is a committed file that holds the expected output of a test. The test renders its input, compares the result byte by byte with the golden file and fails on any difference, printing both versions (`--- want` and `--- got`). This fits termd well: its output is deterministic for a given input, width and mode, and a whole screen of text is easier to review as a file than as assertions in code.

The golden files and the tests that use them:

- `testdata/golden/<name>.w<width>.<mode>.golden` - every `testdata/<name>.md` rendered at widths 40, 60 and 80 in `plain` and `styled` modes (`TestGolden` in `internal/render`).
- `testdata/golden/<file>.styled.golden` - every file in `testdata/codefiles/` rendered as a code file in `styled` mode; its `plain` output must be the file itself (`TestCodeFileGolden` in `internal/render`).
- `testdata/golden/theme.<name>.golden` - `testdata/themes/sample.md` rendered at width 60 in `styled` mode with every theme (`TestThemeGolden` in `internal/render`).
- `internal/diagram/testdata/<name>.golden` - every diagram fixture in the same directory, rendered at width 200 (`TestGolden` in `internal/diagram`).
- `internal/highlight/testdata/<lang>.<theme>.<depth>.golden` - code samples in `go`, `python` and `sh` with the `dark` and `light` themes in `truecolor` and `256` colors (`TestHighlightGolden` in `internal/highlight`).

Styled golden files contain escape sequences: `cat` shows them as colors in a terminal, `cat -v` shows the codes themselves.

Adding a fixture:

1. Create `testdata/<name>.md` (or a diagram fixture in `internal/diagram/testdata/`).
2. Run `make golden` to create its golden files.
3. Read the new files and check that the output is what termd should produce.
4. Commit the fixture together with its golden files.

Changing the output on purpose:

1. Change the code and run `make test`; the affected golden tests fail and show the differences.
2. When every difference is intended, run `make golden`.
3. Review the result with `git diff` and commit the code and the golden files together.

When a golden test fails after a change that should not affect the output, it has found a regression: fix the code, do not update the golden files. Never run `make golden` just to make the tests pass without reading the diff.

Useful commands:

```sh
# one fixture, width and mode
go test ./internal/render -run 'TestGolden/tables/60/plain'
# one diagram
go test ./internal/diagram -run 'TestGolden/er$'
# update the golden files of one fixture only
go test ./internal/render -run 'TestGolden/tables' -update
```

The `-update` flag exists only in the packages with golden tests, so pass it per package, as `make golden` does; `go test ./... -update` fails with `flag provided but not defined: -update`.

### Theme screenshots

The screenshots in [Color themes](#color-themes) are PNG files in `docs/themes/`, one per theme. `make screenshots` makes them from the theme showcase of the landing page: `go run ./cmd/termd-site -shots DIR` writes one page per theme with the showcase document at 60 columns, Google Chrome takes a screenshot of each page, and ImageMagick trims it. Both have to be installed; set `CHROME` when Chrome is not at its macOS location. Run it after changing a palette or `internal/site/themes.md`, and commit the files with the change. `make check` fails when a theme has no screenshot or the README does not show it.

### Releases

A release is published from `main` by the Release workflow. It runs `make check`, builds the archives with [GoReleaser](https://goreleaser.com) and creates the version tag only after everything was uploaded:

```sh
gh workflow run release.yml -f version=vX.Y.Z
```

The same build runs locally without publishing:

```sh
make release-check      # validate the GoReleaser config
make release-snapshot   # build the release archives into dist/
```

## Acknowledgements

termd is built on [goldmark](https://github.com/yuin/goldmark) (markdown parsing), [mermaid-ascii](https://github.com/AlexanderGrooff/mermaid-ascii) (diagrams), [chroma](https://github.com/alecthomas/chroma) (syntax highlighting) and [uniseg](https://github.com/rivo/uniseg) (display width).

## License

MIT, see [LICENSE](LICENSE).
