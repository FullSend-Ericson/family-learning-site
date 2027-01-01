# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""Small tests without engines and without a PDF; only Python 3.12 is needed: python3 p2/scan/test_scan.py"""
import json, sys, tempfile, unittest
from pathlib import Path
sys.path.insert(0, str(Path(__file__).parent))
import book, compare, engines, maths


def reading(*L): return {"lines": [{"t": t, "b": [.1, .1 + i * .03, .9, .12 + i * .03]} for i, t in enumerate(L)], "figs": []}
def toks(t): return [k.s for k in compare.tokens([compare.clean(t)])[1]]
def places(a, **o): return compare.page_items(compare.page(reading(*a)), {e: compare.page(reading(*b)) for e, b in o.items()})


Q = {"book": {"id": "demo2", "title": "T"}, "units": [{"title": "U", "exercises": [
    {"id": "a", "label": "Exercice 1", "page": 1, "type": "gap", "inst": "Complétez.", "items": [{"n": "1", "text": "Nous {{1}} ici et vous {{2}} là.", "answers": [["sommes"], ["êtes"]]}, {"n": "2", "text": "Il {{1}} 12 ans.", "answers": [["a"]]}]},
    {"id": "b", "page": 1, "type": "mcq", "inst": "Choisissez.", "items": [{"n": "1", "text": "Le soir", "opts": {"A": "19 heures", "B": "7 heures"}, "answers": [["A"]]}]}]}]}


class Compare(unittest.TestCase):
    def test_formula_and_text_are_the_same(self):
        self.assertEqual(toks(r"<p>x</p>"[3:4] + r" $\cdot 3 \leq \sqrt{5}$"), toks("x · 3 ≤ √5")); self.assertEqual(toks("2x − 7"), toks("2x - 7")); self.assertEqual(toks("1,000"), ["1000"]); self.assertEqual(toks("3,5"), ["3.5"])

    def test_minus_is_seen_and_hyphen_is_not(self):
        self.assertIn("-", toks("x = -3")); self.assertNotIn("-", toks("peut-être"))

    def test_word_divided_at_the_end_of_a_line(self):
        self.assertEqual([t.s for t in compare.tokens(["la diffé-", "rence est"])[1]], ["la", "différence", "est"])

    def test_every_kind_of_mistake_is_a_place(self):
        good = ["Nous sommes ici depuis 15 minutes et nous attendons", "le pain de la boulangère qui arrive à 8 heures"]
        for bad in (good[0].replace("15", "16"), good[0].replace("sommes", "sommet"), good[0].replace(" ici", ""), good[0].replace("attendons", "")): self.assertEqual(len(places([bad, good[1]], v=good, l=good)), 1, bad)
        self.assertEqual(len(places([good[0]], v=good)), 1); self.assertEqual(places(good, v=good, l=good), [])

    def test_numbers_and_signs_come_first(self):
        a = ["on trouve x = 5 et puis on continue avec la suite du texte"]; self.assertTrue(places(a, v=[a[0].replace("=", "<")], l=a)[0]["first"]); self.assertFalse(places(a, v=[a[0].replace("suite", "suito")], l=a)[0]["first"]); self.assertTrue(places(a, v=[a[0].replace("suite", "suito")])[0]["first"])

    def test_moved_columns_are_no_difference(self):
        a, b = "un deux trois quatre cinq", "six sept huit neuf dix"; self.assertEqual(places([a, b], v=[b, a]), [])

    def test_a_moved_mistake_is_still_found(self):
        a, b = "un deux trois quatre cinq six", "sept huit neuf 15 dix onze douze treize"; self.assertTrue(places([a, b], v=[b.replace("15", "16"), a]))

    def test_rule_never_for_numbers(self):
        with tempfile.TemporaryDirectory() as t:
            f = Path(t) / "m.json"
            for _ in range(3): compare.learn(f, [["v", "ferme", "terme"], ["v", "5", "3"], ["v", "=", "-"]])
            self.assertEqual(compare.rules_of(f), [["v", "ferme", "terme"]])
            a = ["elle ferme la porte à clé tous les soirs"]; X = {"v": compare.page(reading("elle terme la porte à clé tous les soirs")), "l": compare.page(reading(*a))}
            self.assertTrue(compare.page_items(compare.page(reading(*a)), X, compare.rules_of(f))[0]["rule"])
            del X["l"]; self.assertFalse(compare.page_items(compare.page(reading(*a)), X, compare.rules_of(f))[0]["rule"])      # no other engine confirms the draft

    def test_the_judge_cannot_see_the_engine(self):
        self.assertEqual(compare.choices(["Nous ..... $2x = 22$", "Nous ………… 2x=22"]), ["Nous …… 2x = 22"]); self.assertEqual(len(compare.choices(["a 5 b", "a 3 b"])), 2)

    def test_score(self):
        with tempfile.TemporaryDirectory() as t:
            w = engines.Work.__new__(engines.Work); w.dir = Path(t) / "x"; c = w.dir / "compare"; E = lambda i: {"id": i, "page": 1, "draft": f"d{i}", "pair": {}}
            engines.write(c / "items.json", {"items": [E(i) for i in range(1, 6)]}); K = [{"id": i, "page": 1, "say": [f"d{i}", f"e{i}"]} for i in range(1, 6)] + [{"known": "k", "page": 1, "say": ["z", "k"]}] * 2; engines.write(c / "keys/01.json", {"items": K})
            say = lambda **o: engines.write(c / "batch-01/answers.json", {"1": "A", "2": "B", "3": "other: q", "4": "misprint: m => n", "5": "unclear", "6": "B", "7": "B", **{k[1:]: v for k, v in o.items()}})
            say(); wrong, R = compare.score(w, 1); self.assertEqual((wrong, [len(R[k]) for k in ("draft", "engine", "misprint", "unclear")]), ([], [2, 1, 1, 1])); self.assertIn("right: e2", (c / "fixes.md").read_text(encoding="utf-8"))
            say(_6="A"); self.assertEqual(compare.score(w, 1)[0], [6]); say(_6="A", _7="unclear"); self.assertIsNone(compare.score(w, 1)[1])
            say(_2=""); self.assertRaises(SystemExit, compare.score, w, 1); say(_2="C"); self.assertRaises(SystemExit, compare.score, w, 1); say(_2="yes"); self.assertRaises(SystemExit, compare.score, w, 1)


class Engines(unittest.TestCase):
    def test_two_columns(self):
        L = [{"t": f"{s}{i}", "b": [x, .1 + i * .05, x + .35, .12 + i * .05]} for i in range(5) for s, x in (("l", .05), ("r", .55))]; self.assertEqual([l["t"] for l in engines.order(L)], [f"l{i}" for i in range(5)] + [f"r{i}" for i in range(5)])

    def test_show(self):
        self.assertEqual(engines.show("<p>a &lt; b and <math>x^2</math></p>"), "a < b and $x^2$"); self.assertEqual(engines.show("x < 3 and y > 2"), "x < 3 and y > 2"); self.assertEqual(engines.show("![image](a.png) 8 cm"), "8 cm")


class Maths(unittest.TestCase):
    def test_chains(self):
        R = lambda t: maths.chains(t); self.assertEqual(R(r"$\frac{3}{4} + \frac14 = 1$")["right"], 1); self.assertEqual(R(r"$2^3 \cdot 5 = 40 = 41$")["wrong"], [r"2^3 \cdot 5 = 40 = 41"]); self.assertEqual(R(r"$(x+1)^2 = x^2 + 2x + 1$")["right"], 1)
        self.assertEqual(len(R(r"$(x+1)^2 = x^2 + 2x + 1 = x^2 + 3x$")["look"]), 1); self.assertEqual(R("$2x + 1 = 7$")["not"], 1); self.assertEqual(R(r"$\sqrt{50} = 5\sqrt{2}$, $\sqrt[3]{27} = 3$")["right"], 2); self.assertEqual(R(r"$-3^2 = 9$")["wrong"], ["-3^2 = 9"]); self.assertEqual(R(r"$6/2 = 3$")["right"], 1)

    def test_solved(self):
        q = {"units": [{"exercises": [{"id": "m", "type": "gap", "items": [{"n": "1", "answers": [["1/2"]]}, {"n": "2", "answers": [["7 cm"]]}, {"n": "3", "answers": [["4"]]}, {"n": "4", "answers": [["4"]]}]}]}]}; same, other, no = maths.solved(q, {"m": {"1": ["0.5"], "2": ["3.5*2"], "3": ["-4"]}}); self.assertEqual((same, len(other), len(no)), (2, 1, 1))


class Book(unittest.TestCase):
    def test_structure(self):
        self.assertEqual(book.structure(Q), [])
        def bad(f): q = json.loads(json.dumps(Q)); f(q["units"][0]["exercises"]); return book.structure(q)
        for f in (lambda X: X[1].update(id="a"), lambda X: X[0]["items"][0]["answers"].pop(), lambda X: X[0]["items"][1].update(n="3"), lambda X: X[1]["items"][0].update(answers=[["C"]]), lambda X: X[0]["items"][1].update(text="Il a 12 ans."), lambda X: X[0].pop("page"), lambda X: X[0]["items"][1].update(answers=[[""]])): self.assertTrue(bad(f))

    def test_build(self):
        with tempfile.TemporaryDirectory() as t:
            book.build(Q, Path(t)); k = json.loads((Path(t) / "private/keys/demo2.json").read_text(encoding="utf-8"))["1"]; b = (Path(t) / "public/books/demo2/book.js").read_text(encoding="utf-8")
            self.assertEqual(k["key"]["a"], [["sommes"], ["êtes"], ["a"]]); self.assertEqual([i["slots"] for i in k["spec"]["a"]["items"]], [[1, 2], [3]]); self.assertIn("Il {{3}} 12 ans.", b); self.assertNotIn("sommes", b)

    def test_beside(self):
        with tempfile.TemporaryDirectory() as t:
            w = engines.Work.__new__(engines.Work); w.dir = Path(t); P = ["Exercice 1 Complétez.", "1 Nous ..... ici et vous ..... là.", "2 Il ..... 12 ans.", "Choisissez.", "1 Le soir", "A 19 heures", "B 7 heures", "U"]; engines.write(w.dir / "vision/0001.json", reading(*P)); R = book.beside(w, Q); self.assertEqual((R["text"], R["back"]), ([], []))
            engines.write(w.dir / "vision/0001.json", reading(*[p.replace("12", "13") for p in P], "3 Une question oubliée")); R = book.beside(w, Q); self.assertEqual(len(R["text"]), 1); self.assertTrue(any("question oubliée" in x["text"] for x in R["back"]))


if __name__ == "__main__": unittest.main()
