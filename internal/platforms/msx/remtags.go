package msx

import "github.com/wilsonpilon/goBaDig/internal/core"

// remtagGroups are the remtags valid in a .dmx source, mirroring each
// tool interface's own Expose().remtags in the original
// (msx/tokenizer_interface.py, msx/emulator_interface.py) plus
// MSXBAS2ROM's (this port's own).
var remtagGroups = []core.RemtagGroup{
	{Program: "MSX Batoken", Tags: []core.Remtag{
		{Name: "TK_TOKENIZE", Help: "Tokenize the ASCII code.", Metavar: "True or false"},
		{Name: "TK_LIST", Help: "Export a list file.", Metavar: "Bytes_per_row(0-32, 0=off)"},
		{Name: "TK_DEL_ASCII", Help: "Delete the ASCII file after tokenizing.", Metavar: "True or false"},
		{Name: "TK_VERBOSE", Help: "Level of information given.", Metavar: "0-5"},
	}},
	{Program: "openMSX", Tags: []core.Remtag{
		{Name: "EM_RUN", Help: "Open openMSX and run the code.", Metavar: "True or false"},
		{Name: "EM_SETTING", Help: "Load openMSX with a setting config.", Metavar: "Setting_file"},
		{Name: "EM_MACHINE", Help: "Load openMSX with a custom machine.", Metavar: "Machine_name"},
		{Name: "EM_EXTENSION", Help: "Load openMSX with a custom disk extension.", Metavar: "Extension_name:slot"},
		{Name: "EM_NOTHROTTLE", Help: "Load openMSX with throttle on or off.", Metavar: "True or false"},
		{Name: "EM_MONITOR", Help: "Monitor the code execution on openMSX.", Metavar: "True or false"},
		{Name: "EM_VERBOSE", Help: "Level of information given.", Metavar: "0-4"},
	}},
	{Program: "MSXBAS2ROM", Tags: []core.Remtag{
		{Name: core.RemtagBas2Rom, Help: "Compile to a ROM with MSXBAS2ROM instead of tokenizing.", Metavar: "True or false"},
		{Name: core.RemtagBas2RomArgs, Help: "Extra msxbas2rom arguments (ROM type etc.).", Metavar: "arguments"},
	}},
}
