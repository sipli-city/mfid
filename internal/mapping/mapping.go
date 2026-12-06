package mapping

import (
	"encoding/xml"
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
	Aliases          []string `xml:-`
	SuperiorClassEls []struct {
		SubClassOf string `xml:"type,attr"`
	} `xml:"sub-class-of"`
	SuperiorClasses []string `xml:-`
	Comments        []string `xml:"comment"`
	Acronyms        []string `xml:"acronym"`
	MaxLen          int      `xml:-`
}

type TreeMagic struct {
	TreeMatches []TreeMatch `xml:"treematch"`
	Priority    int         `xml:"priority,attr"`
}

type TreeMatch struct {
	Path        string      `xml:"path,attr"`
	Paths       []string    `xml:-`
	Type        string      `xml:"type,attr"` // file, directory, link
	MatchCase   bool        `xml:"match-case,attr"`
	Executable  bool        `xml:"executable,attr"`
	NonEmpty    bool        `xml:"non-empty,attr"`
	MIME        string      `xml:"mimetype,attr"`
	TreeMatches []TreeMatch `xml:"treematch"`
}
