package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/sipli-city/mfid"
)

func getTypeExe(d fs.DirEntry) (mfid.Typ, mfid.Exe) {
	mode := d.Type()
	info, err := d.Info()
	e := mfid.NonExecutable
	if err == nil {
		if info.Mode()&0111 != 0 {
			e = mfid.Executable
		}
	}
	switch {
	case mode&fs.ModeSymlink != 0:
		return mfid.Link, mfid.UnspecifiedExe
	case d.IsDir():
		return mfid.Directory, mfid.NonExecutable
	case mode.IsRegular():
		return mfid.File, e
	default:
		return mfid.UnspecifiedType, mfid.UnspecifiedExe
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a directory to scan")
		os.Exit(1)
	}

	matcher := mfid.New()

	err := filepath.WalkDir(os.Args[1], func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Println(err)
			return nil
		}
		depth := len(strings.Split(filepath.ToSlash(path), "/")) - 1
		typ, exe := getTypeExe(d)
		matcher.Step(depth, mfid.StrIdentity(path), d.Name(), "", typ, exe)
		return nil
	})
	if err != nil {
		fmt.Printf("ERROR: %v\n", err)
	}
	res := matcher.Matches()
	for _, m := range res {
		fmt.Println("---")
		fmt.Printf("path:  %v\n", m.Node.String())
		fmt.Printf("mime:  %v\n", m.MIME)
		fmt.Printf("label: %v\n", m.Label)
	}
}
