package main

type keyHelp struct {
	key  string
	desc string
}

var listKeys = []keyHelp{
	{"enter", "connect"},
	{"/", "filter"},
	{"esc", "clear filter"},
	{"d", "details"},
	{"r", "reload"},
	{"?", "help"},
	{"q", "quit"},
}

var detailKeys = []keyHelp{
	{"enter", "connect"},
	{"j/k", "scroll"},
	{"d/esc", "back"},
	{"r", "reload"},
	{"q", "quit"},
}
