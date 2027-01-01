# From the draft to questions.json

*中文：把这份规则、初稿和页图交给 AI，让它整理成 `questions.json`；也可以自己写。说明见 [docs/SCAN.zh.md](../../docs/SCAN.zh.md)。*
*Français : donnez ces règles, le brouillon et les images des pages à une IA pour obtenir `questions.json`, ou écrivez-le vous-même. Guide : [docs/SCAN.fr.md](../../docs/SCAN.fr.md).*

You get `draft-<engine>.md` (what an engine read, page by page), the pictures in `pages/`, and, when there is one, the draft of the answer book. Work one chapter at a time. Write this:

```json
{
  "book": {"id": "my-book", "title": "My book", "level": "A2", "subject": "fr", "exam": "delf-b1"},
  "units": [{"title": "Unit 1", "exercises": [
    {"id": "my-book-p12-1", "label": "Exercice 1", "page": 12, "answerPage": 140, "type": "gap",
     "inst": "Complétez avec le verbe « être » au présent.",
     "items": [{"n": "1", "text": "Nous {{1}} ici et vous {{2}} là.", "answers": [["sommes"], ["êtes"]]}]},
    {"id": "my-book-p12-2", "label": "Exercice 2", "page": 12, "answerPage": 140, "type": "mcq",
     "inst": "Choisissez la bonne réponse.",
     "items": [{"n": "1", "text": "Combien font 3 fois 4 ?", "opts": {"A": "7", "B": "12"}, "answers": [["B"]], "solution": "$3 \\cdot 4 = 12$"}]}
  ]}]
}
```

| Field | Meaning |
|---|---|
| `book.id` | small letters, digits, `-` |
| `book.exam` | an `id` from `public/catalog.json`; it decides the shelf |
| `page`, `answerPage` | pages **of the PDF**, counted from 1 |
| `label` | how the book names the exercise; only used to find it on the page |
| `type` | `gap` (gaps in the text) or `mcq` (choices) |
| `text` | `{{1}}`, `{{2}}` ... for the gaps, counted again in every question |
| `answers` | one list for every gap: the answer of the book first, then other spellings that are also right |
| `unofficial` | `true` when the book gives no answer and this one is your own |
| `solution` | optional; formulas in `$...$`. It is only used for checking and does not go to the site |

Rules:

1. **Copy, never improve.** Text, numbers, signs and accents exactly as printed. Look at the picture of the page where the draft is doubtful.
2. Engines lose these things, look for them: strokes through cancelled factors, frames round answers, stars, blanks to fill in, minus signs, exponents, the degree of a root.
3. The questions of an exercise are numbered without a hole, and there are as many as in the book. Leave nothing out without saying so.
4. A list of answers that stands before the questions must not become part of the question: a child would see it.
5. Answers come from the answer book only. When there is none, work it out and set `"unofficial": true`.
6. When your own result and the answer book differ, do not change the answer. Look at the question and at the answer on their pages, then report it.
7. A misprint of the book: write the right wording, and list what is printed, what you wrote, and the page.
8. At the end, list what you could not read. Do not guess.

Maths, as an extra check: another AI, or a new conversation, gets **only the questions without the answers**, solves them and writes `own.json`, for example `{"my-book-p12-2": {"1": ["3*4"]}}`. Then run `scan.sh maths questions.json --own own.json`.
