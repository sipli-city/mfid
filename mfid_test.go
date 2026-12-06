package mfid

import (
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	matcher := New()
	fileSystem := os.DirFS("testdata")

	_ = fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		depth := len(strings.Split(path, "/")) - 1
		matcher.Step(depth, StrIdentity(path), d.Name(), "", UnspecifiedType, UnspecifiedExe)
		return nil
	})
	if len(matcher.Matches) != 50 {
		t.Fatalf("Expected some matches, got %v", matcher.Matches)
	}
}
