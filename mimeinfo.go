package mfid

//go:generate go run prepare.go

import (
	"encoding/xml"
	"slices"
	"strings"
)

type MIMEInfo struct {
	XMLName   xml.Name   `xml:"mime-info"`
	MIMETypes []MIMEType `xml:"mime-type"`
}

type MIMEType struct {
	MIME      string      `xml:"type,attr"`
	TreeMagic []TreeMagic `xml:"treemagic"`
	AliasEls  []struct {
		Alias string `xml:"type,attr"`
	} `xml:"alias"`
	Aliases          []string
	SuperiorClassEls []struct {
		SubClassOf string `xml:"type,attr"`
	} `xml:"sub-class-of"`
	SuperiorClasses []string
	Comments        []string `xml:"comment"`
	Acronyms        []string `xml:"acronym"`
}

type TreeMagic struct {
	TreeMatches []TreeMatch `xml:"treematch"`
	Priority    int         `xml:"priority,attr"`
}

type TreeMatch struct {
	Path        string `xml:"path,attr"`
	Paths       []string
	Type        string `xml:"type,attr"` // file, directory, link
	Typ         Typ
	MatchCase   bool        `xml:"match-case,attr"`
	Executable  bool        `xml:"executable,attr"`
	NonEmpty    bool        `xml:"non-empty,attr"`
	MIME        string      `xml:"mimetype,attr"`
	TreeMatches []TreeMatch `xml:"treematch"`
}

func (m *MIMEInfo) From(buf []byte) error {
	mi := &MIMEInfo{}
	err := xml.Unmarshal(buf, mi)
	if err != nil {
		return err
	}
	mimes := make([]MIMEType, 0, 20)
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
			processTreeMatches(&(v.TreeMagic[i].TreeMatches))
			recursiveSort(v.TreeMagic[i].TreeMatches)
		}
		mimes = append(mimes, v)
	}
	m.MIMETypes = mimes
	return nil
}

func recursiveSort(tm []TreeMatch) {
	slices.SortFunc(tm, func(a, b TreeMatch) int {
		if len(a.Paths) == len(b.Paths) {
			return 0
		}
		if len(a.Paths) < len(b.Paths) {
			return 1
		}
		return -1
	})
	for _, vv := range tm {
		recursiveSort(vv.TreeMatches)
	}
}

func processTreeMatches(tm *[]TreeMatch) {
	for i := range *tm {
		if (*tm)[i].Type != "" {
			switch (*tm)[i].Type {
			case "file":
				(*tm)[i].Typ = File
			case "directory":
				(*tm)[i].Typ = Directory
			case "link":
				(*tm)[i].Typ = Link
			}
		}
		(*tm)[i].Paths = strings.Split((*tm)[i].Path, "/")
		if len((*tm)[i].TreeMatches) > 0 {
			processTreeMatches(&(*tm)[i].TreeMatches)
		}
	}
}

func label(mt MIMEType) string {
	if len(mt.Comments) < 1 {
		return ""
	}
	return mt.Comments[0]
}
