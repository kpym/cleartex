// small program to remove all temporary (la)tex files
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hymkor/trash-go"
)

var temp_files []string = []string{
	"*.aaa",
	"*.aab",
	"*.aux",
	"*.bak",
	"*.blg",
	"*.glo",
	"*.gls",
	"*.idx",
	"*.ilg",
	"*.ind",
	"*.lof",
	"*.log",
	"*.lot",
	"*.out",
	"*.synctex*",
	"*.tmp",
	"*.toc",
	"*.nav",
	"*.snm",
	"*.ptc",
	"*.xdv",
	"*.vrb",
}

func remove(f string) error {
	if *dryrun {
		return nil
	}
	if *recycle {
		return trash.Throw(f)
	}
	return os.Remove(f)
}

func nonRecursiveClean() int {
	count := 0
	for _, file := range temp_files {
		files, err := filepath.Glob(file)
		if err != nil {
			fmt.Println("Error: ", err)
			return 0
		}
		for _, f := range files {
			fmt.Println("Removing: ", f)
			err := remove(f)
			if err != nil {
				fmt.Println("Error: ", err)
			}
			count++
		}
	}
	return count
}

func recursiveClean() int {
	count := 0
	root := "."
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			// avoid hidden directories
			if len(info.Name()) > 1 && info.Name()[0] == '.' {
				return filepath.SkipDir
			}
		} else {
			for _, pattern := range temp_files {
				matched, err := filepath.Match(pattern, filepath.Base(path))
				if err != nil {
					return err
				}
				if matched {
					fmt.Println("Removing: ", path)
					err := remove(path)
					if err != nil {
						fmt.Println("Error: ", err)
					}
					count++
				}
			}
		}
		return nil
	})
	if err != nil {
		fmt.Println("Error: ", err)
		return count
	}
	return count
}

var (
	recursive = flag.Bool("r", false, "Remove files recursively")
	dryrun    = flag.Bool("d", false, "Dry run")
	recycle   = flag.Bool("m", false, "Move files to recycle bin")
)

func main() {
	var count int
	t := time.Now()
	flag.Parse()
	if *recursive {
		fmt.Println("Removing files recursively")
		count = recursiveClean()
	} else {
		fmt.Println("Removing files from current directory")
		count = nonRecursiveClean()
	}

	if count > 0 {
		fmt.Println(count, "files removed in", time.Now().Sub(t))
	} else {
		fmt.Println("No files removed.")
	}
}
