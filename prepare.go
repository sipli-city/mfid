//go:build ignore

package main

import (
	"bytes"
	"go/format"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"text/template"

	"github.com/sipli-city/mfid"
)

const mimeinfoTemplate = `// Generated code; DO NOT EDIT.

package mfid

var GeneratedSignatures = []MIMEType{
{{- range . }}
	{
		MIME: "{{.MIME}}",
		TreeMagic: []TreeMagic{
		{{- range .TreeMagic }}
		{
			TreeMatches: {{ template "treematches" .TreeMatches}},
			{{- if .Priority}}
			Priority: {{ .Priority }},
			{{- end }}
		},
		{{- end }}
		},
		{{- if .Aliases }}
		Aliases: []string{ {{- range .Aliases }}"{{ . }}",{{- end }} },
		{{- end }}
		{{- if .SuperiorClasses}}
		SuperiorClasses: []string{ {{- range .SuperiorClasses }}"{{ . }}",{{- end }} },
		{{- end }}
		{{- if .Comments}}
		Comments: []string{ {{- range .Comments }}"{{ . }}",{{- end }} },
		{{- end }}
		{{- if .Acronyms}}
		Acronyms: []string{ {{- range .Acronyms }}"{{ . }}",{{- end }} },
		{{- end }}
		MaxLen: {{ .MaxLen }},
	},
{{- end}}
}
{{- define "treematches" -}}
[]TreeMatch{
  {{- range . -}}
  {
 	Paths: []string{ {{- range .Paths }}"{{ . }}",{{- end }} },
	Typ: {{ .Typ }},
	MatchCase: {{ .MatchCase }},
	Exe: {{ .Exe }},
	NonEmpty: {{ .NonEmpty }},
	{{- if .MIME -}}
	MIME: "{{ .MIME }}",
	{{- end -}}
	{{- if .TreeMatches -}}
	TreeMatches: {{ template "treematches" .TreeMatches}},
	{{- end -}}
  },
  {{- end -}}
 }
{{- end -}}
`

func main() {
	var mimeTypes []mfid.MIMEType
	// walk the signatures folder
	// attempt extract sigs from any .xml files
	fileSystem := os.DirFS("signatures")
	err := fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch filepath.Ext(path) {
		case ".xml", ".XML":
			mi := &mfid.MIMEInfo{}
			f, err := fileSystem.Open(path)
			if err != nil {
				return err
			}
			buf, err := io.ReadAll(f)
			if err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
			if err := mi.From(buf); err != nil {
				return err
			}
			mimeTypes = append(mimeTypes, mi.MIMETypes...)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	tmpl := template.Must(template.New("mimes").Parse(mimeinfoTemplate))
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, mimeTypes); err != nil {
		panic(err)
	}
	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("mimeinfo_gen.go", formatted, 0644); err != nil {
		panic(err)
	}
}
