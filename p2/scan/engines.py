# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""The engines that read a page. All of them run on this computer, no page is sent anywhere. Each gives the same:
{"lines": [{"t": text, "b": [x0, y0, x1, y1] or null}], "figs": [[x0, y0, x1, y1]]}, places as fractions of the page, y from the top.
What was read once is kept in <work>/<engine>/<page>.json: a run that was stopped goes on where it was.
A new engine: one function here and its name in RUN."""
import html, io, json, os, re, shutil, subprocess, sys, tempfile
from pathlib import Path

HOME = Path(os.environ.get("SCAN_HOME", Path.home() / ".family-learning-scan"))
SIDE = 1700      # long side of a page picture in pixels


def write(f, x):
    """whole or not at all"""
    f = Path(f); f.parent.mkdir(parents=True, exist_ok=True); t = f.with_name(f.name + ".tmp")
    t.write_text(x if isinstance(x, str) else json.dumps(x, ensure_ascii=False, indent=1), encoding="utf-8"); os.replace(t, f)


def get(f): return json.loads(Path(f).read_text(encoding="utf-8"))


class Work:
    """the folder of one scan: run/scan/<name>. The PDF itself is only read."""
    def __init__(o, folder, pdf=None):
        o.dir = Path(folder); o.name = o.dir.name; f = o.dir / "scan.json"; o._doc = None
        if pdf:
            pdf = str(Path(pdf).resolve())
            if not Path(pdf).is_file(): raise SystemExit(f"STOP: there is no such file: {pdf}")
            if f.exists() and get(f)["pdf"] != pdf: raise SystemExit(f"STOP: {o.dir} belongs to another PDF; choose another --name")
            if not f.exists(): write(f, {"pdf": pdf})
        if not f.exists(): raise SystemExit(f"STOP: nothing was read under the name {o.name} yet")
        o.pdf = get(f)["pdf"]

    def doc(o):
        if o._doc is None:
            import pymupdf
            o._doc = pymupdf.open(o.pdf)
        return o._doc

    def picture(o, n):
        f = o.dir / "pages" / f"{n:04d}.png"
        if not f.exists():
            import pymupdf
            p = o.doc()[n - 1]; z = SIDE / max(p.rect.width, p.rect.height); f.parent.mkdir(parents=True, exist_ok=True); t = f.with_name(f.stem + ".part.png")
            p.get_pixmap(matrix=pymupdf.Matrix(z, z), colorspace=pymupdf.csGRAY).save(t); os.replace(t, f)
        return f

    def cut(o, n, box, z=3.0):
        """a small piece of the original page as a picture"""
        import pymupdf
        from PIL import Image
        p = o.doc()[n - 1]; r = p.rect; x0, y0, x1, y1 = box; z = min(z, 1100 / max(1, (x1 - x0) * r.width))
        m = p.get_pixmap(matrix=pymupdf.Matrix(z, z), colorspace=pymupdf.csGRAY, clip=pymupdf.Rect(r.x0 + x0 * r.width, r.y0 + y0 * r.height, r.x0 + x1 * r.width, r.y0 + y1 * r.height))
        return Image.frombytes("L", (m.width, m.height), m.samples)

    def keep(o, eng, n): return o.dir / eng / f"{n:04d}.json"
    def load(o, eng, n): f = o.keep(eng, n); return get(f) if f.exists() else None
    def pages(o, eng): return sorted(int(f.stem) for f in (o.dir / eng).glob("[0-9]*.json"))


# ---------- the order of reading ----------
def rows(L):
    """top to bottom; what stands at the same height is read from left to right"""
    out = []
    for l in sorted(L, key=lambda l: l["b"][1]):
        h = l["b"][3] - l["b"][1]; m = (l["b"][1] + l["b"][3]) / 2
        if out and abs(m - out[-1][0]) < .5 * h: out[-1][1].append(l)
        else: out.append([m, [l]])
    return [l for _, r in out for l in sorted(r, key=lambda l: l["b"][0])]


def gutter(L):
    """the empty strip between two columns, or None"""
    best = None
    for k in range(30, 71):
        x = k / 100; over = sum(l["b"][0] < x - .004 and l["b"][2] > x + .004 for l in L); a = sum(l["b"][2] <= x + .004 for l in L); b = len(L) - over - a
        if min(a, b) >= max(3, .25 * len(L)) and over <= .2 * len(L) and (best is None or (over, abs(x - .5)) < best[0]): best = ((over, abs(x - .5)), x)
    return best and best[1]


def order(L):
    """a page in two columns: the left one first. A line over both columns divides the page."""
    x = gutter(L) if len(L) >= 6 else None
    if x is None: return rows(L)
    out, left, right = [], [], []
    for l in rows(L):
        if l["b"][0] < x - .004 and l["b"][2] > x + .004: out += rows(left) + rows(right) + [l]; left, right = [], []
        else: (left if l["b"][2] <= x + .004 else right).append(l)
    return out + rows(left) + rows(right)


# ---------- the engines ----------
def text(w, L, lang, say):
    """the text that is already in the PDF. A scan has none."""
    for n in L:
        p = w.doc()[n - 1]; r = p.rect; f = lambda b: [round((b[0] - r.x0) / r.width, 4), round((b[1] - r.y0) / r.height, 4), round((b[2] - r.x0) / r.width, 4), round((b[3] - r.y0) / r.height, 4)]
        out = [{"t": t, "b": f(l["bbox"])} for b in p.get_text("dict")["blocks"] for l in b.get("lines", []) if (t := "".join(s["text"] for s in l["spans"])).strip()]
        write(w.keep("text", n), {"lines": order(out), "figs": [f(i["bbox"]) for i in p.get_image_info()]}); say(n)


def vision_lines(im, langs):
    """Apple Vision, on the processor: after a restart of the Mac the Neural Engine can give an empty result without an error"""
    import objc, Vision
    from Foundation import NSData
    b = io.BytesIO(); im.save(b, "PNG"); b = b.getvalue()
    with objc.autorelease_pool():
        q = Vision.VNRecognizeTextRequest.alloc().init(); q.setRecognitionLevel_(0); q.setRecognitionLanguages_(list(langs)); d, _ = q.supportedComputeStageDevicesAndReturnError_(None)
        for s in d or {}:
            cpu = [x for x in d[s] if "CPU" in type(x).__name__]
            if cpu: q.setComputeDevice_forComputeStage_(cpu[0], s)
        ok, e = Vision.VNImageRequestHandler.alloc().initWithData_options_(NSData.dataWithBytes_length_(b, len(b)), None).performRequests_error_([q], None)
        if not ok: raise SystemExit(f"STOP: Apple Vision: {e}")
        out = []
        for x in q.results() or []:
            c = x.topCandidates_(1)
            if c: r = x.boundingBox(); out.append({"t": str(c[0].string()), "b": [round(v, 4) for v in (r.origin.x, 1 - r.origin.y - r.size.height, r.origin.x + r.size.width, 1 - r.origin.y)]})
        return out


def vision(w, L, lang, say):
    from PIL import Image, ImageDraw, ImageFont
    langs = [{"fr": "fr-FR", "en": "en-US", "zh": "zh-Hans", "de": "de-DE", "es": "es-ES", "it": "it-IT"}.get(x, x) for x in lang]
    for n in L:
        with Image.open(w.picture(n)) as im: im = im.convert("L")
        r = vision_lines(im, langs)
        if not r and im.getextrema()[0] < 140:      # ink, but nothing read: does Vision work at all?
            k = Image.new("L", (1100, 140), 255); ImageDraw.Draw(k).text((30, 35), "Vision reads this line 2026", fill=0, font=ImageFont.load_default(size=56))
            if "2026" not in " ".join(x["t"] for x in vision_lines(k, ["en-US"])): raise SystemExit("STOP: Apple Vision reads nothing, not even a line with known words. After a restart of the Mac wait a while, then start again.")
        write(w.keep("vision", n), {"lines": order(r), "figs": []}); say(n)


def surya(w, L, lang, say):
    """formulas, tables, columns. 20 pages at a time, one run at a time."""
    from PIL import Image
    exe = Path(sys.executable).with_name("surya_ocr"); env = dict(os.environ)
    if sys.platform == "darwin": env.setdefault("SURYA_INFERENCE_BACKEND", "llamacpp")
    HOME.mkdir(parents=True, exist_ok=True); lock = (HOME / "surya.lock").open("w")
    try:
        import fcntl
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except ImportError: pass
    except OSError: raise SystemExit("STOP: another Surya is running; two at the same time disturb each other")
    for i in range(0, len(L), 20):
        with tempfile.TemporaryDirectory() as t:
            t = Path(t); (t / "in").mkdir(); part = L[i:i + 20]
            for n in part: shutil.copyfile(w.picture(n), t / "in" / f"{n:04d}.png")
            r = subprocess.run([str(exe), str(t / "in"), "--output_dir", str(t / "out")], capture_output=True, text=True, env=env); f = t / "out/in/results.json"
            if r.returncode or not f.exists(): raise SystemExit("STOP: Surya: " + (r.stderr or r.stdout)[-600:])
            R = get(f)
            for n in part:
                with Image.open(t / "in" / f"{n:04d}.png") as im: size = im.size
                write(w.keep("surya", n), surya_page(R[f"{n:04d}"][0], *size)); say(n)


def surya_page(r, w, h):
    lines, figs = [], []
    for b in sorted(r["blocks"], key=lambda b: b.get("reading_order", 0)):
        x0, y0, x1, y1 = b["bbox"]; box = [round(x0 / w, 4), round(y0 / h, 4), round(x1 / w, 4), round(y1 / h, 4)]
        if b["label"] in ("Picture", "Figure", "Diagram"):
            if x1 - x0 > .05 * w and y1 - y0 > 28: figs.append(box)
        elif b.get("html"): lines.append({"t": b["html"], "b": box, **({"head": 1} if b["label"] in ("PageHeader", "PageFooter") else {})})
    return {"lines": lines, "figs": figs}


def lighton(w, L, lang, say):
    """LightOnOCR has an environment of its own (install.sh), so that it changes nothing for Surya. It gives text without places."""
    py = HOME / "lighton/env/bin/python"; model = HOME / "lighton/model"
    if not (model / "READY").exists(): raise SystemExit("STOP: LightOnOCR is not installed: p2/scan/install.sh lighton")
    for i in range(0, len(L), 20):
        with tempfile.TemporaryDirectory() as t:
            j = Path(t) / "todo.json"; write(j, [{"img": str(w.picture(n)), "out": str(w.keep("lighton", n))} for n in L[i:i + 20]])
            r = subprocess.run([str(py), str(Path(__file__).with_name("lighton_run.py")), str(j), str(model)], capture_output=True, text=True, env={**os.environ, "HF_HUB_OFFLINE": "1"})
            if r.returncode: raise SystemExit("STOP: LightOnOCR: " + (r.stderr or r.stdout)[-600:])
            for n in L[i:i + 20]: say(n)


RUN = {"text": text, "vision": vision, "surya": surya, "lighton": lighton}


def read(w, eng, L, lang):
    todo = [n for n in L if not w.keep(eng, n).exists()]
    if todo: RUN[eng](w, todo, lang, lambda n: print(f"  {eng}: page {n} ({todo.index(n) + 1} of {len(todo)})", flush=True))


def show(t):
    """a line for the draft: simple html becomes text, formulas stand in $...$"""
    t = re.sub(r"!\[[^\]]*\]\([^)]*\)", "", t); t = re.sub(r"^#{1,6} |\*\*", "", t)
    t = re.sub(r"<math[^>]*>(.*?)</math>", lambda m: "$" + m[1].strip() + "$", t, flags=re.S); t = re.sub(r"</t[dh]>\s*<t[dh][^>]*>", " | ", t); t = re.sub(r"</(?:p|div|li|tr|h\d)>|<br\s*/?>", "\n", t)
    return html.unescape(re.sub(r"</?[a-zA-Z][^<>]*>", "", t)).strip()


def draft(w, eng):
    """the whole reading of one engine as one text, with the page numbers"""
    out = []
    for n in w.pages(eng):
        r = w.load(eng, n); out.append(f"\n## page {n}\n")
        if r.get("loop"): out.append("[the engine repeats itself on this page: do not use it]\n")
        out += [show(l["t"]) for l in r["lines"] if not l.get("head")] + [f"[figure {n}-{i}]" for i, _ in enumerate(r["figs"], 1)]
    f = w.dir / f"draft-{eng}.md"; write(f, "\n".join(out).strip() + "\n"); return f
