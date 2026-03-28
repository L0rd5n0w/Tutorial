package main

import (
	"embed"
	"fmt"
	"os"
	"strings"
	"io/fs"
)

/*//go:embed passwords.txt
var passwords string

func main() {
	pwds := strings.Split(passwords, "\n")
	if len(os.Args) > 1 {
		for _, v := range pwds {
			if v == os.Args[1] {
				fmt.Println("true")
				os.Exit(1)
			}
		}
		fmt.Println("false")
	}
}*/

//go:embed help
var helpInfo embed.FS

func main() {
	if len(os.Args) == 1 {
		printHelpFiles()
		os.Exit(0)
	}
	data, err := helpInfo.ReadFile("help/" + os.Args[1])
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(string(data))
}

func printHelpFiles() {
	fmt.Println("contents:")
	fs.WalkDir(helpInfo, "help",
		func(path string, d fs.DirEntry, err error) error {
			if !d.IsDir() {
				_, fileName, _ := strings.Cut(path, "/")
				fmt.Println(fileName)
			}
			return nil
		})
}