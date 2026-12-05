//go:build ignore

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"text/template"

	"github.com/sipli-city/mfid"
)

const mimeinfoTemplate = `// Generated code; DO NOT EDIT.

package mfid

import "github.com/sipli-city/mfid/internal/mapping"


var TreeSignatures = []mapping.MIMEType{
{{- range . }}
	{
		MIME: "{{.MIME}}",
		TreeMagic: []mapping.TreeMagic{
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
	},
{{- end}}
}
{{- define "treematches" -}}
[]mapping.TreeMatch{
  {{- range . -}}
  {
 	Path: "{{ .Path }}",
  },
  {{- end -}}
 }
{{- end -}}
`

// {{- define "treematches" -}}
// []mapping.TreeMatch{
// 	{{- range . -}}
// 	{
// 	Path: "{{ .Path }}"",
// 	{{- if .Type -}}
// 	Type: "{{ .Type }}",
// 	{{ - end -}}
// 	MatchCase: {{ .MatchCase }},
// 	Executable: {{ .Executable }},
// 	NonEmpty: {{ .NonEmpty }},
// 	{{- if .MIME -}}
// 	MIME: "hello",
// 	{{- end -}}
// 	{{- if .TreeMatches -}}
// 	TreeMatches: {{ template "treematches" .TreeMatches}}
// 	{{ - end -}}
// 	},
// 	{{- end -}}
// }
// {{- end -}}

func main() {
	mi := &mfid.MIMEInfo{}
	err := mi.From(filepath.Join("data", "freedesktop.org.xml"))
	if err != nil {
		panic(err)
	}

	// Execute the template
	tmpl := template.Must(template.New("mimes").Parse(mimeinfoTemplate))
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, mi.MIMEs); err != nil {
		panic(err)
	}

	// formatted, err := format.Source(buf.Bytes())
	// if err != nil {
	// 	panic(err)
	// }

	// Write to the target file
	if err := os.WriteFile("mimeinfo_gen.go", buf.Bytes(), 0644); err != nil {
		panic(err)
	}
}
