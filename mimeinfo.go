package mfid

//go:generate go run gen.go

import (
	"encoding/xml"
	"os"
	"strings"

	"github.com/sipli-city/mfid/internal/mapping"
)

type MIMEInfo struct {
	MIMEs []mapping.MIMEType
}

func (m *MIMEInfo) From(path string) error {
	buf, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	mi := &mapping.MIMEInfo{}
	err = xml.Unmarshal(buf, mi)
	if err != nil {
		return err
	}
	mimes := make([]mapping.MIMEType, 0, 20)
	for _, v := range mi.MIMETypes {
		if len(v.TreeMagic) == 0 {
			continue
		}
		sups := make([]string, len(v.SuperiorClassEls))
		for i, vv := range v.SuperiorClassEls {
			sups[i] = vv.SubClassOf
		}
		aliases := make([]string, len(v.AliasEls))
		for i, vv := range v.AliasEls {
			aliases[i] = vv.Alias
		}
		v.SuperiorClasses = sups
		v.Aliases = aliases
		for i := range v.TreeMagic {
			if v.TreeMagic[i].Priority == 0 {
				v.TreeMagic[i].Priority = 50
			}
			splitPaths(&(v.TreeMagic[i].TreeMatches))
			v.MaxLen = longestPath(v.MaxLen, v.TreeMagic[i].TreeMatches)
		}
		mimes = append(mimes, v)
	}
	m.MIMEs = mimes
	return nil
}

func longestPath(i int, tm []mapping.TreeMatch) int {
	longest := i
	for _, t := range tm {
		if len(t.Paths) > longest {
			longest = len(t.Paths)
		}
		longest = longestPath(longest, t.TreeMatches)
	}
	return longest
}

func splitPaths(tm *[]mapping.TreeMatch) {
	for i := range *tm {
		(*tm)[i].Paths = strings.Split((*tm)[i].Path, "/")
		if len((*tm)[i].TreeMatches) > 0 {
			splitPaths(&(*tm)[i].TreeMatches)
		}
	}
}
