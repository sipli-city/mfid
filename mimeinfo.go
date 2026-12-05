package mfid

//go:generate go run gen.go

import (
	"encoding/xml"
	"os"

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
		mimes = append(mimes, v)
	}

	m.MIMEs = mimes
	return nil
}
