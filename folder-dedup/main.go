package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

var errHashCollision = errors.New("hash collision detected")

type fileMetadata struct {
	Path string
	Size int64
	Hash [128]byte
}

func main() {
	c := NewCLI()
	c["scan"] = &CommandHandler{
		Argument: ArgSpec{Num: 2},
		HelpText: "Find duplicate files and write metadata to a JSON file.",
		Do: func(s []string) error {
			err := scanFolder(s[0], s[1])
			retry := 0
			for err != nil && errors.Is(err, errHashCollision) {
				retry++
				if retry > 3 {
					return err
				}
				fmt.Fprintf(os.Stderr, "retryable err: %v, restarting ...\n", err)
				err = scanFolder(s[0], s[1])
			}
			return err
		},
	}
	findSet := flag.NewFlagSet("find", flag.ExitOnError)
	findRemove := findSet.Bool("remove", false, "Remove duplicate files")
	c["find"] = &CommandHandler{
		Argument: ArgSpec{Num: 1},
		HelpText: "Find duplicate files in a JSON file.",
		Do: func(s []string) error {
			return findDuplicate(s[0], *findRemove)
		},
		FlagSet: findSet,
	}
	if len(os.Args) == 1 {
		c.PrintHelp()
		return
	}
	c.Run(os.Args[1:])
}
