# Judging the small pictures

*中文：把这份规则和 `batch-NN` 文件夹一起交给能看图的 AI，或者自己照着判断。说明见 [docs/SCAN.zh.md](../../docs/SCAN.zh.md)。*
*Français : donnez ces règles et le dossier `batch-NN` à une IA capable de lire des images, ou jugez vous-même. Guide : [docs/SCAN.fr.md](../../docs/SCAN.fr.md).*

You get a folder `batch-NN` with `questions.md` and one picture for every place. The picture is cut from the original book. Two or more readings of the same place stand under it: A, B, C ...

1. **Look at the picture first**, then at the readings. Only what is printed counts.
2. Nobody tells you which reading is the draft. Do not guess it, and do not open `keys/` or `items.json`.
3. **Do not vote.** Two readings that agree can both be wrong: engines correct misprints by themselves.
4. Look at every number, minus sign, exponent, root, fraction, accent and small word. Do not choose what makes more sense; choose what is printed.
5. Differences that are only layout, punctuation or capitals do not matter. Choose the reading whose words, numbers and signs are right.
6. Some places are known. If more than one of them is judged wrong, the whole batch has to be judged again.

Write `answers.json` into the same folder, one answer for every number:

```json
{
  "1": "A",
  "2": "other: what the picture shows, when no reading is right (the whole passage, as long as the readings)",
  "3": "misprint: what is printed => what would be right",
  "4": "unclear"
}
```

- `A`, `B` ...: this reading is what the picture shows.
- `other:` none of them is right.
- `misprint:` the book itself is wrong. Only when it is certain, for example a word that does not exist.
- `unclear`: it cannot be read, or the picture shows another place. Never guess; a person looks at it in the book.
