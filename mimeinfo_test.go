package mfid

import (
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	mi := &MIMEInfo{}
	err := mi.From(filepath.Join("signatures", "freedesktop.org.xml"))
	if err != nil {
		t.Fatal("couldn't parse xml")
	}
	if len(mi.MIMETypes) < 10 {
		t.Fatalf("expecting at least 10 mimetypes, got %d\n", len(mi.MIMETypes))
	}
}
