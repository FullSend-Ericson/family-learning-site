# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""The mathematics is worked out, without asking how it was read. A digit, sign or exponent that was read wrong breaks the calculation.
  chains()  every a = b = c in a text: do all sides have the same value?
  solved()  answers somebody (an AI, a person) worked out from the question alone, without seeing the official ones, beside those
When the two differ, the official answer is not changed: look at the question and at the answer in the book first."""
import math, random, re

TOK = re.compile(r"\s*(?:\\(?:left|right|,|;|!|quad|displaystyle|big|Big)(?![a-zA-Z])\s*)*(\\[dt]?frac|\\sqrt|\\pi|\\cdot|\\times|\\div|π|√|\d{1,3}(?:,\d{3})+(?![\d,])|\d+(?:[.,]\d+)?|[a-zA-Z]|[-+*/^(){}\[\]·×÷−|]|\\[a-zA-Z]+|\S)")


class Cannot(Exception): pass


def parse(t):
    """LaTeX or plain text -> a function of the letters, and the letters. Cannot: it holds something that cannot be calculated."""
    L = [x for x in TOK.findall(t) if x]; i = 0; names = set()
    see = lambda: L[i] if i < len(L) else ""
    def take(x=None):
        nonlocal i
        v = see()
        if not v or x and v != x: raise Cannot(v)
        i += 1; return v
    def sums():
        a = product()
        while see() in ("+", "-", "−"): s = take(); b = product(); a = (lambda a, b, s: lambda v: a(v) + b(v) if s == "+" else a(v) - b(v))(a, b, s)
        return a
    def product():
        a = signed()
        while True:
            s = see()
            if s in ("*", "·", "×", "\\cdot", "\\times"): take(); b = signed(); a = (lambda a, b: lambda v: a(v) * b(v))(a, b)
            elif s in ("/", "÷", "\\div"): take(); b = signed(); a = (lambda a, b: lambda v: a(v) / b(v))(a, b)
            elif s and (s in ("(", "{", "√", "π", "\\pi", "\\sqrt") or s.endswith("frac") or re.fullmatch(r"[a-zA-Z]|\d.*", s)): b = power(); a = (lambda a, b: lambda v: a(v) * b(v))(a, b)
            else: return a
    def signed():
        if see() in ("-", "−"): take(); a = signed(); return lambda v: -a(v)
        if see() == "+": take(); return signed()
        return power()
    def power():
        a = atom()
        if see() == "^": take(); b = group() if see() == "{" else signed(); return lambda v: a(v) ** b(v)
        return a
    def group(): take("{"); a = sums(); take("}"); return a
    def small():
        """the argument of \\frac without brackets is one digit"""
        nonlocal i
        if see() == "{": return group()
        if see().isdigit() and len(see()) > 1: d = L[i]; L[i] = d[1:]; return lambda v: float(d[0])
        return atom()
    def atom():
        s = take()
        if s[0].isdigit(): x = float(s.replace(",", "") if re.fullmatch(r"\d{1,3}(,\d{3})+", s) else s.replace(",", ".")); return lambda v: x
        if s in ("π", "\\pi"): return lambda v: math.pi
        if s.endswith("frac"): a, b = small(), small(); return lambda v: a(v) / b(v)
        if s in ("√", "\\sqrt"):
            n = None
            if see() == "[": take(); n = sums(); take("]")
            a = group() if see() == "{" else atom(); return lambda v: root(a(v), n(v) if n else 2)
        if s == "(": a = sums(); take(")"); return a
        if s == "{": a = sums(); take("}"); return a
        if s == "|": a = sums(); take("|"); return lambda v: abs(a(v))
        if re.fullmatch("[a-zA-Z]", s): names.add(s); return lambda v: v[s]
        raise Cannot(s)
    a = sums()
    if i < len(L): raise Cannot(see())
    return a, names


def root(x, n):
    if x < 0 and n % 2 == 1: return -((-x) ** (1 / n))
    if x < 0: raise Cannot("root of a negative number")
    return x ** (1 / n)


def near(a, b): return isinstance(a, (int, float)) and isinstance(b, (int, float)) and math.isclose(a, b, rel_tol=1e-9, abs_tol=1e-9)


def equal(a, b):
    """True or False for all values of the letters; None: cannot be calculated"""
    try: (f, x), (g, y) = parse(a), parse(b)
    except (Cannot, RecursionError): return None
    rng = random.Random(7); ok = 0
    for _ in range(40):
        v = {n: rng.uniform(.3, 4) for n in x | y}
        try: p, q = f(v), g(v)
        except (Cannot, ZeroDivisionError, OverflowError, ValueError): continue
        if isinstance(p, complex) or isinstance(q, complex): continue
        if not near(p, q): return False
        ok += 1
        if ok == 5 or not v: return True
    return True if ok else None


def chains(t):
    """-> {"wrong": [...], "look": [...], "right": n, "not": n}. wrong: numbers that are not equal. look: a transformation with letters in which one step does not hold. not: equations to be solved, and what cannot be calculated."""
    R = {"wrong": [], "look": [], "right": 0, "not": 0}
    for m in re.findall(r"\$\$?(.+?)\$\$?", t, re.S):
        for c in re.split(r"\\\\|,\s|;|\\(?:quad|qquad|text\{[^}]*\}|Rightarrow|implies)", m.replace("&", "")):
            S = [s.strip() for s in c.split("=")]
            if len(S) < 2 or not all(S): continue
            V = [equal(a, b) for a, b in zip(S, S[1:])]; letters = bool(re.search(r"(?<![\\a-zA-Z])[a-zA-Z](?![a-zA-Z])", re.sub(r"\\[a-zA-Z]+", " ", c)))
            if all(v for v in V): R["right"] += 1
            elif False in V and not letters: R["wrong"].append(c.strip())
            elif False in V and True in V: R["look"].append(c.strip())
            else: R["not"] += 1
    return R


def solved(Q, own):
    """own: {"<exercise>": {"<number>": ["value", ...]}} -> (the same, different, cannot be compared)"""
    same, other, no = 0, [], []
    for u in Q["units"]:
        for x in u["exercises"]:
            for i in x["items"]:
                o = (own.get(x["id"]) or {}).get(str(i["n"]))
                if o is None: no.append(f"{x['id']} no. {i['n']}"); continue
                for k, (mine, book) in enumerate(zip(o, i["answers"])):
                    a = i["opts"].get(book[0], "") if x["type"] == "mcq" and str(mine) not in i["opts"] else book[0]; a = re.sub(r"(?<=\d)\s*[^\W\d_]{2,}\.?$", "", str(a)); r = str(mine).strip() == str(a).strip() or equal(str(mine).strip("$ "), str(a).strip("$ "))
                    if r: same += 1
                    else: (no if r is None else other).append(f"{x['id']} no. {i['n']}" + (f": worked out {mine}, in the book {a}" if r is False else ""))
                if len(o) != len(i["answers"]): other.append(f"{x['id']} no. {i['n']}: {len(o)} value(s) worked out, {len(i['answers'])} in the book")
    return same, other, no
