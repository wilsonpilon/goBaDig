#!/usr/bin/env python3
"""Generate editors/ultraedit/wordfiles/*.uew from the same per-dialect
keyword data used for the Notepad++ UDL, one file per language (the
modern, v15+ UltraEdit convention: a wordfiles/ folder with one file
per language, not the legacy single wordfile.txt with many /L blocks).

Schema learned from two real, working, modern wordfiles:
- qlikview.uew (github.com/MattFryer/Qlik-UltraEdit) - /L line syntax,
  per-group "Colors = <COLORREF>" attributes, /Delimiters, /Open Brace
  Strings, /Open Fold Strings.
- tads_wordfile.txt (upload.ifarchive.org) - overall /L.../C1../C8
  structure for an older UltraEdit version.
"""
import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[1]
OUT_DIR = ROOT / "wordfiles"

LANGS = [
    {
        "file": "gobadig-msx-dignified.uew",
        "name": "goBaDig MSX Dignified",
        "ext": "DMX BAD",
        "line_comment": "##",
        "block_on": "''", "block_off": "''",
        "block_on_alt": "###", "block_off_alt": "###",
        "fold": True,
        "kw1": ["DEFINE", "DECLARE", "INCLUDE", "KEEP", "ENDIF", "FUNC", "RET", "EXIT", "IF", "THEN", "ELSE",
                "FOR", "NEXT", "TO", "STEP", "GOTO", "GOSUB", "RETURN", "DIM", "DATA", "READ", "RESTORE", "ON",
                "OFF", "INPUT", "LET", "PRINT", "POKE", "CALL", "OPEN", "CLOSE", "FIELD", "GET", "PUT", "NAME",
                "KILL", "FILES", "LOAD", "SAVE", "RUN", "STOP", "END", "NEW", "LIST", "LLIST", "LPRINT", "RENUM",
                "DELETE", "AUTO", "TRON", "TROFF", "WAIT", "OUT", "WIDTH", "SCREEN", "COLOR", "LOCATE", "CLS",
                "BEEP", "SOUND", "PLAY", "DRAW", "CIRCLE", "LINE", "PSET", "PRESET", "PAINT", "SPRITE", "KEY",
                "STRIG", "INTERVAL", "ERROR", "RESUME", "ERASE", "MERGE", "MOTOR", "IPL", "KANJI", "MAXFILES",
                "CSAVE", "CLOAD", "BSAVE", "BLOAD", "CSRLIN", "CMD", "SWAP", "USING", "VPOKE", "VPEEK", "DEFDBL",
                "DEFINT", "DEFSNG", "DEFSTR", "DEFUSR", "AS"],
        "kw2": ["CHR", "STR", "INKEY", "USR", "PEEK", "ABS", "SGN", "SQR", "INT", "EXP", "LN", "ATN", "ACS",
                "ASN", "TAN", "COS", "SIN", "LEN", "VAL", "CODE", "TAB", "AT", "PI", "RND", "ASC", "ATTR", "BIN",
                "HEX", "LEFT", "MID", "MKD", "MKI", "MKS", "OCT", "RIGHT", "SPACE", "STRING", "FRE", "POS",
                "LPOS", "INSTR", "TIME", "DATE", "FIX", "CINT", "CSNG", "CDBL", "VARPTR", "DSKF", "EOF", "ERL",
                "ERR", "LOC", "LOF", "FN", "STICK", "SPC", "FPOS", "PAD", "PDL"],
        "kw3": ["AND", "OR", "NOT", "XOR", "EQV", "IMP", "MOD", "TRUE", "FALSE"],
    },
    {
        "file": "gobadig-msx-classic.uew",
        "name": "goBaDig MSX classic",
        "ext": "AMX LMX ASC",
        "line_comment": "'",
        "block_on": None, "block_off": None,
        "block_on_alt": None, "block_off_alt": None,
        "fold": False,
        "kw1": ["IF", "THEN", "ELSE", "FOR", "NEXT", "TO", "STEP", "GOTO", "GOSUB", "RETURN", "DIM", "DATA",
                "READ", "RESTORE", "ON", "OFF", "INPUT", "LET", "PRINT", "POKE", "CALL", "OPEN", "CLOSE",
                "FIELD", "GET", "PUT", "NAME", "KILL", "FILES", "LOAD", "SAVE", "RUN", "STOP", "END", "NEW",
                "LIST", "LLIST", "LPRINT", "RENUM", "DELETE", "AUTO", "TRON", "TROFF", "WAIT", "OUT", "WIDTH",
                "SCREEN", "COLOR", "LOCATE", "CLS", "BEEP", "SOUND", "PLAY", "DRAW", "CIRCLE", "LINE", "PSET",
                "PRESET", "PAINT", "SPRITE", "KEY", "STRIG", "INTERVAL", "ERROR", "RESUME", "ERASE", "MERGE",
                "MOTOR", "IPL", "KANJI", "MAXFILES", "CSAVE", "CLOAD", "BSAVE", "BLOAD", "CSRLIN", "CMD",
                "SWAP", "USING", "VPOKE", "VPEEK", "DEFDBL", "DEFINT", "DEFSNG", "DEFSTR", "DEFUSR", "AS", "REM"],
        "kw2": ["CHR", "STR", "INKEY", "USR", "PEEK", "ABS", "SGN", "SQR", "INT", "EXP", "LN", "ATN", "ACS",
                "ASN", "TAN", "COS", "SIN", "LEN", "VAL", "CODE", "TAB", "AT", "PI", "RND", "ASC", "ATTR", "BIN",
                "HEX", "LEFT", "MID", "MKD", "MKI", "MKS", "OCT", "RIGHT", "SPACE", "STRING", "FRE", "POS",
                "LPOS", "INSTR", "TIME", "DATE", "FIX", "CINT", "CSNG", "CDBL", "VARPTR", "DSKF", "EOF", "ERL",
                "ERR", "LOC", "LOF", "FN", "STICK", "SPC", "FPOS", "PAD", "PDL"],
        "kw3": ["AND", "OR", "NOT", "XOR", "EQV", "IMP", "MOD"],
    },
    {
        "file": "gobadig-zx81-dignified.uew",
        "name": "goBaDig ZX-81 Dignified",
        "ext": "DZX",
        "line_comment": "##",
        "block_on": None, "block_off": None,
        "block_on_alt": None, "block_off_alt": None,
        "fold": True,
        "kw1": ["DEFINE", "DECLARE", "INCLUDE", "KEEP", "ENDIF", "FUNC", "RET", "EXIT", "TRUE", "FALSE", "REMX",
                "COPY", "RETURN", "CLEAR", "UNPLOT", "CLS", "IF", "RANDOMIZE", "RAND", "SAVE", "RUN", "PLOT",
                "PRINT", "POKE", "NEXT", "PAUSE", "LET", "LIST", "LOAD", "INPUT", "GOSUB", "GOTO", "FOR", "DIM",
                "CONTINUE", "CONT", "SCROLL", "NEW", "FAST", "SLOW", "STOP", "LLIST", "LPRINT", "STEP", "TO",
                "THEN"],
        "kw2": ["CHR", "STR", "INKEY", "USR", "PEEK", "ABS", "SGN", "SQR", "INT", "EXP", "LN", "ATN", "ACS",
                "ASN", "TAN", "COS", "SIN", "LEN", "VAL", "CODE", "TAB", "AT", "PI", "RND"],
        "kw3": ["AND", "OR", "NOT"],
    },
    {
        "file": "gobadig-zx81-classic.uew",
        "name": "goBaDig ZX-81 classic",
        "ext": "AZX",
        "line_comment": "REM",
        "block_on": None, "block_off": None,
        "block_on_alt": None, "block_off_alt": None,
        "fold": False,
        "kw1": ["REMX", "COPY", "RETURN", "CLEAR", "UNPLOT", "CLS", "IF", "RANDOMIZE", "RAND", "SAVE", "RUN",
                "PLOT", "PRINT", "POKE", "NEXT", "PAUSE", "LET", "LIST", "LOAD", "INPUT", "GOSUB", "GOTO",
                "FOR", "DIM", "CONTINUE", "CONT", "SCROLL", "NEW", "FAST", "SLOW", "STOP", "LLIST", "LPRINT",
                "STEP", "TO", "THEN"],
        "kw2": ["CHR", "STR", "INKEY", "USR", "PEEK", "ABS", "SGN", "SQR", "INT", "EXP", "LN", "ATN", "ACS",
                "ASN", "TAN", "COS", "SIN", "LEN", "VAL", "CODE", "TAB", "AT", "PI", "RND"],
        "kw3": ["AND", "OR", "NOT"],
    },
    {
        "file": "gobadig-spectrum-dignified.uew",
        "name": "goBaDig ZX Spectrum Dignified",
        "ext": "DZS DSP",
        "line_comment": "##",
        "block_on": None, "block_off": None,
        "block_on_alt": None, "block_off_alt": None,
        "fold": True,
        "kw1": ["DEFINE", "DECLARE", "INCLUDE", "KEEP", "ENDIF", "FUNC", "RET", "EXIT", "GO", "TO", "SUB",
                "DEF", "FN", "GOTO", "GOSUB", "PRINT", "LET", "IF", "THEN", "FOR", "NEXT", "STEP", "INPUT",
                "DIM", "DATA", "READ", "RESTORE", "STOP", "RETURN", "CLS", "BORDER", "INK", "PAPER", "PAUSE",
                "BEEP", "AT", "TAB", "FLASH", "BRIGHT", "INVERSE", "OVER", "PLOT", "DRAW", "CIRCLE", "POKE",
                "CLEAR", "RANDOMIZE", "RUN", "LIST", "NEW", "CONTINUE", "OUT", "REMX", "LOAD", "SAVE", "VERIFY",
                "MERGE", "LINE", "OPEN", "CLOSE", "LPRINT", "LLIST", "COPY", "PLAY"],
        "kw2": ["RND", "INKEY", "PI", "POINT", "SCREEN", "ATTR", "VAL", "CODE", "LEN", "SIN", "COS", "TAN",
                "ASN", "ACS", "ATN", "LN", "EXP", "INT", "SQR", "SGN", "ABS", "PEEK", "IN", "USR", "STR", "CHR",
                "FN"],
        "kw3": ["AND", "OR", "NOT", "BIN", "TRUE", "FALSE"],
    },
    {
        "file": "gobadig-spectrum-classic.uew",
        "name": "goBaDig ZX Spectrum classic",
        "ext": "AZS ASP",
        "line_comment": "##",
        "block_on": None, "block_off": None,
        "block_on_alt": None, "block_off_alt": None,
        "fold": False,
        "kw1": ["GO", "TO", "SUB", "DEF", "FN", "GOTO", "GOSUB", "PRINT", "LET", "IF", "THEN", "FOR", "NEXT",
                "STEP", "INPUT", "DIM", "DATA", "READ", "RESTORE", "STOP", "RETURN", "CLS", "BORDER", "INK",
                "PAPER", "PAUSE", "BEEP", "AT", "TAB", "FLASH", "BRIGHT", "INVERSE", "OVER", "PLOT", "DRAW",
                "CIRCLE", "POKE", "CLEAR", "RANDOMIZE", "RUN", "LIST", "NEW", "CONTINUE", "OUT", "REMX",
                "LOAD", "SAVE", "VERIFY", "MERGE", "LINE", "OPEN", "CLOSE", "LPRINT", "LLIST", "COPY", "PLAY"],
        "kw2": ["RND", "INKEY", "PI", "POINT", "SCREEN", "ATTR", "VAL", "CODE", "LEN", "SIN", "COS", "TAN",
                "ASN", "ACS", "ATN", "LN", "EXP", "INT", "SQR", "SGN", "ABS", "PEEK", "IN", "USR", "STR", "CHR",
                "FN"],
        "kw3": ["AND", "OR", "NOT", "BIN", "TRUE", "FALSE"],
    },
]

DELIMITERS = '! "\'\t$%&()*+,-/:;<=>?@[\\]^{|}~'


def colorref(r, g, b):
    return b * 65536 + g * 256 + r


COLOR_KW1 = colorref(0, 0, 255)       # azul (statements)
COLOR_KW2 = colorref(128, 0, 128)     # roxo (funcoes)
COLOR_KW3 = colorref(128, 64, 0)      # marrom (operadores/booleanos por nome)
COLOR_COMMENT = colorref(0, 128, 64)  # verde
COLOR_NUMBER = colorref(255, 128, 0)  # laranja
COLOR_STRING = colorref(165, 42, 42)  # marrom-avermelhado


def wrap(words, width=90):
    lines, cur, cur_len = [], [], 0
    for w in words:
        if cur and cur_len + 1 + len(w) > width:
            lines.append(" ".join(cur))
            cur, cur_len = [], 0
        cur.append(w)
        cur_len += len(w) + 1
    if cur:
        lines.append(" ".join(cur))
    return "\n".join(lines)


def build(lang):
    fields = [f'/L1"{lang["name"]}" Nocase', f'Line Comment = {lang["line_comment"]}']
    if lang["block_on"]:
        fields.append(f'Block Comment On = {lang["block_on"]}')
        fields.append(f'Block Comment Off = {lang["block_off"]}')
    if lang["block_on_alt"]:
        fields.append(f'Block Comment On Alt = {lang["block_on_alt"]}')
        fields.append(f'Block Comment Off Alt = {lang["block_off_alt"]}')
    fields.append('String Chars = "')
    fields.append('Escape Char = \\')
    fields.append(f'File Extensions = {lang["ext"]}')
    l_line = " ".join(fields)

    colors = f"{colorref(0,0,0)},{COLOR_COMMENT},{COLOR_STRING},{COLOR_NUMBER},{colorref(0,0,0)},"
    backs = "16777215,16777215,16777215,16777215,16777215,"
    autobacks = "1,1,1,1,1,"
    fontstyles = "0,0,0,0,0,"

    parts = [
        l_line,
        f"/Colors = {colors}",
        f"/Colors Back = {backs}",
        f"/Colors Auto Back = {autobacks}",
        f"/Font Style = {fontstyles}",
    ]
    if lang["fold"]:
        parts.append('/Open Fold Strings = "If"')
        parts.append('/Close Fold Strings = "EndIf"')
    parts.append('/Open Brace Strings = "("')
    parts.append('/Close Brace Strings = ")"')
    parts.append(f'/Delimiters = {DELIMITERS}')
    parts.append(f'/C1"Statements" Colors = {COLOR_KW1} Font Style = 1')
    parts.append(wrap(lang["kw1"]))
    parts.append(f'/C2"Functions" Colors = {COLOR_KW2} Font Style = 0')
    parts.append(wrap(lang["kw2"]))
    parts.append(f'/C3"Operators and booleans" Colors = {COLOR_KW3} Font Style = 0')
    parts.append(wrap(lang["kw3"]))
    return "\n".join(parts) + "\n"


def main():
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    for lang in LANGS:
        text = build(lang)
        out = OUT_DIR / lang["file"]
        with open(out, "w", encoding="utf-8", newline="\r\n") as f:
            f.write(text)
        print("wrote", out)


if __name__ == "__main__":
    main()
