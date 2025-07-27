package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func findDuplicate(inputJSON string, remove bool) error {
	f, err := os.Open(inputJSON)
	if err != nil {
		return err
	}
	defer f.Close()

	decoder := json.NewDecoder(f)

	duplicateMap := make(map[[128]byte][]*fileMetadata)

	for decoder.More() {
		tmp := &fileMetadata{}
		err = decoder.Decode(tmp)
		if err != nil {
			return err
		}
		if strings.Contains(tmp.Path, "@") {
			continue
		}
		if len(duplicateMap[tmp.Hash]) > 0 {
			if duplicateMap[tmp.Hash][0].Size != tmp.Size {
				return errHashCollision
			}
		}
		duplicateMap[tmp.Hash] = append(duplicateMap[tmp.Hash], tmp)
	}
	dupCount := 0
	rmCount := 0
	for _, v := range duplicateMap {
		if len(v) > 1 {
			fmt.Printf("Found %d files with the same hash:\n", len(v))
			for _, p := range v {
				fmt.Printf("- %s\n", p.Path)
			}
			for i, p := range v {
				if i != len(v)-1 {
					if remove {
						if err := os.Remove(p.Path); err != nil {
							return err
						}
						fmt.Printf("Removed %s\n", p.Path)
						rmCount++
					} else {
						fmt.Printf("Suggest removing %s\n", p.Path)
					}
				}
			}
			fmt.Println()
			dupCount += len(v) - 1
		}
	}
	if dupCount == 0 {
		fmt.Printf("No duplicate files found.\n")
	} else {
		fmt.Printf("Found %d duplicate files, %d files removed.\n", dupCount, rmCount)
	}
	return nil
}
