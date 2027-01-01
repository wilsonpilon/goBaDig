#!/usr/bin/env python3
"""Regenerate editors/sublime/syntaxes/*.tmLanguage from the JSON
TextMate grammars that feed the VS Code extension (editors/vscode/
syntaxes/*.tmLanguage.json), so both editors share one source of
truth (OUTLINE.md, Bloco 8/5.5). Run from the repository root:

    python editors/sublime/scripts/convert_tmlanguage.py
"""
import json
import pathlib
import plistlib

ROOT = pathlib.Path(__file__).resolve().parents[2]
SRC_DIR = ROOT / "editors" / "vscode" / "syntaxes"
DST_DIR = ROOT / "editors" / "sublime" / "syntaxes"

PAIRS = [
    ("msx-dignified.tmLanguage.json", "msx-dignified.tmLanguage"),
    ("msx-classic.tmLanguage.json", "msx-classic.tmLanguage"),
    ("zx81-dignified.tmLanguage.json", "zx81-dignified.tmLanguage"),
    ("zx81-classic.tmLanguage.json", "zx81-classic.tmLanguage"),
    ("spectrum-dignified.tmLanguage.json", "spectrum-dignified.tmLanguage"),
    ("spectrum-classic.tmLanguage.json", "spectrum-classic.tmLanguage"),
]


def main():
    for src_name, dst_name in PAIRS:
        data = json.loads((SRC_DIR / src_name).read_text(encoding="utf-8"))
        data.pop("$schema", None)
        with open(DST_DIR / dst_name, "wb") as f:
            plistlib.dump(data, f, fmt=plistlib.FMT_XML, sort_keys=False)
        print("wrote", dst_name)


if __name__ == "__main__":
    main()
