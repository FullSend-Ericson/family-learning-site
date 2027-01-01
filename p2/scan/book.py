# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""The finished questions (questions.json, form: BOOK.md) beside the original, and the book for the site.
  structure()  numbers of the questions, gaps and answers, choices: whatever is missing stops the building
  beside()     every piece of text has to stand word for word on its page, and every word of the page in the questions; the answers the same way in the answer book
  origin()     the picture "Original page" of every exercise; a child sees it only when nothing else stands in it
  build()      the files of the site"""
import json, random, re
from compare import cut_out, page, strict, tokens, clean, union
from engines import get, write

GAP = re.compile(r"\{\{(\d+)\}\}")


def exercises(Q): return [(u, x) for u in Q["units"] for x in u["exercises"]]


def structure(Q):
    """-> what is wrong, as sentences"""
    bad, seen = [], set()
    if not re.fullmatch(r"[a-z0-9][a-z0-9-]{1,39}", str(Q.get("book", {}).get("id", ""))): bad.append("book.id: small letters, digits and - only")
    for u, x in exercises(Q):
        w = f"{x.get('id')}"
        if not re.fullmatch(r"[\w][\w.-]{0,79}", w): bad.append(f"{w}: not a usable id")
        if w in seen: bad.append(f"{w}: this id is there twice")
        seen.add(w)
        if x.get("type") not in ("gap", "mcq"): bad.append(f"{w}: type has to be gap or mcq")
        if not isinstance(x.get("page"), int): bad.append(f"{w}: the page of the PDF is missing")
        N = [str(i.get("n")) for i in x.get("items", [])]
        if not N: bad.append(f"{w}: no questions")
        if all(n.isdigit() for n in N) and [int(n) for n in N] != list(range(int(N[0]), int(N[0]) + len(N))) if N else False: bad.append(f"{w}: the numbers are not in a row: {', '.join(N)}")
        for i in x.get("items", []):
            q = f"{w} no. {i.get('n')}"; g = GAP.findall(i.get("text", "")); a = i.get("answers") or []
            if x.get("type") == "gap" and not g: bad.append(f"{q}: no gap {{{{1}}}} in the text")
            if g and [int(k) for k in g] != list(range(1, len(g) + 1)): bad.append(f"{q}: the gaps have to be {{{{1}}}}, {{{{2}}}} ... in this order")
            if len(a) != (len(g) or 1) or not all(isinstance(b, list) and b and all(str(c).strip() for c in b) for b in a): bad.append(f"{q}: {len(g) or 1} gap(s), but {len(a)} answer(s); when the book gives no answer, put your own there and set \"unofficial\": true")
            if x.get("type") == "mcq":
                o = i.get("opts") or {}
                if len(o) < 2: bad.append(f"{q}: the choices are missing")
                elif any(c not in o for b in a for c in b): bad.append(f"{q}: the answer is none of the choices")
    return bad


def pieces(x):
    """what has to stand on the page: the instruction and the text, cut at the gaps and at the ends of sentences"""
    out = [("instruction", x.get("inst", ""))]
    for i in x["items"]:
        out += [(f"no. {i['n']}", s) for s in GAP.split(i["text"])[::2]] + [(f"no. {i['n']} {k}", s) for k, s in (i.get("opts") or {}).items()]
    return [(w, s.strip()) for w, t in out for s in re.split(r"(?<=[.!?…])\s+|\n", t) if re.search(r"\w", s)]


def toks(t): return [k.s for k in tokens([clean(t)])[1]]


def inside(a, b):
    """does the row a stand in the row b?"""
    return not a or any(b[i:i + len(a)] == a for i in range(len(b) - len(a) + 1) if b[i] == a[0])


def readings(w, n): return {d.name: [t.s for t in page(r)[1]] for d in sorted(w.dir.iterdir()) if d.is_dir() and d.name in ("text", "vision", "surya", "lighton") and (r := w.load(d.name, n)) and not r.get("loop")}


def beside(w, Q, key=None):
    """-> {"text": pieces no engine reads like this, "back": words of the page that are in no question, "answers": answers that are not in the answer book, "unread": pages}. An engine is enough to confirm a piece; the rest has to be looked at in the original."""
    R = {"text": [], "back": [], "answers": [], "unread": []}; by = {}
    for u, x in exercises(Q): by.setdefault(x["page"], []).append(x)
    for n, X in sorted(by.items()):
        E = readings(w, n); near = {m: readings(w, m) for m in (n + 1,)}
        if not E: R["unread"].append(n); continue
        for x in X:
            for where, s in pieces(x):
                a = toks(s)
                if not any(inside(a, b) for b in [*E.values(), *near[n + 1].values()]): R["text"].append({"id": x["id"], "page": n, "where": where, "text": s, "first": strict(a, [])})
        have = [t for x in X for _, s in pieces(x) for t in toks(s)] + [t for x in X for t in toks(x.get("label", ""))] + [t for x in X for i in x["items"] for s in [str(i["n"]), *(i.get("opts") or {})] for t in toks(s)] + [t for s in {u["title"] for u, x in exercises(Q) if x in X} for t in toks(s)]; stock = {}
        for t in have: stock[t] = stock.get(t, 0) + 1
        runs = []
        for e, b in E.items():      # what is over in every engine
            left, run, st = [], [], dict(stock)
            for t in b:
                if st.get(t, 0) > 0: st[t] -= 1; left.append(run) if run else None; run = []
                else: run.append(t)
            left.append(run); runs.append([r for r in left if r])
        for r in runs[0]:
            if all(any(set(r) & set(q) for q in o) for o in runs[1:]): R["back"].append({"page": n, "text": " ".join(r), "first": len(r) > 3 or strict(r, [])})
    if key:
        P = [(n, readings(key, n)) for n in sorted({n for e in ("text", "vision", "surya", "lighton") for n in key.pages(e)})]
        for u, x in exercises(Q):
            for i in x["items"]:
                if i.get("unofficial"): continue
                A = [toks(i["opts"][b[0]]) if x["type"] == "mcq" and not any(inside([b[0].lower()], r) for n, E in P for r in E.values()) else toks(str(b[0])) for b in i["answers"]]
                if not all(any(inside(a, r) for n, E in P if not x.get("answerPage") or n in (x["answerPage"], x["answerPage"] + 1) for r in E.values()) for a in A): R["answers"].append({"id": x["id"], "no": i["n"], "answer": [b[0] for b in i["answers"]]})
    for k in ("text", "back"): R[k].sort(key=lambda z: not z["first"])
    return R


def filled(Q):
    """every question with its answer in the gap, to be read as a whole: a shifted or wrong answer shows at once"""
    out = ["# Every sentence with its answer", ""]
    for u, x in exercises(Q):
        out.append(f"## {x['id']} (page {x['page']}): {x.get('inst', '')}")
        for i in x["items"]:
            t = GAP.sub(lambda m: "**" + str(i["answers"][int(m[1]) - 1][0]) + "**", i["text"]); out.append(f"- {i['n']}. {t}" + (f" → **{', '.join(i['answers'][0])}**: {' / '.join(i['opts'].get(c, '') for c in i['answers'][0])}" if x["type"] == "mcq" else "") + ("  (not an official answer)" if i.get("unofficial") else ""))
        out.append("")
    return "\n".join(out)


def sample(Q, n=50, seed=None):
    """drawn by the program: nobody chooses, nobody looks at them before"""
    L = [(x, i) for _, x in exercises(Q) for i in x["items"]]; L = random.Random(seed).sample(L, min(n, len(L))); out = [f"# {len(L)} questions to compare with the book", "", "0 wrong: the book is done. 1 or 2: correct them, look for the same kind, done. 3 and more: stop and find the cause.", ""]
    return "\n".join(out + [f"- [ ] page {x['page']}, {x['id']} no. {i['n']}: {i['text']}  → {' | '.join(str(b[0]) for b in i['answers'])}" for x, i in sorted(L, key=lambda z: z[0]["page"])]) + "\n"


# ---------- the picture of the original ----------
def origin(w, Q, out):
    """private/orig/<book>/: <exercise>.jpg and index.json. Needs one engine that gives places (text, vision, surya)."""
    d = out / "private/orig" / Q["book"]["id"]; items, no = {}, []
    X = exercises(Q)
    for _, x in X:
        n = x["page"]; r = next((r for e in ("text", "vision", "surya") if (r := w.load(e, n)) and r["lines"]), None)
        if not r: no.append((x["id"], "the page was not read")); continue
        t, k, box = page(r); mine = {}; want = {}
        for _, s in pieces(x):
            for a in toks(s): want[a] = want.get(a, 0) + 1
        for s in [x.get("label", ""), *[str(i["n"]) for i in x["items"]], *[c for i in x["items"] for c in i.get("opts") or {}]]:
            for a in toks(s): want[a] = want.get(a, 0) + 1
        lines = {}
        for q in k: lines.setdefault(q.line, []).append(q.s)
        for l, T in lines.items(): mine[l] = sum(a in want for a in T) / len(T)
        L = [l for l, v in mine.items() if v >= .75 and box[l]]
        if not L or sum(len(lines[l]) for l in L) < .5 * sum(want.values()): no.append((x["id"], "not found on the page")); continue
        u = union([box[l] for l in L]); u = [max(0, u[0] - .015), max(0, u[1] - .006), min(1, u[2] + .015), min(1, u[3] + .006)]
        other = [l for l in lines if l not in L and box[l] and u[1] < (box[l][1] + box[l][3]) / 2 < u[3] and u[0] < (box[l][0] + box[l][2]) / 2 < u[2]]
        im = w.cut(n, u, 2.5); d.mkdir(parents=True, exist_ok=True); im.save(d / f"{x['id']}.jpg", quality=85); items[x["id"]] = {"kid": not other, "w": im.width, "h": im.height, "p": [["B", n]]}
        if other: no.append((x["id"], "other text stands in the picture: only the parent sees it"))
    if items: write(d / "index.json", {"v": 1, "items": items})
    return len(items), no


# ---------- the files of the site ----------
def build(Q, out):
    bad = structure(Q)
    if bad: raise SystemExit("STOP, nothing was written:\n  " + "\n  ".join(bad))
    B = Q["book"]; bid = B["id"]; units, sections, tests = [], [], {}; pub = out / "public/books" / bid
    for t, u in enumerate(Q["units"], 1):
        ex, key, info, spec = [], {}, {}, {}
        for x in u["exercises"]:
            slot, items, K, S = 0, [], [], []
            for i in x["items"]:
                g = len(GAP.findall(i["text"])); first = slot + 1; slot += g or 1; slots = list(range(first, slot + 1)); K += [[str(c) for c in b] for b in i["answers"]]
                e = {"n": str(i["n"]), "text": GAP.sub(lambda m: "{{%d}}" % (first + int(m[1]) - 1), i["text"]), "slots": slots, "mark": "auto"}; s = {"n": str(i["n"]), "slots": slots, "mark": "auto"}
                if x["type"] == "mcq": e["opts"] = i["opts"]; s["opts"] = "".join(i["opts"])
                items.append(e); S.append(s)
            ex.append({"id": x["id"], "n": x.get("n", len(ex) + 1), "type": x["type"], "inst": x.get("inst", ""), "skills": [], "tags": [], "items": items}); key[x["id"]] = K; spec[x["id"]] = {"items": S}; info[x["id"]] = {"items": {s["n"]: {"mark": "auto"} for s in S}}
        units.append({"id": t, "title": u["title"], "meta": {"format": "ex1"}, "ex": ex}); tests[str(t)] = {"key": key, "tr": [], "info": info, "spec": spec, "locked": {}}
        sections.append({"t": u["title"], "les": [{"id": f"l{t}", "t": u["title"], "sub": "", "v": 0, "ex": [[e["id"], str(e["n"])] for e in ex]}]}); write(pub / f"lessons/l{t}.json", {"html": ""})
    write(pub / "book.js", "window.BOOK=" + json.dumps(units, ensure_ascii=False).replace("</", "<\\/") + ";\n"); write(pub / "course.json", {"sections": sections}); write(pub / "learn.json", {})
    write(pub / "meta.json", {"id": bid, "title": B["title"], "order": B.get("order", 10), "exam": B.get("exam", "delf-b1"), "level": B.get("level", ""), "tests": [u["id"] for u in units], "subject": B.get("subject", "fr"), "kind": "course", "format": "ex1", "course": True})
    write(out / "private/keys" / f"{bid}.json", tests); write(out / "private/media" / f"{bid}.json", {}); return len(units), sum(len(u["ex"]) for u in units)
