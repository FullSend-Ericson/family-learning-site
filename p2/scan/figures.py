# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""The figures are cut out of the original PDF, never drawn again. Ink at the edge of a cut: the figure may go on there."""
from engines import write


def edges(im, dark=150):
    """the sides on which something dark touches the edge"""
    g = im.convert("L"); W, H = g.size; B = {"top": (0, 0, W, 2), "bottom": (0, H - 2, W, H), "left": (0, 0, 2, H), "right": (W - 2, 0, W, H)}
    return [s for s, b in B.items() if min(W, H) > 4 and g.crop(b).getextrema()[0] < dark]


def cut(w, eng="surya", pages=None):
    """-> [(name, place, sides where it may be cut off)]. A cut that touches ink is made larger, a little at a time."""
    out = []
    for n in pages or w.pages(eng):
        for k, b in enumerate(w.load(eng, n)["figs"], 1):
            b = [max(0, b[0] - .006), max(0, b[1] - .004), min(1, b[2] + .006), min(1, b[3] + .004)]
            for _ in range(6):
                im = w.cut(n, b, 3); e = edges(im)
                if not e: break
                b = [max(0, b[0] - .012 * ("left" in e)), max(0, b[1] - .009 * ("top" in e)), min(1, b[2] + .012 * ("right" in e)), min(1, b[3] + .009 * ("bottom" in e))]
            f = w.dir / "figures" / f"{n}-{k}.png"; f.parent.mkdir(parents=True, exist_ok=True); im.save(f); out.append({"name": f.name, "page": n, "box": [round(v, 4) for v in b], "touches": edges(im)})
    write(w.dir / "figures/figures.json", out); return out
