"""Build docs/diagrams.html from the Mermaid blocks in docs/solution-notes.md.

Run from anywhere:  python build_diagrams.py
The notes stay the single source of truth; this page is just a viewer.
"""

import html
import re
from pathlib import Path

HERE = Path(__file__).resolve().parent
NOTES = HERE / "solution-notes.md"
OUT = HERE / "diagrams.html"


def extract(markdown: str):
    """Return (heading, mermaid_source) pairs in document order."""
    heading = "Diagram"
    blocks = []
    in_block = False
    lines = []
    for line in markdown.splitlines():
        if not in_block:
            m = re.match(r"^#{2,4}\s+(.*)", line)
            if m:
                heading = m.group(1).strip()
            elif line.strip() == "```mermaid":
                in_block, lines = True, []
        elif line.strip() == "```":
            blocks.append((heading, "\n".join(lines)))
            in_block = False
        else:
            lines.append(line)
    return blocks


PAGE = """<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Business Idea Simulator: diagrams</title>
<style>
  :root {{ color-scheme: light dark; --bg:#fafaf9; --fg:#1c1917; --muted:#78716c; --card:#ffffff; --line:#e7e5e4; }}
  [data-theme="dark"] {{ --bg:#0c0a09; --fg:#f5f5f4; --muted:#a8a29e; --card:#1c1917; --line:#292524; }}
  * {{ box-sizing: border-box; }}
  body {{ margin:0; background:var(--bg); color:var(--fg);
         font: clamp(15px, 0.9rem + 0.2vw, 17px)/1.5 system-ui, -apple-system, "Segoe UI", sans-serif; }}
  header {{ position:sticky; top:0; background:var(--bg); border-bottom:1px solid var(--line);
           padding:12px clamp(16px, 4vw, 48px); display:flex; gap:16px; align-items:center; z-index:1; }}
  header h1 {{ font-size:1rem; margin:0; font-weight:600; }}
  header button {{ margin-left:auto; background:var(--card); color:var(--fg); border:1px solid var(--line);
                  border-radius:6px; padding:6px 12px; cursor:pointer; font:inherit; }}
  nav {{ padding:16px clamp(16px, 4vw, 48px) 0; display:flex; flex-wrap:wrap; gap:8px; }}
  nav a {{ color:var(--muted); text-decoration:none; font-size:.875rem; border:1px solid var(--line);
          border-radius:999px; padding:2px 10px; }}
  nav a:hover {{ color:var(--fg); }}
  main {{ padding:16px clamp(16px, 4vw, 48px) 64px; display:grid; gap:24px;
         grid-template-columns:repeat(auto-fit, minmax(min(100%, 640px), 1fr)); }}
  section {{ background:var(--card); border:1px solid var(--line); border-radius:10px; padding:20px; overflow:auto; }}
  section h2 {{ font-size:1rem; margin:0 0 12px; font-weight:600; }}
  .mermaid {{ display:flex; justify-content:center; }}
  .mermaid svg {{ max-width:100%; height:auto; }}
  p.note {{ color:var(--muted); font-size:.875rem; padding:0 clamp(16px, 4vw, 48px); margin:12px 0 0; }}
</style>
</head>
<body>
<header>
  <h1>Business Idea Simulator: visual workflows</h1>
  <button id="theme" type="button">Dark mode</button>
</header>
<p class="note">Generated from solution-notes.md. Edit the notes, then run build_diagrams.py to refresh.</p>
<nav>{nav}</nav>
<main>{sections}</main>
<script type="module">
  import mermaid from "https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs";
  const sources = [...document.querySelectorAll(".mermaid")].map(el => el.textContent);
  async function render(dark) {{
    document.documentElement.dataset.theme = dark ? "dark" : "light";
    document.getElementById("theme").textContent = dark ? "Light mode" : "Dark mode";
    mermaid.initialize({{ startOnLoad:false, theme: dark ? "dark" : "neutral", securityLevel:"strict" }});
    document.querySelectorAll(".mermaid").forEach((el, i) => {{
      el.removeAttribute("data-processed");
      el.textContent = sources[i];
    }});
    await mermaid.run();
  }}
  let dark = matchMedia("(prefers-color-scheme: dark)").matches;
  render(dark);
  document.getElementById("theme").addEventListener("click", () => render(dark = !dark));
</script>
</body>
</html>
"""


def main():
    blocks = extract(NOTES.read_text(encoding="utf-8"))
    nav, sections = [], []
    for i, (heading, src) in enumerate(blocks, 1):
        anchor = f"d{i}"
        title = html.escape(heading)
        nav.append(f'<a href="#{anchor}">{title}</a>')
        sections.append(
            f'<section id="{anchor}"><h2>{title}</h2>'
            f'<pre class="mermaid">{html.escape(src)}</pre></section>'
        )
    OUT.write_text(PAGE.format(nav="".join(nav), sections="".join(sections)), encoding="utf-8")
    print(f"Wrote {OUT} with {len(blocks)} diagrams")


if __name__ == "__main__":
    main()
