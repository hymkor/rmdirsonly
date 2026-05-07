package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func rmdirsonly(arg string) bool {
	dirEntries, err := os.ReadDir(arg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: os.ReadDir: %s\n", arg, err.Error())
		return false
	}
	allEmpty := true
	for _, dirEntry1 := range dirEntries {
		if !dirEntry1.IsDir() {
			allEmpty = false
			continue
		}
		name := dirEntry1.Name()
		if name == "." || name == ".." {
			continue
		}
		fullPath := filepath.Join(arg, name)
		isEmpty := rmdirsonly(fullPath)
		if !isEmpty {
			allEmpty = false
		}
	}
	if allEmpty {
		os.Chmod(arg, 0777)
		try := 0
		for {
			err := os.Remove(arg)
			if err == nil {
				break
			}
			fmt.Fprintf(os.Stderr, "%s: os.Remove: %s\n", arg, err.Error())
			if try++; try >= 3 {
				return false
			}
			fmt.Fprintln(os.Stderr, "retry after 1 second...")
			time.Sleep(time.Second)
		}
		fmt.Printf("rmdir \"%s\"\n", arg)
	}
	return allEmpty
}

func main() {
	for _, arg1 := range os.Args[1:] {
		files, err := filepath.Glob(arg1)
		if err != nil || len(files) <= 0 {
			rmdirsonly(arg1)
		} else {
			for _, fn := range files {
				rmdirsonly(fn)
			}
		}
	}
}
