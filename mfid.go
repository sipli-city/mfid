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
	magicIdx    int
	hasChildren bool
	parent      int
	ancestors   []Identity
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
		for mgc, tm := range sig.TreeMagic {
			m.test(sig.MIME, label(sig), tm.TreeMatches, mgc, sig.MaxLen, 0, depth, tm.Priority, mime, typ, executable)
		}
	}
}

func (m *Matcher) test(mime string, label string, tm []TreeMatch, mgc int, maxLen int, parent_id int, depth int, priority int, file_mime string, typ Typ, executable Exe) {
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
					if executable > UnspecifiedExe && t.Exe > UnspecifiedExe {
						if executable != t.Exe {
							break
						}
					}
					// we have a match
					match := Match{MIME: mime, Label: label, Node: m.idBuffer[iter], priority: priority, id: id, magicIdx: mgc, hasChildren: len(t.TreeMatches) > 0, parent: parent_id}
					if len(t.Paths) < maxLen {
						num := maxLen - len(t.Paths)
						ancestors := make([]Identity, 0, num)
						for range num {
							iter--
							if iter >= 0 {
								ancestors = append(ancestors, m.idBuffer[iter])
							}
						}
						match.ancestors = ancestors
					}
					if t.NonEmpty {
						m.pending = append(m.pending, match)
					} else {
						m.matches = append(m.matches, match)
					}
				}
			}
		}
		if len(t.TreeMatches) > 0 {
			m.test(mime, label, t.TreeMatches, mgc, maxLen, id, depth, priority, file_mime, typ, executable)
		}
	}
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
	sifted := sift(m.matches)
	return reduceOverlap(sifted)
}

func sift(m []Match) []Match {
	nodeMap := make([][]Match, 0, len(m))
	for _, v := range m {
		insIdx := -1
		for idx := range nodeMap {
			if v.Node.Equals(nodeMap[idx][0].Node) {
				insIdx = idx
				break
			}
		}
		if insIdx > -1 {
			nodeMap[insIdx] = append(nodeMap[insIdx], v)
		} else {
			nodeMap = append(nodeMap, []Match{v})
		}
	}
	ret := make([]Match, 0, len(m))
	for _, v := range nodeMap {
		winnowed := winnow(v)
		for _, vv := range winnowed {
			ret = append(ret, vv)
		}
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

type key struct {
	mime   string
	mgcIdx int
}

func splitMIMES(m []Match) [][]Match {
	mimeMap := make(map[key][]Match)
	for _, v := range m {
		mimeMap[key{v.MIME, v.magicIdx}] = append(mimeMap[key{v.MIME, v.magicIdx}], v)
	}
	ret := make([][]Match, 0, len(mimeMap))
	for _, v := range mimeMap {
		ret = append(ret, v)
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
			// get the shortest ancestors
			ancestors := mm[0].ancestors
			for _, mmm := range mm {
				if len(mmm.ancestors) < len(ancestors) {
					ancestors = mmm.ancestors
				}
			}
			mm[0].ancestors = ancestors
			ret = append(ret, mm[0])
		}
	}
	return ret
}

func reduceOverlap(m []Match) []Match {
	overlap := make(map[string][]Identity)
	for _, mm := range m {
		overlap[mm.MIME] = append(overlap[mm.MIME], mm.Node)
	}
	ret := make([]Match, 0, len(m))
	for _, mm := range m {
		var ancestorMatch bool
		oNodes := overlap[mm.MIME]
	outer:
		for _, ancestor := range mm.ancestors {
			for _, on := range oNodes {
				if ancestor.Equals(on) {
					ancestorMatch = true
					break outer
				}
			}
		}
		if !ancestorMatch {
			ret = append(ret, mm)
		}
	}
	return ret
}
