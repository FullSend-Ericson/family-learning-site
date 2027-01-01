# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""The draft beside the other engines, in both directions, word by word and sign by sign.
An engine only points at a doubtful place. It never decides: two engines can make the same mistake. Who decides looks at the small picture of the original.
  items()    every place where an engine reads something else than the draft
  batch()    50 of them for a person or an AI that can see pictures: the readings in a random order, nobody is told which one is the draft, 5 known places are mixed in
  score()    the known places first: more than one wrong and the whole batch is judged again"""
import difflib, html, json, random, re, unicodedata
from collections import namedtuple
from engines import get, show, write

Tok = namedtuple("Tok", "s a e line")      # compared spelling; place in the text of the page; number of the line
SYM = {"leq": "≤", "le": "≤", "leqslant": "≤", "geq": "≥", "ge": "≥", "geqslant": "≥", "neq": "≠", "ne": "≠", "times": "×", "cdot": "·", "div": "÷", "pm": "±", "mp": "∓", "sqrt": "√", "pi": "π", "theta": "θ", "alpha": "α", "beta": "β", "circ": "°", "degree": "°",
       "infty": "∞", "approx": "≈", "equiv": "≡", "angle": "∠", "triangle": "△", "to": "→", "rightarrow": "→", "ldots": "…", "cdots": "…", "dots": "…", "lt": "<", "gt": ">", "%": "%"}
SAME = {"−": "-", "–": "-", "—": "-", "⋅": "·", "∙": "·", "•": "·", "’": "'", "‘": "'", "ʼ": "'", "º": "°", "⩽": "≤", "⩾": "≥", "µ": "μ", "œ": "oe", "æ": "ae", "“": '"', "”": '"'}
SUP = str.maketrans("⁰¹²³⁴⁵⁶⁷⁸⁹₀₁₂₃₄₅₆₇₈₉", "01234567890123456789")
LEX = re.compile(r"\\([a-zA-Z]+|%)|(\d+(?:[.,]\d+)*)|([^\W\d_]+)|([+\-=<>≤≥≠≈≡×÷·±∓√/π°∞∠△→|])")
NUM = re.compile(r"\d")
SIGNS = set("+-=<>≤≥≠≈≡×÷±∓√/π°∞")


def tokens(lines):
    """[text of a line] -> the text of the page and its tokens. A formula and plain text give the same tokens. Not compared: punctuation, capitals, layout."""
    T, out, pos = [], [], 0
    for n, t in enumerate(lines):
        new = True
        for m in LEX.finditer(t):
            c, d, w, s = m.groups(); a, e = pos + m.start(), pos + m.end()
            if c is not None:
                if c not in SYM: continue      # \frac, \left ...: only what stands in them counts
                x = SYM[c]
            elif d is not None: x = unicodedata.normalize("NFKC", d.translate(SUP)).replace(",", ".") if not re.fullmatch(r"\d{1,3}(,\d{3})+", d) else d.replace(",", "")
            elif w is not None: x = unicodedata.normalize("NFC", w).lower(); x = "".join(SAME.get(ch, ch) for ch in x)
            else:
                x = s
                if x == "-":      # a minus stands at a number, a letter alone or a bracket; the rest are hyphens and dashes
                    r, l = t[m.end():m.end() + 2].lstrip(" {("), t[:m.start()].rstrip()
                    if not (r[:1].isdigit() or re.match(r"[a-z\\](?![a-z])", r) and (not l or not re.search(r"[^\W\d_]{2}$", l))): continue
            first, new = new and w is not None, False      # a word divided at the end of a line is one word
            if first and out and out[-1].line == n - 1 and out[-1].s.isalpha() and re.search(r"[^\W\d_]-$", T[-1]): p = out.pop(); out.append(Tok(p.s + x, p.a, e, p.line))
            else: out.append(Tok(x, a, e, n))
        T.append(t.rstrip()); pos += len(t) + 1
    return "\n".join(lines), out


def clean(t):
    """one spelling of signs; the length stays the same, so that places stay right"""
    return "".join(SAME[c] if c in SAME and len(SAME[c]) == 1 else c for c in t)


def page(r):
    """a reading -> text, tokens, the box of every line"""
    L = [l for l in r["lines"] if not l.get("head")]; S = [(clean(s), l["b"]) for l in L for s in show(l["t"]).split("\n") if s.strip()]
    t, k = tokens([s for s, _ in S]); return t, k, [b for _, b in S]


def differences(A, B):
    """-> [(i1, i2, j1, j2)], and the place in B of every token of A. What stands only in another order (4 tokens and more) is no difference."""
    a, b = [t.s for t in A], [t.s for t in B]; M = difflib.SequenceMatcher(None, a, b, False); at = {}; ops = []
    for o, i1, i2, j1, j2 in M.get_opcodes():
        if o == "equal": at.update((i1 + k, j1 + k) for k in range(i2 - i1))
        else: ops.append((i1, i2, j1, j2))
    fa, fb = {i for x in ops for i in range(x[0], x[1])}, {j for x in ops for j in range(x[2], x[3])}
    while True:      # passages that moved
        la, lb = sorted(fa), sorted(fb); m = difflib.SequenceMatcher(None, [a[i] for i in la], [b[j] for j in lb], False).find_longest_match(0, len(la), 0, len(lb)); ia, jb = la[m.a:m.a + m.size], lb[m.b:m.b + m.size]
        if m.size < 4: break
        for i, j in zip(ia, jb): at[i] = j; fa.discard(i); fb.discard(j)
    out = []
    for i1, i2, j1, j2 in ops:
        I, J = [i for i in range(i1, i2) if i in fa], [j for j in range(j1, j2) if j in fb]
        if not I and not J: continue
        x = (I[0], I[-1] + 1) if I else (i1, i1) if i1 in at or i1 == i2 else (i2, i2); y = (J[0], J[-1] + 1) if J else (j1, j1); out.append((*x, *y))
    return out, at


def plain(t):
    """one way of writing for the judge: dots of a gap, $ and LaTeX would show which engine has read it"""
    t = re.sub(r"[.…_]{3,}", "……", t.replace("$", "")); t = re.sub(r"\\[dt]?frac\s*\{([^{}]*)\}\s*\{([^{}]*)\}", r"(\1)/(\2)", t); t = re.sub(r"\^\{([^{}]*)\}", r"^\1", t); t = re.sub(r"\\([a-zA-Z]+)", lambda m: SYM.get(m[1], ""), t)
    return re.sub(r"\s+", " ", re.sub(r"\s*([·×÷=<>≤≥+])\s*", r" \1 ", t.replace("{", "(").replace("}", ")"))).strip()


def choices(L):
    """every reading once; what only looks different is the same"""
    out = {}
    for s in L: out.setdefault(tuple(t.s for t in tokens([clean(s)])[1]), plain(s))
    return list(out.values())


def strict(x, y):
    """numbers and signs are looked at first"""
    return any(NUM.search(s) or s in SIGNS for s in x + y)


def cut_out(t, k, lo, hi): return re.sub(r"\s+", " ", t[k[lo].a:k[hi - 1].e]).strip() if lo < hi else ""


def page_items(D, others, rules=(), ctx=5):
    """D and others[engine]: what page() gives -> the places of one page. rules: misreadings that were judged three times."""
    t, k, box = D; raw = []; where = {}
    for e, (_, ke, _) in others.items():
        ops, at = differences(k, ke); where[e] = at; raw += [(i1, i2, e, j1, j2) for i1, i2, j1, j2 in ops]
    raw.sort(); groups = []
    for r in raw:      # places close together are one place
        if groups and r[0] <= groups[-1][1] + ctx and r[1] - groups[-1][0] < 30: groups[-1][1] = max(groups[-1][1], r[1]); groups[-1][2].append(r)
        else: groups.append([r[0], r[1], [r]])
    out = []
    for i1, i2, G in groups:
        lo, hi = max(0, i1 - ctx), min(len(k), i2 + ctx); said = {}; known = {}; draft = [x.s for x in k[i1:i2]]; hard = False
        for e, (te, ke, be) in others.items():
            mine = [g for g in G if g[2] == e]; at = where[e]
            if not mine: said[e] = None; continue      # reads what the draft says
            l = next((at[i] for i in range(i1 - 1, lo - 1, -1) if i in at), None); h = next((at[i] for i in range(i2, hi) if i in at), None); j1, j2 = min(g[3] for g in mine), max(g[4] for g in mine)
            a = l - (i1 - 1 - lo) if l is not None and 0 <= j1 - l < 40 else j1; b = h + hi - i2 if h is not None and 0 <= h - j2 < 40 else j2; said[e] = cut_out(te, ke, max(0, a), min(len(ke), max(a, b)))
            other = [x.s for x in ke[j1:j2]]; hard |= strict([s for g in mine for s in [x.s for x in k[g[0]:g[1]]]], [s for g in mine for s in [x.s for x in ke[g[3]:g[4]]]]); known[e] = (" ".join(draft), " ".join(other))
        agree = [e for e in others if said[e] is None]; rule = bool(agree) and not hard and all([e, *known[e]] in rules for e in known)
        boxes = [box[x.line] for x in k[lo:hi] if x.line < len(box) and box[x.line]]
        for e, (_, ke, be) in others.items():      # the engine with the smallest lines gives the place
            at = where[e]; b = [be[ke[at[i]].line] for i in range(max(0, i1 - 2), min(len(k), i2 + 2)) if i in at and be[ke[at[i]].line]] + [be[x.line] for g in G if g[2] == e for x in ke[g[3]:g[4]] if be[x.line]]
            if b and (not boxes or height(b) < height(boxes)): boxes = b
        out.append({"draft": cut_out(t, k, lo, hi), "read": said, "first": hard or not agree, "rule": rule, "pair": known, "box": union(boxes)})
    return out


def union(B): return [min(b[0] for b in B), min(b[1] for b in B), max(b[2] for b in B), max(b[3] for b in B)] if B else None
def height(B): u = union(B); return u[3] - u[1]


def rules_of(f): return [r["rule"] for r in get(f) if r["n"] >= 3] if f.exists() else []


def items(w, eng, others, pages=None):
    """-> compare/items.json. Numbers, signs and places where no other engine agrees with the draft come first. A known misreading goes to taken-away.json and can be looked at there."""
    if eng in others: raise SystemExit("STOP: an engine cannot check its own draft")
    R = rules_of(w.dir.parent / "misreads.json"); out, missing = [], []
    for n in pages or w.pages(eng):
        D = w.load(eng, n); O = {e: w.load(e, n) for e in others}
        for e, r in [(eng, D), *O.items()]:
            if r is None or r.get("loop"): missing.append({"page": n, "engine": e, "why": "not read" if r is None else "the engine repeats itself"})
        O = {e: page(r) for e, r in O.items() if r and not r.get("loop")}
        if D is None or D.get("loop") or not O: continue
        out += [{"page": n, **x} for x in page_items(page(D), O, R)]
    gone = [x for x in out if x["rule"]]; out = sorted((x for x in out if not x["rule"]), key=lambda x: (not x["first"], x["page"]))
    for i, x in enumerate(out, 1): x["id"] = i
    c = w.dir / "compare"; write(c / "items.json", {"draft": eng, "others": others, "items": out, "missing": missing}); write(c / "taken-away.json", gone); return out, gone, missing


# ---------- judging without knowing which one is the draft ----------
def picture(w, n, box, f):
    """the place on the page, over the whole width, with a little air"""
    from PIL import Image
    b = box or [0, 0, 1, 1]; p = .012; im = w.cut(n, [max(0, min(b[0], .04)), max(0, b[1] - p), min(1, max(b[2], .96)), min(1, b[3] + p)])
    f.parent.mkdir(parents=True, exist_ok=True); im.save(f)


def falsify(t, rng):
    """a known place gets a wrong second reading: one digit, or two letters of a word changed about"""
    d = [m.start() for m in re.finditer(r"\d", t)]
    if d: i = rng.choice(d); return t[:i] + str((int(t[i]) + rng.randint(1, 8)) % 10) + t[i + 1:]
    W = [m for m in re.finditer(r"[^\W\d_]{5,}", t) if m[0][2] != m[0][3]]
    if not W: return None
    i = rng.choice(W).start() + 2; return t[:i] + t[i + 1] + t[i] + t[i + 2:]


def known_places(w, eng, others, n, rng):
    """places where all engines read the same words"""
    P = w.pages(eng); rng.shuffle(P); out = []
    for p in P:
        D = w.load(eng, p); O = [w.load(e, p) for e in others]
        if any(r is None or r.get("loop") for r in [D, *O]): continue
        t, k, box = page(D); bad = set(); ats = []
        for r in O:
            ops, at = differences(k, page(r)[1]); ats.append(at); bad |= {i for i1, i2, _, _ in ops for i in range(i1 - 3, i2 + 3)}
        S = [i for i in range(0, len(k) - 9) if not any(j in bad or any(j not in a for a in ats) for j in range(i, i + 9)) and box[k[i].line]]; rng.shuffle(S)
        for i in S[:2]:
            x = cut_out(t, k, i, i + 9); y = falsify(x, rng)
            if y: out.append({"page": p, "true": x, "false": y, "box": union([box[q.line] for q in k[i:i + 9] if box[q.line]])})
        if len(out) >= n: break
    return out[:n]


def batch(w, size=50, seed=None):
    c = w.dir / "compare"; I = get(c / "items.json"); K = c / "keys"; done = {x["id"] for f in K.glob("*.json") for x in get(f)["items"] if "id" in x}; todo = [x for x in I["items"] if x["id"] not in done][:size]
    if not todo: return None
    no = len(list(K.glob("*.json"))) + 1; rng = random.Random(seed if seed is not None else f"{w.name}-{no}"); L = [{"id": x["id"], "page": x["page"], "box": x["box"], "say": choices([x["draft"], *[r for r in x["read"].values() if r is not None]])} for x in todo]
    for x in known_places(w, I["draft"], I["others"], max(1, round(len(L) / 10)), rng): L.insert(rng.randrange(len(L) + 1), {"known": plain(x["true"]), "page": x["page"], "box": x["box"], "say": [plain(x["true"]), plain(x["false"])]})
    d = c / f"batch-{no:02d}"; out = [f"# {len(L)} places", "", "Rules: p2/scan/JUDGE.md. Look at the picture, then write answers.json into this folder.", ""]
    for i, x in enumerate(L, 1):
        rng.shuffle(x["say"]); picture(w, x["page"], x["box"], d / f"{i:02d}.png"); out += [f"## {i}", f"![{i}]({i:02d}.png)", *[f"- {'ABCDEFG'[j]}: {s or '(nothing)'}" for j, s in enumerate(x["say"])], ""]
    write(d / "questions.md", "\n".join(out)); write(K / f"{no:02d}.json", {"items": L}); return d, len(L)


def score(w, no):
    """answers.json: {"1": "A", "2": "other: <what the book has>", "3": "misprint: <what is printed> => <what is right>", "4": "unclear"}"""
    c = w.dir / "compare"; L = get(c / "keys" / f"{no:02d}.json")["items"]; f = c / f"batch-{no:02d}" / "answers.json"
    if not f.exists(): raise SystemExit(f"STOP: {f} is not there yet")
    A = get(f); lack = [i for i in range(1, len(L) + 1) if not str(A.get(str(i), "")).strip()]
    if lack: raise SystemExit(f"STOP: no answer for {lack}")
    I = {x["id"]: x for x in get(c / "items.json")["items"]}; wrong, R = [], {"draft": [], "engine": [], "misprint": [], "unclear": []}; pairs = []
    for i, x in enumerate(L, 1):
        a = str(A[str(i)]).strip(); m = re.fullmatch(r"([A-G])", a); said = x["say"][ord(a) - 65] if m and ord(a) - 65 < len(x["say"]) else None
        if m and said is None: raise SystemExit(f"STOP: place {i} has no reading {a}")
        if "known" in x:
            if said != x["known"]: wrong.append(i)
            continue
        q = I[x["id"]]; e = {"id": x["id"], "page": x["page"], "draft": q["draft"]}
        if a.lower().startswith("unclear"): R["unclear"].append(e)
        elif a.lower().startswith("misprint:"): R["misprint"].append({**e, "book": a[9:].strip()})
        elif a.lower().startswith("other:"): R["draft"].append({**e, "right": a[6:].strip()})
        elif said is None: raise SystemExit(f"STOP: place {i}: {a!r} is not an answer (A, B ..., other: ..., misprint: ..., unclear)")
        elif said == plain(q["draft"]): R["engine"].append(e); pairs += [[n, *p] for n, p in q["pair"].items()]
        else: R["draft"].append({**e, "right": said})
    if len(wrong) > 1: return wrong, None
    f = c / "judged" / f"{no:02d}.json"
    if not f.exists(): learn(w.dir.parent / "misreads.json", pairs)      # counted once
    write(f, R); fixes(w); return wrong, R


def learn(f, pairs):
    """the same misreading of the same engine, judged three times, becomes a rule. Never for numbers and signs."""
    L = get(f) if f.exists() else []
    for p in pairs:
        if strict(p[1].split(), p[2].split()) or not p[1]: continue
        r = next((r for r in L if r["rule"] == p), None)
        if r: r["n"] += 1
        else: L.append({"rule": p, "n": 1})
    write(f, L)


def fixes(w):
    """one list for the person who decides; nothing is changed by itself"""
    c = w.dir / "compare"; J = [get(f) for f in sorted((c / "judged").glob("*.json"))]; out = ["# What has to be changed", ""]
    for k, h in (("draft", "The draft is wrong"), ("misprint", "Misprints of the book (the right wording goes on the site, with a note under the question that does not give the answer away)"), ("unclear", "Cannot be decided: look at the book yourself")):
        L = [x for j in J for x in j[k]]; out += [f"## {h}: {len(L)}", ""]
        for x in sorted(L, key=lambda x: x["page"]): out += [f"- page {x['page']}, place {x['id']}", f"  - now: {x['draft']}"] + ([f"  - right: {x['right']}"] if "right" in x else []) + ([f"  - book: {x['book']}"] if "book" in x else [])
        out.append("")
    n = len(get(c / "items.json")["items"]); d = sum(len(v) for j in J for v in j.values()); out += [f"Judged {d} of {n} places; {n - d} are still open."]; write(c / "fixes.md", "\n".join(out) + "\n")


def report(w):
    """all places with their pictures on one page, for a person"""
    c = w.dir / "compare"; I = get(c / "items.json"); h = html.escape; out = ["<!doctype html><meta charset=utf-8><title>" + h(w.name) + "</title><style>body{font:16px system-ui;max-width:1100px;margin:auto;padding:16px}img{max-width:100%;border:1px solid #ccc}td{padding:2px 12px 2px 0;vertical-align:top}section{margin:24px 0;border-top:1px solid #ccc}</style>",
           f"<h1>{h(w.name)}: {len(I['items'])} places</h1><p>Draft: {h(I['draft'])}. Checked with: {h(', '.join(I['others']))}.</p>"]
    for m in I["missing"]: out.append(f"<p>Not checked: page {m['page']}, {h(m['engine'])}: {h(m['why'])}</p>")
    for x in I["items"]:
        f = c / "pictures" / f"{x['id']:04d}.png"; picture(w, x["page"], x["box"], f); said = "".join(f"<tr><td>{h(e)}<td>{'the same as the draft' if r is None else h(r) or '(nothing)'}" for e, r in x["read"].items())
        out.append(f"<section><h3>{x['id']}. page {x['page']}{' · look here first' if x['first'] else ''}</h3><img loading=lazy src=pictures/{f.name}><table><tr><td><b>draft</b><td><b>{h(x['draft'])}</b>{said}</table></section>")
    write(c / "report.html", "\n".join(out)); return c / "report.html"


def selftest(w, eng, others, n=200, seed=1):
    """mistakes are planted into a copy of the draft, in memory; how many does the comparison show? This is the share of mistakes that is found, not the share of the text that is right."""
    rng = random.Random(seed); P = [p for p in w.pages(eng) if not w.load(eng, p).get("loop") and all((r := w.load(e, p)) and not r.get("loop") for e in others)]; R = {}; missed = []
    if not P: raise SystemExit("STOP: no page was read by all these engines")
    O = {p: {e: page(w.load(e, p)) for e in others} for p in P}; D = {p: page(w.load(eng, p)) for p in P}
    for i in range(n):
        p = rng.choice(P); t, k, box = D[p]; kind = ("number", "letters", "word missing", "sign", "line missing")[i % 5]
        S = {"number": [j for j, x in enumerate(k) if NUM.search(x.s)], "letters": [j for j, x in enumerate(k) if len(x.s) > 4 and x.s.isalpha()], "word missing": [j for j, x in enumerate(k) if x.s.isalpha()], "sign": [j for j, x in enumerate(k) if x.s in "+-=<>≤≥×÷±√"], "line missing": [j for j, x in enumerate(k) if j and k[j - 1].line != x.line]}[kind]
        if not S: continue
        j = rng.choice(S); x = k[j]; K = list(k); z = j + 1
        if kind == "number": d = rng.choice([q for q, ch in enumerate(x.s) if ch.isdigit()]); K[j] = x._replace(s=x.s[:d] + str((int(x.s[d]) + rng.randint(1, 9)) % 10) + x.s[d + 1:])
        elif kind == "letters": q = rng.randrange(len(x.s)); K[j] = x._replace(s=x.s[:q] + ("a" if x.s[q] != "a" else "o") + x.s[q + 1:])
        elif kind == "sign": K[j] = x._replace(s=rng.choice([s for s in "+-=<≤×" if s != x.s]))
        elif kind == "word missing": del K[j]
        else: z = next((q for q in range(j, len(k)) if k[q].line != x.line), len(k)); del K[j:z]
        # found: every engine that read this place like the draft now reads something else there
        hit = False
        for te, ke, be in O[p].values():
            old, _ = differences(k, ke); new, _ = differences(K, ke); hit |= len(new) > len(old) or sum(b - a + d - c for a, b, c, d in new) > sum(b - a + d - c for a, b, c, d in old)
        r = R.setdefault(kind, [0, 0]); r[0] += 1; r[1] += hit
        if not hit: missed.append({"page": p, "kind": kind, "place": cut_out(t, k, max(0, j - 5), min(len(k), z + 5)), "what": cut_out(t, k, j, z)})
    write(w.dir / "compare/selftest.json", {"kinds": R, "missed": missed}); return R
