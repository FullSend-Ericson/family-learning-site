# From a scanned book to questions on the site: reading, comparing, checking

[← Main page](../README.md) · **English** · [中文](SCAN.zh.md) · [Français](SCAN.fr.md)

This is the procedure the original project really uses, written so that it depends on no particular book. The programs are in `p2/scan/`. **Only use books you have the right to use.** Pages, readings and answers stay in `run/scan/` and `content/`; they never go into git, and you should not upload them.

## 1. The whole way

| Step | Who | Command |
|---|---|---|
| 1. Three engines read every page | this computer | `read` |
| 2. The draft is compared with the other two, word by word and number by number | this computer | `compare` |
| 3. Mistakes are planted: how many are found? | this computer | `selftest` |
| 4. Every difference is judged from a small picture of the original | an AI or a person | `batch`, `score` |
| 5. The draft becomes questions | an AI or a person | rules: [BOOK.md](../p2/scan/BOOK.md) |
| 6. Questions and answers are checked against the book again; the maths is worked out | this computer and an AI | `verify`, `maths` |
| 7. The book for the site, with pictures of the original page | this computer | `build` |
| 8. 50 questions drawn by lot, compared with the book | a person | `sample` |

Six principles:
1. **The original PDF is only read.**
2. **The engine that made the draft cannot check itself.** The program refuses.
3. **Engines point at doubtful places. They do not decide, and they do not vote.** Two engines can make the same mistake, and they silently correct misprints. Only the picture of the original decides.
4. **Whoever judges does not know which reading is the draft**, and some places with a known answer are mixed in.
5. **When a calculation and the answer book differ, the answer is not simply changed.** Look at the question and at the answer in the book first.
6. **What was not checked is called not checked.** What cannot be read goes to a person; nobody guesses.

## 2. The tools

All reading happens on your own computer; no page is uploaded. Only when you ask an online AI for help in steps 4 and 5 do the pictures and texts you give it go to that company.

| Tool | Used for | Weak at |
|---|---|---|
| PyMuPDF (engine `text`) | text that is already in the PDF; page pictures, cutting | a scan has no text |
| Surya (`surya`) | the draft: formulas, tables, columns, places of figures | loses strokes of cancelled factors, frames round answers, ★; sometimes misreads exponents and the degree of roots |
| Apple Vision (`vision`) | checking words; quick, good with accents | unreliable with formulas; loses blanks |
| LightOnOCR (`lighton`) | checking words and formulas | gives no places; sometimes repeats itself for ever, such pages are marked |
| Whisper | recordings to text | leaves out passages: compare with the printed script |
| An AI that can see pictures, such as Claude | judging small pictures, making questions, solving maths again | costs money; the pictures leave your computer |

Who does what:

| Book | Draft | Checked by |
|---|---|---|
| Maths | `surya` | `lighton` for formulas and words, `vision` for words and numbers |
| Languages | `surya` or `vision` | the other two |
| PDF with text in it | `text` | `vision`, `lighton` |

## 3. Installation

Everything together runs only on a Mac with Apple silicon (macOS 14 or newer) with 15 GB of free space.

```
brew install uv llama.cpp ffmpeg
p2/scan/install.sh
```

Without Homebrew, install it first: https://brew.sh. The script downloads from official sources only and asks once before it starts; if it was interrupted, start it again and it goes on. At the end it reads a test page; `p2/scan/scan.sh check` does this at any time.

- Only the basics: `p2/scan/install.sh basic` (without LightOnOCR and Whisper).
- Everything goes into `~/.family-learning-scan`; delete this folder to remove it. Another place: set `SCAN_HOME`.
- Linux should be able to run `text` and `surya`; this was not tried. Windows is not supported.

## 4. Reading and comparing

Run everything in the main folder.

```
p2/scan/scan.sh read ~/Books/book.pdf --name book --engine surya,vision,lighton --lang fr,en --pages 5-20
p2/scan/scan.sh compare book --draft surya --with vision,lighton
p2/scan/scan.sh selftest book --draft surya --with vision,lighton
```

- **Work chapter by chapter.** Pages that were read are kept; after an interruption it goes on where it was.
- The draft is `run/scan/book/draft-surya.md`.
- `compare` works in both directions: what was read wrong, what is missing, what is too much. Differences in numbers, signs and equals signs come first, and places where every engine disagrees with the draft. Text that only stands in another order is no difference. The result is `compare/report.html`, with a picture of every place.
- `selftest` changes numbers and letters, removes words, changes signs and removes lines in a copy in memory, and reports how many of these mistakes are found. **This is the share of mistakes that is found, not the share of the text that is right.** Below 95 %, use another engine or a better scan.

Not compared: punctuation, capitals, layout.

## 5. An AI judges the small pictures, blind

```
p2/scan/scan.sh batch book
p2/scan/scan.sh score book 1
```

1. `batch` makes a folder with 50 places, plus about a tenth as many with a known answer. Each has a picture of the original and the different readings in a random order, without the name of the engine.
2. Give [JUDGE.md](../p2/scan/JUDGE.md) and this folder to an AI that can see pictures, or judge yourself. The answers go into `answers.json`. **It must not see `compare/keys/` and `items.json`.**
   With Claude Code you can say: “Judge run/scan/book/compare/batch-01 by the rules of p2/scan/JUDGE.md. Open only this folder.”
3. `score` looks at the known places first. **More than one wrong and the whole batch does not count**: delete `answers.json` and judge it again.
4. When it has passed, `compare/fixes.md` lists where the draft is wrong, where the book has a misprint, and what cannot be read. The program never changes the draft; you decide and correct it.
5. Repeat `batch` until nothing is left.

When the same misreading of the same engine was judged three times, it becomes a rule (`run/scan/misreads.json`) and is no longer listed, provided that another engine reads the same as the draft. Numbers and signs never become a rule. What was taken away is in `compare/taken-away.json`.

## 6. Making questions, and checking again

Give [BOOK.md](../p2/scan/BOOK.md), the corrected draft and the page pictures to an AI; it writes `questions.json`. Then:

```
p2/scan/scan.sh verify book questions.json --answers answers
p2/scan/scan.sh maths questions.json --own own.json
p2/scan/scan.sh figures book
```

After `--answers` comes the name of the answer book, which has to be read with `read` first; if the answers are in the same PDF, give the same name.

| Check | How | Finds mainly |
|---|---|---|
| Structure | numbers without a hole, as many answers as gaps, the answer is one of the choices | missing questions, shifted answers |
| Forwards | every sentence has to stand on its page of the book, word for word | wrong words and numbers |
| Backwards | every word of the page has to be in the questions | missing questions and sentences |
| Answers | every answer has to stand in the answer book | wrong answers |
| Filled in | read `filled.md`: every sentence with its answer | shifted answers, sentences that make no sense |
| Calculating | every a = b = c is worked out | lost minus signs, wrong exponents |
| Solving again | another AI sees only the questions, solves them, and the results are compared | wrong numbers in a question, wrong answers |
| Figures | cut out of the original PDF; ink at the edge is reported | figures that are cut off |

Read the lists of “not equal” and “not found” **to the last line**: real mistakes are usually in there. Look at the labels of a figure (lengths, letters) yourself; they can lie outside the cut.

## 7. Into the site

```
p2/scan/scan.sh build questions.json --scan book
cd p2/dev && go run .
```

The book goes into `content/`; the starter puts it beside the sample book. For a server, copy what is in `content/public` and `content/private` into the folders of the same name.

`--scan` adds the pictures “Original page”. When other text stands in a picture, only the parent sees it, not the child; the program lists these. **Look through the pictures yourself as well, to be sure that none shows an answer.**

`build` makes two types: gaps and multiple choice. For the other types of the site, follow `p2/public/js/22-ex-view.js` and the sample book. Maths textbooks (`public/mathbooks`) have another format; there is no program for them here.

## 8. Accepting the book, and afterwards

1. `p2/scan/scan.sh sample questions.json` draws 50 questions. A person compares them with the book. No AI looks at them before, and none is exchanged.

| Wrong | What to do |
|---|---|
| 0 | the book is done; it is not compared as a whole again |
| 1 or 2 | correct them, look for the same kind of mistake, done |
| 3 or more | stop and find the cause |

2. **Misprints of the book**: the site has the right wording, with a note under the question that does not give the answer away.
3. **Later**: when something looks wrong, the child opens “Original page”, then “Report”. Compare with the book: the site is wrong, the book is wrong, or the site is right. Make a backup before correcting. Earlier marks of the child are not changed automatically.

Recordings: `p2/scan/scan.sh audio file.mp3 --lang fr` writes the text and subtitles; compare them with the printed script.

### Misreadings that really happened

| Book | Read as | Found by |
|---|---|---|
| √s | √5 | comparing formula by formula |
| 2/5 | 2/3 | the picture |
| 3/B | 3/2 | calculating |
| minus sign before an answer | lost | solving again |
| fifth root | fourth root | the enlarged picture |
| (x+2) | (x²+2) | the picture |
| question 3, answer 1-4-5-7 | 31-4-5-7 | checking answer by answer |

### What is not found

- Places the scan shows badly and all engines misread in the same way.
- Single small numbers and single missing words are missed more easily than other mistakes.
- Very small damage in a figure.
- Questions without an official answer: this can be marked, but nothing proves the answer.

## 9. Licences, and what was tried

This repository contains none of the tools and models. The script downloads them from their official sources, and they keep their own licences:

| Tool | Program | Model |
|---|---|---|
| PyMuPDF | AGPL-3.0 (or a commercial licence) | — |
| Surya | Apache-2.0 | modified OpenRAIL-M: free for research, personal use and startups under 5 million dollars of funding or revenue; not for competing with the services of Datalab |
| LightOnOCR | Apache-2.0 | Apache-2.0 |
| MLX-VLM, mlx-whisper, PyObjC | MIT | original Whisper model: MIT |
| llama.cpp | MIT | — |
| Pillow | MIT-CMU | — |
| Apple Vision | part of macOS | — |

As found in December 2026; check again before commercial use.

**Tried**: every step on one Mac with Apple silicon, with three invented scanned pages, up to answering the questions on the site. **Not tried**: `install.sh` from the beginning on a new computer; Linux; a whole book with this version of the programs. So run `selftest` for every book, and always draw the 50 questions.
