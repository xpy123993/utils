package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

type ArgSpec struct {
	Num int
}

type CommandHandler struct {
	Argument ArgSpec
	Do       func([]string) error
	HelpText string
	FlagSet  *flag.FlagSet
}

type CommandBundle map[string]*CommandHandler

func NewCLI() CommandBundle {
	c := CommandBundle{}
	c["help"] = &CommandHandler{
		HelpText: "describe subcommand",
		Argument: ArgSpec{Num: 1},
		Do: func(s []string) error {
			handler, ok := c[s[0]]
			if !ok {
				printStd("command `%s` not found.\n", s[0])
			} else {
				printStd("%s: %s\n", s[0], handler.HelpText)
			}
			return nil
		},
	}
	return c
}

func printStd(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format, args...)
}

func (c CommandBundle) PrintHelp() {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	printStd("Support commands: [%s]\n", strings.Join(keys, " | "))
}

func (c CommandBundle) Run(args []string) int {
	handler, ok := c[args[0]]
	if !ok {
		c.PrintHelp()
		return 1
	}
	args = args[1:]
	if handler.FlagSet != nil {
		if err := handler.FlagSet.Parse(args); err != nil {
			printStd("error: failed to parse flag: %v\n", err)
			return 2
		}
		args = handler.FlagSet.Args()
	}
	num := len(args)
	if handler.Argument.Num != num {
		printStd("error: invalid argument number\n")
		return 2
	}
	if err := handler.Do(args); err != nil {
		printStd("error: %v\n", err)
		return 3
	}
	return 0
}
