# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""From a scanned book to questions for the site. Guide: docs/SCAN.md (English), docs/SCAN.zh.md (中文), docs/SCAN.fr.md (français)

  check                                     does every tool work? (reads a page made here)
  read <pdf> --name N --engine surya,vision,lighton --lang fr,en [--pages 5-20]
                                            pictures of the pages and what each engine reads; draft-<engine>.md
  compare N --draft surya --with vision,lighton [--pages 5-20]
                                            every place where they differ, with its picture: compare/report.html
  selftest N --draft surya --with vision,lighton
                                            plants mistakes into a copy: how many are found?
  batch N                                   the next 50 places for an AI or a person, 5 known ones among them
  score N 1                                 checks batch 1 and writes compare/fixes.md
  figures N                                 cuts the figures out of the original
  verify N questions.json [--answers M]     the finished questions beside the book; M: the scan of the answer book
  maths questions.json [--own own.json]     works out every a = b = c, and compares answers solved again
  build questions.json [--scan N]           the book for the site, in content/; N: with the pictures "Original page"
  sample questions.json                     50 questions drawn by lot, to compare with the book
  audio <file> --lang fr                    what is said in a recording: .txt and .srt

Everything lies in run/scan/<name>/ and never goes into git. The PDF is only read."""
import argparse, json, subprocess, sys, tempfile
from pathlib import Path
sys.path.insert(0, str(Path(__file__).parent))
import book, compare, engines, figures, maths
from engines import Work, get, write

ROOT = Path(__file__).resolve().parents[2]; BASE = ROOT / "run/scan"; SAY = "Le professeur a noté 27 élèves, 3 absents."


def numbers(s, most):
    if not s: return list(range(1, most + 1))
    out = []
    for p in s.split(","): a, _, b = p.partition("-"); out += range(int(a), int(b or a) + 1)
    bad = [n for n in out if not 1 <= n <= most]
    if bad: raise SystemExit(f"STOP: the PDF has {most} pages, there is no page {bad[0]}")
    return sorted(set(out))


def engs(s):
    L = [e.strip() for e in s.split(",") if e.strip()]; bad = [e for e in L if e not in engines.RUN]
    if bad or not L: raise SystemExit(f"STOP: unknown engine {', '.join(bad)}; there are {', '.join(engines.RUN)}")
    return L


def work(n): return Work(BASE / n)


def check(a):
    import importlib.util, pymupdf
    have = ["text", "surya"] + (["vision"] if importlib.util.find_spec("Vision") else []) + (["lighton"] if (engines.HOME / "lighton/model/READY").exists() else []); bad = 0
    with tempfile.TemporaryDirectory() as t:
        d = pymupdf.open(); p = d.new_page(width=600, height=300); p.insert_text((40, 100), SAY, fontsize=18); d.save(Path(t) / "a.pdf"); d.close(); w = Work(Path(t) / "check", Path(t) / "a.pdf")
        for e in have if not a.engine else engs(a.engine):
            try: engines.read(w, e, [1], ["fr", "en"]); said = " ".join(engines.show(l["t"]) for l in w.load(e, 1)["lines"])
            except (SystemExit, Exception) as x: said = f"{type(x).__name__}: {x}"
            ok = all(s in said for s in ("professeur", "27", "3 absents")); bad += not ok; print(("works    " if ok else "DOES NOT ") + e + ("" if ok else ": " + said[:400]))
    for e in engines.RUN:
        if e not in have: print(f"not here {e}")
    return bad


def read(a):
    w = Work(BASE / a.name, a.pdf); L = numbers(a.pages, len(w.doc()))
    for e in engs(a.engine): engines.read(w, e, L, a.lang.split(",")); print(f"{e}: {len(w.pages(e))} pages -> {engines.draft(w, e)}")


def comp(a):
    w = work(a.name); I, gone, missing = compare.items(w, a.draft, engs(a.others), numbers(a.pages, len(w.doc())) if a.pages else None); f = compare.report(w)
    print(f"{len(I)} places differ, {sum(x['first'] for x in I)} of them with numbers or signs, or against the draft in every engine.\n{len(gone)} known misreadings were taken away (compare/taken-away.json).\n{len(missing)} readings are missing or unusable: these pages are NOT checked by that engine.\n{f}")


def test(a):
    R = compare.selftest(work(a.name), a.draft, engs(a.others), a.n); n, hit = sum(r[0] for r in R.values()), sum(r[1] for r in R.values())
    for k, (x, y) in R.items(): print(f"  {k}: {y} of {x}")
    print(f"{hit} of {n} planted mistakes are found ({100 * hit / max(1, n):.1f} %). This is not the share of the text that is right. The missed ones: compare/selftest.json")


def batch(a):
    r = compare.batch(work(a.name), a.size)
    print("Nothing is left to judge." if not r else f"{r[1]} places -> {r[0]}\nGive this folder and p2/scan/JUDGE.md to an AI that can see pictures, or judge yourself. An online AI sends these pictures to its maker.")


def score(a):
    wrong, R = compare.score(work(a.name), a.no)
    if R is None: print(f"{len(wrong)} known places were judged wrong ({wrong}): nothing of this batch counts. Delete its answers.json and judge the whole batch again."); return 1
    print(f"known places wrong: {len(wrong)}. Draft wrong {len(R['draft'])}, engine wrong {len(R['engine'])}, misprints {len(R['misprint'])}, unclear {len(R['unclear'])} -> compare/fixes.md")


def figs(a):
    w = work(a.name); L = figures.cut(w, a.engine); T = [x for x in L if x["touches"]]; print(f"{len(L)} figures -> {w.dir / 'figures'}")
    for x in T: print(f"  {x['name']}: goes on at the {', '.join(x['touches'])}? Look at the page.")


def verify(a):
    Q = get(a.file); w = work(a.name); bad = book.structure(Q)
    for b in bad: print("WRONG " + b)
    if bad: return 1
    R = book.beside(w, Q, work(a.answers) if a.answers else None); write(w.dir / "verify.json", R); write(w.dir / "filled.md", book.filled(Q))
    for k, s in (("text", "pieces of the questions no engine reads like this"), ("back", "passages of the pages that are in no question"), ("answers", "answers that are not found in the answer book")): print(f"{len(R[k])} {s}" + (" (not checked: no --answers)" if k == "answers" and not a.answers else ""))
    for n in R["unread"]: print(f"NOT CHECKED: page {n} was not read")
    print(f"-> {w.dir / 'verify.json'}; read every sentence with its answer: {w.dir / 'filled.md'}"); return 1 if R["unread"] else 0


def math_(a):
    Q = get(a.file); S = {"wrong": [], "look": [], "right": 0, "not": 0}
    for _, x in book.exercises(Q):
        for i in x["items"]:
            r = maths.chains(" ".join([i["text"], i.get("solution", "")]))
            for k in ("wrong", "look"): S[k] += [f"{x['id']} no. {i['n']}: {c}" for c in r[k]]
            for k in ("right", "not"): S[k] += r[k]
    print(f"{S['right']} chains of equal values hold. {S['not']} were not checked (equations to be solved, or nothing to calculate).")
    for k, t in (("wrong", "NOT EQUAL"), ("look", "one step does not hold")): [print(f"{t}  {c}") for c in S[k]]
    if a.own:
        n, other, no = maths.solved(Q, get(a.own)); print(f"solved again: {n} the same, {len(other)} different, {len(no)} not compared")
        for o in other: print("DIFFERENT " + o + "   (look at the question and the answer in the book, do not simply take the result)")
        for o in no: print("not compared " + o)


def build(a):
    Q = get(a.file); out = ROOT / "content"; u, n = book.build(Q, out); print(f"{u} units, {n} exercises -> {out}")
    if a.scan:
        k, no = book.origin(work(a.scan), Q, out); print(f"{k} pictures of the original")
        for i, why in no: print(f"  {i}: {why}")
    print("Start the site again: cd p2/dev && go run .")


def draw(a): f = BASE / "sample.md"; write(f, book.sample(get(a.file), a.n)); print(f)


def audio(a):
    import mlx_whisper
    f = Path(a.file); r = mlx_whisper.transcribe(str(f), path_or_hf_repo="mlx-community/whisper-large-v3-turbo", language=a.lang, condition_on_previous_text=False); T = lambda s: f"{int(s // 3600):02d}:{int(s // 60 % 60):02d}:{s % 60:06.3f}".replace(".", ",")
    S = r["segments"]; d = BASE / "audio"; write(d / (f.stem + ".txt"), "\n".join(s["text"].strip() for s in S) + "\n"); write(d / (f.stem + ".srt"), "".join(f"{i}\n{T(s['start'])} --> {T(s['end'])}\n{s['text'].strip()}\n\n" for i, s in enumerate(S, 1))); print(d / (f.stem + ".txt"), "- passages can be missing: compare it with the printed text")


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter); s = p.add_subparsers(dest="cmd", required=True, metavar="")
    def cmd(n, f, *args):
        q = s.add_parser(n); q.set_defaults(run=f)
        for names, kw in args: q.add_argument(*names.split(), **kw)
    P = ("--pages", {}); N = ("name", {}); F = ("file", {}); D = ("--draft", {"required": True}); W = ("--with", {"dest": "others", "required": True})
    cmd("check", check, ("--engine", {})); cmd("read", read, ("pdf", {}), ("--name", {"required": True}), ("--engine", {"required": True}), ("--lang", {"default": "en"}), P); cmd("compare", comp, N, D, W, P); cmd("selftest", test, N, D, W, ("-n", {"type": int, "default": 200}))
    cmd("batch", batch, N, ("--size", {"type": int, "default": 50})); cmd("score", score, N, ("no", {"type": int})); cmd("figures", figs, N, ("--engine", {"default": "surya"})); cmd("verify", verify, N, F, ("--answers", {})); cmd("maths", math_, F, ("--own", {}))
    cmd("build", build, F, ("--scan", {})); cmd("sample", draw, F, ("-n", {"type": int, "default": 50})); cmd("audio", audio, F, ("--lang", {"default": None})); a = p.parse_args(argv)
    if getattr(a, "name", None) and not all(c.isalnum() or c in "-_" for c in a.name): raise SystemExit("STOP: a name has only letters, digits, - and _")
    return a.run(a) or 0


if __name__ == "__main__": sys.exit(main())
