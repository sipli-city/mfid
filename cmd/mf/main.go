package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/sipli-city/mfid"
)

func getTypeExe(d fs.DirEntry) (mfid.Typ, mfid.Exe) {
	mode := d.Type()
	e := mfid.NonExecutable
	if mode.IsRegular() {
		if info, err := d.Info(); err == nil && info.Mode()&0111 != 0 {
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

func walkDir(m *mfid.Matcher, dir string, depth int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, d := range entries {
		p := filepath.Join(dir, d.Name())
		typ, exe := getTypeExe(d)
		m.Step(depth, mfid.StrIdentity(p), d.Name(), "", typ, exe)
		if d.IsDir() {
			if err := walkDir(m, p, depth+1); err != nil {
				log.Println(err)
			}
		}
	}
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a directory to scan")
		os.Exit(1)
	}
	root := filepath.Clean(os.Args[1])
	info, err := os.Stat(root)
	if err != nil {
		log.Fatal(err)
	}
	if !info.IsDir() {
		log.Fatalf("%s is not a directory", root)
	}
	matcher := mfid.New()
	matcher.Step(0, mfid.StrIdentity(root), info.Name(), "", mfid.Directory, mfid.NonExecutable)
	if err := walkDir(matcher, root, 1); err != nil {
		log.Println(err)
	}
	res := matcher.Matches()
	for _, m := range res {
		fmt.Println("---")
		fmt.Printf("path:  %v\n", m.Node.String())
		fmt.Printf("mime:  %v\n", m.MIME)
		fmt.Printf("label: %v\n", m.Label)
	}
}
