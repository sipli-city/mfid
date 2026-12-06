package mfid

import (
	"fmt"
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
	MIME     string
	Node     Identity
	priority int
}

type partial struct {
	magixIdx      int
	treematchPath []int
}

type Matcher struct {
	idBuffer   []Identity
	pathBuffer []string
	pathIdx    int
	partials   []partial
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

func containsAny(matches []Match, ids []Identity, mime string) bool {
	for _, id := range ids {
		if contains(matches, id, mime) {
			return true
		}
	}
	return false
}

func contains(matches []Match, id Identity, mime string) bool {
	for _, m := range matches {
		if m.Node.Equals(id) && m.MIME == mime {
			return true
		}
	}
	return false
}

func strMatch(a, b string, cas bool) bool {
	if !cas {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func (m *Matcher) Step(depth int, id Identity, name string, mime string, typ typ, executable exe) {
	if len(m.idBuffer) <= depth {
		m.idBuffer = append(m.idBuffer, id)
		m.pathBuffer = append(m.pathBuffer, name)
	} else {
		m.idBuffer[depth] = id
		m.pathBuffer[depth] = name
	}
	for _, mime := range GeneratedSignatures {
		// check to see if this MIME has already matched - this might be redundant
		// todo: order tree matches by length (so preference for the deepest match)
		pids := m.idBuffer[:depth]
		if len(pids) > mime.MaxLen {
			pids = m.idBuffer[depth-mime.MaxLen : depth]
		}
		if containsAny(m.Matches, pids, mime.MIME) {
			continue
		}
	galaxy:
		for _, tm := range mime.TreeMagic {
		solar:
			for _, t := range tm.TreeMatches {
				if len(t.Paths) > depth {
					continue
				}
				iter := depth
				fmt.Printf("TreePath: %v\nThis Path: %v\nDepth: %d\n", t.Paths, m.pathBuffer[:iter+1], depth)
				for idx, v := range slices.Backward(t.Paths) {
					if !strMatch(v, m.pathBuffer[iter], t.MatchCase) {
						continue solar
					}
					iter--
					if idx == 0 {
						m.Matches = append(m.Matches, Match{mime.MIME, m.idBuffer[iter], tm.Priority})
						continue galaxy
					}
				}
			}
		}
	}
}
