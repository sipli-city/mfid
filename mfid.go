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
	Node        Identity
	priority    int
	hasChildren bool
	parent      int
}

type Matcher struct {
	prevDepth  int
	idBuffer   []Identity
	pathBuffer []string
	pending    []Match
	Matches    []Match
}

func New() *Matcher {
	return &Matcher{
		idBuffer:   make([]Identity, 0, 5),
		pathBuffer: make([]string, 0, 5),
	}
}

type typ byte

const (
	UnspecifiedType typ = iota
	File
	Directory
	Link
)

type exe byte

const (
	UnspecifiedExe exe = iota
	Executable
	NonExecutable
)

func strMatch(a, b string, cas bool) bool {
	if !cas {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func (m *Matcher) Step(depth int, id Identity, name string, mime string, typ typ, executable exe) {
	if len(m.pending) > 0 {
		if depth > m.prevDepth {
			m.Matches = append(m.Matches, m.pending...)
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
	for _, mime := range GeneratedSignatures {
	galaxy:
		for _, tm := range mime.TreeMagic {
		solar:
			for _, t := range tm.TreeMatches {
				if len(t.Paths) > depth {
					continue
				}
				iter := depth
				for idx, v := range slices.Backward(t.Paths) {
					if !strMatch(v, m.pathBuffer[iter], t.MatchCase) {
						continue solar
					}
					iter--
					if idx == 0 {
						if t.NonEmpty {
							m.pending = append(m.pending, Match{MIME: mime.MIME, Node: m.idBuffer[iter], priority: tm.Priority})
						} else {
							m.Matches = append(m.Matches, Match{MIME: mime.MIME, Node: m.idBuffer[iter], priority: tm.Priority})
						}
						continue galaxy
					}
				}
			}
		}
	}
}
