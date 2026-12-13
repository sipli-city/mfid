package mfid

import (
	"slices"
	"strings"
)

type Identity interface {
	String() string
	Equals(Identity) bool
}

type StrIdentity string

func (s StrIdentity) String() string { return string(s) }

func (s StrIdentity) Equals(id Identity) bool {
	ss, ok := id.(StrIdentity)
	if !ok {
		return false
	}
	return s == ss
}

type Match struct {
	MIME        string
	Label       string
	Node        Identity
	priority    int
	id          int
	hasChildren bool
	parent      int
}

type Matcher struct {
	prevDepth  int
	idBuffer   []Identity
	pathBuffer []string
	pending    []Match
	matches    []Match
}

func New() *Matcher {
	return &Matcher{
		prevDepth:  -1,
		idBuffer:   make([]Identity, 0, 5),
		pathBuffer: make([]string, 0, 5),
	}
}

type Typ byte

const (
	UnspecifiedType Typ = iota
	File
	Directory
	Link
)

type Exe byte

const (
	UnspecifiedExe Exe = iota
	Executable
	NonExecutable
)

func strMatch(a, b string, cas bool) bool {
	if !cas {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func (m *Matcher) Step(depth int, id Identity, name string, mime string, typ Typ, executable Exe) {
	if depth < 0 || depth > m.prevDepth+1 { // depth must be positive & must be in increments of one
		return
	}
	if len(m.pending) > 0 {
		if depth > m.prevDepth {
			m.matches = append(m.matches, m.pending...)
		}
		m.pending = nil
	}
	m.prevDepth = depth
	if len(m.idBuffer) <= depth {
		m.idBuffer = append(m.idBuffer, id)
		m.pathBuffer = append(m.pathBuffer, name)
	} else {
		m.idBuffer[depth] = id
		m.pathBuffer[depth] = name
	}
	for _, sig := range GeneratedSignatures {
		for _, tm := range sig.TreeMagic {
			m.test(sig.MIME, label(sig), tm.TreeMatches, 0, depth, tm.Priority, mime, typ, executable)
		}
	}
}

func (m *Matcher) test(mime string, label string, tm []TreeMatch, parent_id int, depth int, priority int, file_mime string, typ Typ, executable Exe) (bool, int) {
	var match bool
	id := parent_id
	for _, t := range tm {
		id++
		if len(t.Paths) <= depth {
			iter := depth
			for idx, v := range slices.Backward(t.Paths) {
				if !strMatch(v, m.pathBuffer[iter], t.MatchCase) {
					break
				}
				iter--
				if idx == 0 {
					if typ > UnspecifiedType && t.Typ > UnspecifiedType && typ != t.Typ {
						break
					}
					if file_mime != "" && t.MIME != "" && file_mime != t.MIME {
						break
					}
					if executable > UnspecifiedExe && (executable == Executable) != t.Executable {
						break
					}
					if t.NonEmpty {
						m.pending = append(m.pending, Match{MIME: mime, Label: label, Node: m.idBuffer[iter], priority: priority, id: id, hasChildren: len(t.TreeMatches) > 0, parent: parent_id})
					} else {
						m.matches = append(m.matches, Match{MIME: mime, Label: label, Node: m.idBuffer[iter], priority: priority, id: id, hasChildren: len(t.TreeMatches) > 0, parent: parent_id})
					}
					return true, id
				}
			}
		}
		if len(t.TreeMatches) > 0 {
			match, id = m.test(mime, label, t.TreeMatches, id, depth, priority, file_mime, typ, executable)
			if match {
				return true, id
			}
		}
	}
	return false, id
}

func (m *Matcher) Matches() []Match {
	if len(m.matches) == 0 {
		return nil
	}
	if len(m.matches) == 1 {
		if m.matches[0].hasChildren || m.matches[0].parent > 0 {
			return nil
		}
		return m.matches
	}
	ret := make([]Match, 0, len(m.matches))
	node := m.matches[0].Node
	var sidx int
	eidx := 1
	for _, v := range m.matches[1:] {
		if !node.Equals(v.Node) {
			ret = append(ret, winnow(m.matches[sidx:eidx])...)
			sidx = eidx
			node = v.Node
		}
		eidx++
	}
	if eidx > sidx {
		ret = append(ret, winnow(m.matches[sidx:eidx])...)
	}
	return ret
}

func winnow(m []Match) []Match {
	if len(m) == 1 {
		if m[0].hasChildren || m[0].parent > 0 {
			return nil
		}
		return m
	}
	mms := splitMIMES(m)
	for i, mm := range mms {
		if !testChain(mm) {
			mms[i] = nil
		}
	}
	return prioritiseMIMES(mms)
}

func splitMIMES(m []Match) [][]Match {
	var mime string
	var ret [][]Match
	for _, v := range m {
		if v.MIME != mime {
			ret = append(ret, make([]Match, 0, len(m)))
			mime = v.MIME
		}
		ret[len(ret)-1] = append(ret[len(ret)-1], v)
	}
	return ret
}

func testChain(m []Match) bool {
	ids := make(map[int]int)
	for _, mm := range m {
		ids[mm.id] = mm.parent
		if mm.parent == 0 {
			if !mm.hasChildren {
				return true
			}
			ids[mm.id] = -1 // use -1 as beginning b/c 0 is the default value
		}
	}
	for _, mm := range m {
		if !mm.hasChildren {
			counter := len(ids)
			p := mm.parent
			for {
				if p < 0 { // we've got a terminus (node without children) and we've reached a beginning (node with parent -1)
					return true
				}
				p = ids[p]
				if counter == 0 {
					break
				}
				counter--
			}
		}
	}
	return false
}

func prioritiseMIMES(m [][]Match) []Match {
	var priority int
	for _, mm := range m {
		if len(mm) > 0 {
			if mm[0].priority > priority {
				priority = mm[0].priority
			}
		}
	}
	var ret []Match
	for _, mm := range m {
		if len(mm) > 0 && mm[0].priority == priority {
			ret = append(ret, mm[0])
		}
	}
	return ret
}
