package tui

type keyHelp struct {
	key  string
	desc string
}

var listKeys = []keyHelp{
	{
		key:  "enter",
		desc: "connect",
	},
	{
		key:  "a",
		desc: "add",
	},
	{
		key:  "e",
		desc: "edit",
	},
	{
		key:  "x",
		desc: "delete",
	},
	{
		key:  "d",
		desc: "details",
	},
	{
		key:  "/",
		desc: "filter",
	},
	{
		key:  "r",
		desc: "reload",
	},
	{
		key:  "?",
		desc: "help",
	},
	{
		key:  "q",
		desc: "quit",
	},
}

var helpKeys = []keyHelp{
	{
		key:  "esc/?",
		desc: "close",
	},
	{
		key:  "q",
		desc: "quit",
	},
}

var addDSNKeys = []keyHelp{
	{
		key:  "enter",
		desc: "next",
	},
	{
		key:  "esc",
		desc: "cancel",
	},
}

var addAliasKeys = []keyHelp{
	{
		key:  "enter",
		desc: "add",
	},
	{
		key:  "esc",
		desc: "cancel",
	},
}

var editKeys = []keyHelp{
	{
		key:  "enter",
		desc: "save",
	},
	{
		key:  "tab",
		desc: "next",
	},
	{
		key:  "esc",
		desc: "cancel",
	},
}

var deleteKeys = []keyHelp{
	{
		key:  "y",
		desc: "delete",
	},
	{
		key:  "n/esc",
		desc: "cancel",
	},
}

var detailKeys = []keyHelp{
	{
		key:  "enter",
		desc: "connect",
	},
	{
		key:  "j/k",
		desc: "scroll",
	},
	{
		key:  "g/G",
		desc: "top/bottom",
	},
	{
		key:  "d/esc",
		desc: "close",
	},
}
