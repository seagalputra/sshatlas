package main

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
		key:  "/",
		desc: "filter",
	},
	{
		key:  "esc",
		desc: "clear filter",
	},
	{
		key:  "d",
		desc: "details",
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
		key:  "d/esc",
		desc: "back",
	},
	{
		key:  "r",
		desc: "reload",
	},
	{
		key:  "q",
		desc: "quit",
	},
}
