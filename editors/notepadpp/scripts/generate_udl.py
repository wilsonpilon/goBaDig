#!/usr/bin/env python3
"""Generate editors/notepadpp/goBaDig.userDefineLang.xml from a small
per-dialect data table, so the six <UserLang> blocks stay structurally
identical (same schema learned from real, working community UDLs -
twinBASIC_by_sokinkeso.xml and Parallax-PBASIC25-v1p1_byBruceSnyder.xml,
both from github.com/notepad-plus-plus/userDefinedLanguages) and only
differ in the data that's actually dialect-specific.
"""
import html
import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[1]

LANGS = [
    {
        "name": "goBaDig MSX Dignified",
        "ext": "dmx bad",
        "comments": '00## 01 02 03\'\' 04\'\'',
        "numprefix2": "&H &O &B",
        "numsuffix1": "% ! # $",
        "kw1": "DEFINE DECLARE INCLUDE KEEP ENDIF FUNC RET EXIT IF THEN ELSE FOR NEXT TO STEP GOTO GOSUB RETURN "
               "DIM DATA READ RESTORE ON OFF INPUT LET PRINT POKE CALL OPEN CLOSE FIELD GET PUT NAME KILL FILES "
               "LOAD SAVE RUN STOP END NEW LIST LLIST LPRINT RENUM DELETE AUTO TRON TROFF WAIT OUT WIDTH SCREEN "
               "COLOR LOCATE CLS BEEP SOUND PLAY DRAW CIRCLE LINE PSET PRESET PAINT SPRITE KEY STRIG INTERVAL "
               "ERROR RESUME ERASE MERGE MOTOR IPL KANJI MAXFILES CSAVE CLOAD BSAVE BLOAD CSRLIN CMD SWAP USING "
               "VPOKE VPEEK DEFDBL DEFINT DEFSNG DEFSTR DEFUSR AS",
        "kw2": "CHR STR INKEY USR PEEK ABS SGN SQR INT EXP LN ATN ACS ASN TAN COS SIN LEN VAL CODE TAB AT PI RND "
               "ASC ATTR BIN HEX LEFT MID MKD MKI MKS OCT RIGHT SPACE STRING FRE POS LPOS INSTR TIME DATE FIX "
               "CINT CSNG CDBL VARPTR DSKF EOF ERL ERR LOC LOF FN STICK SPC FPOS PAD PDL VDP VPEEK",
        "kw3": "AND OR NOT XOR EQV IMP MOD",
        "kw4": "TRUE FALSE",
    },
    {
        "name": "goBaDig MSX classic",
        "ext": "amx lmx asc",
        "comments": "00' 01 02 03 04",
        "numprefix2": "&H &O &B",
        "numsuffix1": "% ! # $",
        "kw1": "IF THEN ELSE FOR NEXT TO STEP GOTO GOSUB RETURN DIM DATA READ RESTORE ON OFF INPUT LET PRINT "
               "POKE CALL OPEN CLOSE FIELD GET PUT NAME KILL FILES LOAD SAVE RUN STOP END NEW LIST LLIST LPRINT "
               "RENUM DELETE AUTO TRON TROFF WAIT OUT WIDTH SCREEN COLOR LOCATE CLS BEEP SOUND PLAY DRAW CIRCLE "
               "LINE PSET PRESET PAINT SPRITE KEY STRIG INTERVAL ERROR RESUME ERASE MERGE MOTOR IPL KANJI "
               "MAXFILES CSAVE CLOAD BSAVE BLOAD CSRLIN CMD SWAP USING VPOKE VPEEK DEFDBL DEFINT DEFSNG DEFSTR "
               "DEFUSR AS REM",
        "kw2": "CHR STR INKEY USR PEEK ABS SGN SQR INT EXP LN ATN ACS ASN TAN COS SIN LEN VAL CODE TAB AT PI RND "
               "ASC ATTR BIN HEX LEFT MID MKD MKI MKS OCT RIGHT SPACE STRING FRE POS LPOS INSTR TIME DATE FIX "
               "CINT CSNG CDBL VARPTR DSKF EOF ERL ERR LOC LOF FN STICK SPC FPOS PAD PDL VDP VPEEK",
        "kw3": "AND OR NOT XOR EQV IMP MOD",
        "kw4": "",
    },
    {
        "name": "goBaDig ZX-81 Dignified",
        "ext": "dzx",
        "comments": "00## 01 02 03 04",
        "numprefix2": "",
        "numsuffix1": "$",
        "kw1": "DEFINE DECLARE INCLUDE KEEP ENDIF FUNC RET EXIT TRUE FALSE REMX COPY RETURN CLEAR UNPLOT CLS IF "
               "RANDOMIZE RAND SAVE RUN PLOT PRINT POKE NEXT PAUSE LET LIST LOAD INPUT GOSUB GOTO FOR DIM "
               "CONTINUE CONT SCROLL NEW FAST SLOW STOP LLIST LPRINT STEP TO THEN",
        "kw2": "CHR STR INKEY USR PEEK ABS SGN SQR INT EXP LN ATN ACS ASN TAN COS SIN LEN VAL CODE TAB AT PI RND",
        "kw3": "AND OR NOT",
        "kw4": "",
    },
    {
        "name": "goBaDig ZX-81 classic",
        "ext": "azx",
        "comments": "00REM 01 02 03 04",
        "numprefix2": "",
        "numsuffix1": "$",
        "kw1": "REMX COPY RETURN CLEAR UNPLOT CLS IF RANDOMIZE RAND SAVE RUN PLOT PRINT POKE NEXT PAUSE LET LIST "
               "LOAD INPUT GOSUB GOTO FOR DIM CONTINUE CONT SCROLL NEW FAST SLOW STOP LLIST LPRINT STEP TO THEN",
        "kw2": "CHR STR INKEY USR PEEK ABS SGN SQR INT EXP LN ATN ACS ASN TAN COS SIN LEN VAL CODE TAB AT PI RND",
        "kw3": "AND OR NOT",
        "kw4": "",
    },
    {
        "name": "goBaDig ZX Spectrum Dignified",
        "ext": "dzs dsp",
        "comments": "00## 01 02 03 04",
        "numprefix2": "",
        "numsuffix1": "$",
        "kw1": "DEFINE DECLARE INCLUDE KEEP ENDIF FUNC RET EXIT GO TO SUB DEF FN GOTO GOSUB PRINT LET IF THEN "
               "FOR NEXT TO STEP INPUT DIM DATA READ RESTORE STOP RETURN CLS BORDER INK PAPER PAUSE BEEP AT TAB "
               "FLASH BRIGHT INVERSE OVER PLOT DRAW CIRCLE POKE CLEAR RANDOMIZE RUN LIST NEW CONTINUE OUT REMX "
               "LOAD SAVE VERIFY MERGE LINE OPEN CLOSE LPRINT LLIST COPY PLAY",
        "kw2": "RND INKEY PI POINT SCREEN ATTR VAL CODE LEN SIN COS TAN ASN ACS ATN LN EXP INT SQR SGN ABS PEEK "
               "IN USR STR CHR FN",
        "kw3": "AND OR NOT BIN",
        "kw4": "TRUE FALSE",
    },
    {
        "name": "goBaDig ZX Spectrum classic",
        "ext": "azs asp",
        "comments": "00## 01 02 03 04",
        "numprefix2": "",
        "numsuffix1": "$",
        "kw1": "GO TO SUB DEF FN GOTO GOSUB PRINT LET IF THEN FOR NEXT TO STEP INPUT DIM DATA READ RESTORE STOP "
               "RETURN CLS BORDER INK PAPER PAUSE BEEP AT TAB FLASH BRIGHT INVERSE OVER PLOT DRAW CIRCLE POKE "
               "CLEAR RANDOMIZE RUN LIST NEW CONTINUE OUT REMX LOAD SAVE VERIFY MERGE LINE OPEN CLOSE LPRINT "
               "LLIST COPY PLAY",
        "kw2": "RND INKEY PI POINT SCREEN ATTR VAL CODE LEN SIN COS TAN ASN ACS ATN LN EXP INT SQR SGN ABS PEEK "
               "IN USR STR CHR FN",
        "kw3": "AND OR NOT BIN",
        "kw4": "TRUE FALSE",
    },
]

DELIMITERS = (
    '00&quot; 01 02&quot; 03 04 05 06 07 08 09 10 11 12 13 14 15 16 17 18 19 20 21 22 23'
)
OPERATORS1 = "+ - * / = &lt; &gt; ( ) , ; : ^ $ % ! #"

TEMPLATE = """    <UserLang name="{name}" ext="{ext}" udlVersion="2.1">
        <Settings>
            <Global caseIgnored="yes" allowFoldOfComments="no" foldCompact="no" forcePureLC="0" decimalSeparator="0" />
            <Prefix Keywords1="no" Keywords2="no" Keywords3="no" Keywords4="no" Keywords5="no" Keywords6="no" Keywords7="no" Keywords8="no" />
        </Settings>
        <KeywordLists>
            <Keywords name="Comments">{comments}</Keywords>
            <Keywords name="Numbers, prefix1"></Keywords>
            <Keywords name="Numbers, prefix2">{numprefix2}</Keywords>
            <Keywords name="Numbers, extras1"></Keywords>
            <Keywords name="Numbers, extras2"></Keywords>
            <Keywords name="Numbers, suffix1">{numsuffix1}</Keywords>
            <Keywords name="Numbers, suffix2"></Keywords>
            <Keywords name="Numbers, range"></Keywords>
            <Keywords name="Operators1">{operators1}</Keywords>
            <Keywords name="Operators2"></Keywords>
            <Keywords name="Folders in code1, open">(</Keywords>
            <Keywords name="Folders in code1, middle"></Keywords>
            <Keywords name="Folders in code1, close">)</Keywords>
            <Keywords name="Folders in code2, open"></Keywords>
            <Keywords name="Folders in code2, middle"></Keywords>
            <Keywords name="Folders in code2, close"></Keywords>
            <Keywords name="Folders in comment, open"></Keywords>
            <Keywords name="Folders in comment, middle"></Keywords>
            <Keywords name="Folders in comment, close"></Keywords>
            <Keywords name="Keywords1">{kw1}</Keywords>
            <Keywords name="Keywords2">{kw2}</Keywords>
            <Keywords name="Keywords3">{kw3}</Keywords>
            <Keywords name="Keywords4">{kw4}</Keywords>
            <Keywords name="Keywords5"></Keywords>
            <Keywords name="Keywords6"></Keywords>
            <Keywords name="Keywords7"></Keywords>
            <Keywords name="Keywords8"></Keywords>
            <Keywords name="Delimiters">{delimiters}</Keywords>
        </KeywordLists>
        <Styles>
            <WordsStyle name="DEFAULT" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="COMMENTS" fgColor="008040" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="LINE COMMENTS" fgColor="008040" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="NUMBERS" fgColor="FF8000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="KEYWORDS1" fgColor="0000FF" bgColor="FFFFFF" fontStyle="1" nesting="0" />
            <WordsStyle name="KEYWORDS2" fgColor="800080" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="KEYWORDS3" fgColor="804000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="KEYWORDS4" fgColor="804000" bgColor="FFFFFF" fontStyle="1" nesting="0" />
            <WordsStyle name="KEYWORDS5" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="KEYWORDS6" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="KEYWORDS7" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="KEYWORDS8" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="OPERATORS" fgColor="804B24" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="FOLDER IN CODE1" fgColor="1E8CFF" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="FOLDER IN CODE2" fgColor="1E8CFF" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="FOLDER IN COMMENT" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS1" fgColor="A52A2A" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS2" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS3" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS4" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS5" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS6" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS7" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
            <WordsStyle name="DELIMITERS8" fgColor="000000" bgColor="FFFFFF" fontStyle="0" nesting="0" />
        </Styles>
    </UserLang>"""


def esc(s):
    return html.escape(s, quote=False)


def main():
    blocks = []
    for lang in LANGS:
        blocks.append(TEMPLATE.format(
            name=esc(lang["name"]),
            ext=lang["ext"],
            comments=esc(lang["comments"]),
            numprefix2=esc(lang["numprefix2"]),
            numsuffix1=esc(lang["numsuffix1"]),
            operators1=OPERATORS1,
            kw1=esc(lang["kw1"]),
            kw2=esc(lang["kw2"]),
            kw3=esc(lang["kw3"]),
            kw4=esc(lang["kw4"]),
            delimiters=DELIMITERS,
        ))
    doc = (
        '<?xml version="1.0" encoding="UTF-8"?>\n'
        "<!--\n"
        "goBaDig User Defined Language para Notepad++\n"
        "Seis modos (Dignified + classic de MSX, ZX-81, ZX Spectrum).\n"
        "Gerado por editors/notepadpp/scripts/generate_udl.py a partir da\n"
        "mesma lista de palavras-chave usada nas outras extensoes (VSCode/\n"
        "Sublime). Ver editors/notepadpp/README.md.\n"
        "-->\n"
        "<NotepadPlus>\n" + "\n".join(blocks) + "\n</NotepadPlus>\n"
    )
    out = ROOT / "goBaDig.userDefineLang.xml"
    with open(out, "w", encoding="utf-8", newline="\n") as f:
        f.write(doc)
    print("wrote", out, len(doc), "bytes")


if __name__ == "__main__":
    main()
