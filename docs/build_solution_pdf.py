"""Build docs/solution-document.html and docs/solution-document.pdf from docs/solution-document.md.

Run from anywhere:  python build_solution_pdf.py
Needs Chrome or Edge, and network access to load marked and Mermaid from jsDelivr.

The Markdown is embedded in the HTML page as-is. In the browser, marked renders it
and Mermaid draws every ```mermaid block as SVG. When all diagrams are drawn, the
page sets <body data-ready="yes">. Headless Chrome then prints the page to PDF
with a virtual-time budget long enough for the scripts to finish.
"""

import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
SRC = HERE / "solution-document.md"
HTML = HERE / "solution-document.html"
PDF = HERE / "solution-document.pdf"

BROWSERS = [
    r"C:\Program Files\Google\Chrome\Application\chrome.exe",
    r"C:\Program Files (x86)\Google\Chrome\Application\chrome.exe",
    r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe",
    r"C:\Program Files\Microsoft\Edge\Application\msedge.exe",
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
    "google-chrome",
    "chromium",
    "microsoft-edge",
]

PAGE = """<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Hendrix: Solution Document</title>
<style>
  @page { size: A4; margin: 18mm 16mm 18mm 16mm; }
  * { box-sizing: border-box; }
  body { font: 10.5pt/1.5 "Segoe UI", system-ui, -apple-system, Helvetica, Arial, sans-serif;
         color: #1c1917; margin: 0; }
  main { max-width: 100%; }
  h1 { font-size: 22pt; margin: 0 0 8pt; }
  h2 { font-size: 15pt; margin: 22pt 0 8pt; padding-bottom: 3pt; border-bottom: 1px solid #d6d3d1;
       break-after: avoid; }
  h3 { font-size: 12pt; margin: 16pt 0 6pt; break-after: avoid; }
  h4 { font-size: 10.5pt; margin: 12pt 0 4pt; break-after: avoid; }
  p, li { orphans: 3; widows: 3; }
  hr { border: 0; border-top: 1px solid #e7e5e4; margin: 14pt 0; }
  a { color: #1d4ed8; text-decoration: none; }
  code { font: 9pt Consolas, "Cascadia Mono", Menlo, monospace; background: #f5f5f4;
         padding: 0 2pt; border-radius: 2pt; }
  pre { background: #f5f5f4; border: 1px solid #e7e5e4; border-radius: 4pt; padding: 8pt;
        overflow: hidden; white-space: pre-wrap; break-inside: avoid; }
  pre code { background: none; padding: 0; font-size: 8.5pt; line-height: 1.35; }
  table { border-collapse: collapse; width: 100%; margin: 8pt 0; font-size: 9pt; }
  thead { display: table-header-group; }
  tr { break-inside: avoid; }
  th, td { border: 1px solid #d6d3d1; padding: 3pt 5pt; text-align: left; vertical-align: top; }
  th { background: #f5f5f4; }
  blockquote { margin: 8pt 0; padding: 2pt 10pt; border-left: 3px solid #d6d3d1; color: #44403c; }
  .diagram { margin: 10pt 0; text-align: center; break-inside: avoid; }
  .diagram svg { max-width: 100%; max-height: 235mm; height: auto; }
  .diagram-error { color: #b91c1c; font-weight: 600; }
</style>
</head>
<body>
<main id="doc"></main>
<script id="source" type="application/json">__SOURCE__</script>
<script type="module">
  import { marked } from "https://cdn.jsdelivr.net/npm/marked@12/lib/marked.esm.js";
  import mermaid from "https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs";

  const md = JSON.parse(document.getElementById("source").textContent);
  const renderer = new marked.Renderer();
  const baseCode = renderer.code.bind(renderer);
  renderer.code = function (code, lang, escaped) {
    // marked 12 passes (code, lang); newer versions pass one token object.
    const text = typeof code === "object" ? code.text : code;
    const language = typeof code === "object" ? code.lang : lang;
    if (language === "mermaid") {
      const div = document.createElement("div");
      div.className = "diagram mermaid";
      div.textContent = text;
      return div.outerHTML;
    }
    return baseCode(code, lang, escaped);
  };
  document.getElementById("doc").innerHTML = marked.parse(md, { renderer, gfm: true });

  mermaid.initialize({ startOnLoad: false, theme: "neutral", securityLevel: "strict",
                       flowchart: { useMaxWidth: true }, sequence: { useMaxWidth: true } });
  const nodes = [...document.querySelectorAll(".mermaid")];
  let failed = 0;
  for (const [i, el] of nodes.entries()) {
    try {
      const { svg } = await mermaid.render("d" + i, el.textContent);
      el.innerHTML = svg;
    } catch (e) {
      failed++;
      el.innerHTML = '<p class="diagram-error">Diagram ' + (i + 1) + " failed to render: " + e.message + "</p>";
    }
  }
  document.body.dataset.diagrams = String(nodes.length);
  document.body.dataset.failed = String(failed);
  document.body.dataset.ready = "yes";
</script>
</body>
</html>
"""


def find_browser():
    for b in BROWSERS:
        if os.path.isabs(b) and Path(b).exists():
            return b
        found = shutil.which(b)
        if found:
            return found
    sys.exit("Chrome or Edge not found; open solution-document.html and print it to PDF instead.")


def main():
    md = SRC.read_text(encoding="utf-8")
    # Escape "</" so the Markdown cannot close the <script> tag it sits in.
    source = json.dumps(md).replace("</", "<\\/")
    HTML.write_text(PAGE.replace("__SOURCE__", source), encoding="utf-8")
    print(f"Wrote {HTML}")

    browser = find_browser()
    cmd = [
        browser,
        "--headless=new",
        "--disable-gpu",
        "--no-pdf-header-footer",
        "--virtual-time-budget=60000",
        "--run-all-compositor-stages-before-draw",
        f"--print-to-pdf={PDF}",
        HTML.as_uri(),
    ]
    subprocess.run(cmd, check=True, timeout=180)
    print(f"Wrote {PDF}")


if __name__ == "__main__":
    main()
