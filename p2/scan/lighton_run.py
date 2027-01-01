# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
"""Started by engines.py inside the environment of LightOnOCR: lighton_run.py <list of {img, out}> <folder of the model>"""
import json, os, re, sys
from pathlib import Path
from mlx_vlm import generate, load
from mlx_vlm.prompt_utils import apply_chat_template
from mlx_vlm.utils import load_config

M = sys.argv[2]; model, proc = load(M); ask = apply_chat_template(proc, load_config(M), "", num_images=1)
for j in json.loads(Path(sys.argv[1]).read_text(encoding="utf-8")):
    r = generate(model, proc, ask, [j["img"]], max_tokens=4096, temperature=0.0, verbose=False); t = r if isinstance(r, str) else r.text
    l = [x for x in t.split("\n") if x.strip()]; loop = len(l) > 24 and len(set(l[-16:])) <= 2 or bool(re.search(r"(.{4,60}?)\1{8,}", t))      # a text that repeats itself for ever
    f = Path(j["out"]); f.parent.mkdir(parents=True, exist_ok=True); g = f.with_name(f.name + ".tmp")
    g.write_text(json.dumps({"lines": [{"t": x, "b": None} for x in l], "figs": [], "loop": loop}, ensure_ascii=False), encoding="utf-8"); os.replace(g, f)
