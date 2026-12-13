package mfid

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
)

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
	const xml string = `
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
	matcher := New()
	mi := &MIMEInfo{}
	if err := mi.From([]byte(xml)); err != nil {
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

func TestExecutable(t *testing.T) {
	m := New()
	m.Step(0, StrIdentity("root"), "root", "", Directory, NonExecutable)
	m.Step(1, StrIdentity("root/autorun.sh"), "autorun.sh", "", File, Executable)
	if len(m.Matches()) != 1 {
		t.Fatalf("expected x-content/unix-software for executable autorun.sh, got %v", m.Matches())
	}
}

func TestInterleavedNodes(t *testing.T) {
	m := New()
	m.Step(0, StrIdentity("root"), "root", "", Directory, NonExecutable)
	m.Step(1, StrIdentity("root/bagit.txt"), "bagit.txt", "", File, NonExecutable)
	m.Step(1, StrIdentity("root/car"), "car", "", Directory, NonExecutable)
	m.Step(2, StrIdentity("root/car/DCIM"), "DCIM", "", Directory, NonExecutable)
	m.Step(3, StrIdentity("root/car/DCIM/img.jpg"), "img.jpg", "", File, NonExecutable)
	m.Step(1, StrIdentity("root/data"), "data", "", Directory, NonExecutable)
	m.Step(2, StrIdentity("root/data/payload.txt"), "payload.txt", "", File, NonExecutable)
	if len(m.Matches()) != 2 {
		t.Fatalf("expected 2 matches (bagit on root, image-dcf on root/car), got %v", m.Matches())
	}
}

func TestInterleavedMIMEs(t *testing.T) {
	m := New()
	m.Step(0, StrIdentity("root"), "root", "", Directory, NonExecutable)
	m.Step(1, StrIdentity("root/bagit.txt"), "bagit.txt", "", File, NonExecutable)
	m.Step(1, StrIdentity("root/bdav"), "bdav", "", Directory, NonExecutable)
	m.Step(2, StrIdentity("root/bdav/stream"), "stream", "", File, NonExecutable)
	m.Step(1, StrIdentity("root/data"), "data", "", Directory, NonExecutable)
	m.Step(2, StrIdentity("root/data/payload.txt"), "payload.txt", "", File, NonExecutable)
	if len(m.Matches()) != 2 {
		t.Fatalf("expected 2 matches (bagit and video-bluray on root), got %v", m.Matches())
	}
}

func TestSiblingBranch(t *testing.T) {
	const xml = `<?xml version="1.0" encoding="UTF-8"?>
    <mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
      <mime-type type="x-content/test">
        <treemagic>
          <treematch path="Apple" type="directory">
            <treematch path="Orange" type="directory" />
          </treematch>
          <treematch path="Apple" type="directory">
            <treematch path="Peach" type="directory" />
          </treematch>
        </treemagic>
      </mime-type>
    </mime-info>`
	mi := &MIMEInfo{}
	if err := mi.From([]byte(xml)); err != nil {
		t.Fatal(err)
	}
	old := GeneratedSignatures
	defer func() { GeneratedSignatures = old }()
	GeneratedSignatures = mi.MIMETypes
	m := New()
	m.Step(0, StrIdentity("root"), "root", "", Directory, NonExecutable)
	m.Step(1, StrIdentity("root/Apple"), "Apple", "", Directory, NonExecutable)
	m.Step(1, StrIdentity("root/Peach"), "Peach", "", Directory, NonExecutable)
	if len(m.Matches()) != 1 {
		t.Fatalf("expected 1 match, got %v", m.Matches())
	}
}

func TestMultipleTreeMagic(t *testing.T) {
	const xml = `<?xml version="1.0" encoding="UTF-8"?>
    <mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
      <mime-type type="x-content/false-positive">
        <treemagic priority="80">
          <treematch path="a" type="directory">
            <treematch path="never_exists" type="file" />
          </treematch>
        </treemagic>
        <treemagic priority="20">
          <treematch path="also_missing" type="directory">
            <treematch path="b" type="file" />
          </treematch>
        </treemagic>
      </mime-type>
    </mime-info>`
	mi := &MIMEInfo{}
	if err := mi.From([]byte(xml)); err != nil {
		t.Fatal(err)
	}
	old := GeneratedSignatures
	defer func() { GeneratedSignatures = old }()
	GeneratedSignatures = mi.MIMETypes

	m := New()
	m.Step(0, StrIdentity("root"), "root", "", Directory, NonExecutable)
	m.Step(1, StrIdentity("root/a"), "a", "", Directory, NonExecutable)
	m.Step(1, StrIdentity("root/b"), "b", "", File, NonExecutable)
	if len(m.Matches()) != 0 {
		t.Fatalf("expected 0 false-positive matches, got %v", m.Matches())
	}
}
