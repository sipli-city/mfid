package mfid

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
)

const testSigs string = `
<?xml version="1.0" encoding="UTF-8"?>
<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
	<mime-type type="x-content/test">
		<comment>Test</comment>
		<treemagic>
			<treematch path="Apple" type="directory">
				<treematch path="Peach" type="directory" />
			</treematch>
			<treematch path="Apple" type="directory">
				<treematch path="Apple/Apricot" type="directory">
					<treematch path="Orange" type="directory" />
				</treematch>
				<treematch path="Peach" type="directory">
					<treematch path="Orange" type="directory" />
				</treematch>
			</treematch>
		</treemagic>
	</mime-type>
</mime-info>
`

func TestMatch(t *testing.T) {
	matcher := New()
	fileSystem := os.DirFS("test")

	_ = fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		depth := len(strings.Split(path, "/")) - 1
		fmt.Println(depth)
		fmt.Println(path)
		matcher.Step(depth, StrIdentity(path), d.Name(), "", UnspecifiedType, UnspecifiedExe)
		return nil
	})
	if len(matcher.Matches()) != 1 {
		t.Fatalf("Expected one match, got %v", matcher.Matches())
	}
}

func TestComplex(t *testing.T) {
	matcher := New()
	mi := &MIMEInfo{}
	if err := mi.From([]byte(testSigs)); err != nil {
		t.Fatal(err)
	}
	oldSigs := GeneratedSignatures
	defer func() { GeneratedSignatures = oldSigs }()
	GeneratedSignatures = mi.MIMETypes

	fileSystem := os.DirFS("test")

	_ = fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		depth := len(strings.Split(path, "/")) - 1
		matcher.Step(depth, StrIdentity(path), d.Name(), "", UnspecifiedType, UnspecifiedExe)
		return nil
	})
	if len(matcher.Matches()) != 1 {
		t.Fatalf("Expected one match, got %v", matcher.Matches())
	}
}
