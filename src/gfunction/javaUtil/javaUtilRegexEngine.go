/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf16"
)

// Java Pattern flag constants (java.util.regex.Pattern).
const (
	RegexUnixLines             = 0x01
	RegexCaseInsensitive       = 0x02
	RegexComments              = 0x04
	RegexMultiline             = 0x08
	RegexLiteral               = 0x10
	RegexDotAll                = 0x20
	RegexUnicodeCase           = 0x40
	RegexCanonEq               = 0x80
	RegexUnicodeCharacterClass = 0x100
	RegexAllFlags              = RegexUnixLines | RegexCaseInsensitive | RegexComments |
		RegexMultiline | RegexLiteral | RegexDotAll | RegexUnicodeCase |
		RegexCanonEq | RegexUnicodeCharacterClass
)

// Match accept modes (same as Java Matcher.NOANCHOR / Matcher.ENDANCHOR).
const (
	regexNoAnchor  = 0
	regexEndAnchor = 1
)

// Quantifier types.
type regexQuantifierType int

const (
	quantGreedy regexQuantifierType = iota
	quantReluctant
	quantPossessive
)

// regexSyntaxError represents a PatternSyntaxException produced during compilation.
type regexSyntaxError struct {
	desc    string
	pattern string
	index   int
}

func (e *regexSyntaxError) Error() string {
	return formatPatternSyntaxMessage(e.desc, e.pattern, e.index)
}

func formatPatternSyntaxMessage(desc, pattern string, index int) string {
	var sb strings.Builder
	sb.WriteString(desc)
	if index >= 0 {
		sb.WriteString(" near index ")
		sb.WriteString(fmt.Sprintf("%d", index))
	}
	sb.WriteString("\n")
	sb.WriteString(pattern)
	if index >= 0 && pattern != "" && index < len(pattern) {
		sb.WriteString("\n")
		for i := 0; i < index; i++ {
			sb.WriteByte(' ')
		}
		sb.WriteByte('^')
	}
	return sb.String()
}

// regexNode is the core linked-graph execution unit matching Java's Pattern.Node.
type regexNode interface {
	match(m *regexMatcherState, i int, seq []rune) bool
	setNext(n regexNode)
	getNext() regexNode
}

type regexBaseNode struct {
	next regexNode
}

func (b *regexBaseNode) setNext(n regexNode) { b.next = n }
func (b *regexBaseNode) getNext() regexNode  { return b.next }

// compiledRegexPattern holds the compiled node graph and metadata.
type compiledRegexPattern struct {
	pattern           string
	flags             int
	root              regexNode
	capturingGroups   int
	localCount        int
	localPosCount     int
	namedGroups       map[string]int
	hasSupplementary  bool
}

// regexMatcherState holds the mutable matching state for a Matcher.
type regexMatcherState struct {
	pattern            *compiledRegexPattern
	textStr            string
	text               []rune
	from               int
	to                 int
	lookbehindTo       int
	first              int
	last               int
	oldLast            int
	lastAppendPosition int
	groups             []int
	locals             []int
	localsPos          []int
	acceptMode         int
	transparentBounds  bool
	anchoringBounds    bool
	hitEnd             bool
	requireEnd         bool
	modCount           int
}

// runeIndexToUTF16Index converts an internal rune offset to a Java String index.
func runeIndexToUTF16Index(text []rune, runeIndex int) int {
	if runeIndex < 0 {
		return runeIndex
	}
	if runeIndex > len(text) {
		runeIndex = len(text)
	}
	utf16Index := 0
	for _, r := range text[:runeIndex] {
		utf16Index += utf16.RuneLen(r)
	}
	return utf16Index
}

func utf16IndexToRuneIndex(text []rune, index int, roundUp bool) int {
	if index <= 0 {
		return 0
	}
	currentUTF16Index := 0
	for i, r := range text {
		if currentUTF16Index >= index {
			return i
		}
		nextUTF16Index := currentUTF16Index + utf16.RuneLen(r)
		if nextUTF16Index > index {
			if roundUp {
				return i + 1
			}
			return i
		}
		currentUTF16Index = nextUTF16Index
	}
	return len(text)
}

func newRegexMatcherState(pat *compiledRegexPattern, input string) *regexMatcherState {
	runes := []rune(input)
	m := &regexMatcherState{
		pattern:         pat,
		textStr:         input,
		text:            runes,
		from:            0,
		to:              len(runes),
		lookbehindTo:    len(runes),
		first:           -1,
		last:            0,
		oldLast:         -1,
		groups:          make([]int, (pat.capturingGroups+1)*2),
		locals:          make([]int, pat.localCount),
		localsPos:       make([]int, pat.localPosCount),
		anchoringBounds: true,
	}
	m.resetState()
	return m
}

func (m *regexMatcherState) resetState() {
	m.first = -1
	m.last = 0
	m.oldLast = -1
	for i := range m.groups {
		m.groups[i] = -1
	}
	for i := range m.locals {
		m.locals[i] = -1
	}
	for i := range m.localsPos {
		m.localsPos[i] = -1
	}
	m.lastAppendPosition = 0
	m.from = 0
	m.to = len(m.text)
	m.lookbehindTo = m.to
	m.hitEnd = false
	m.requireEnd = false
	m.modCount++
}

func (m *regexMatcherState) resetInput(input string) {
	m.textStr = input
	m.text = []rune(input)
	m.resetState()
}

func (m *regexMatcherState) usePattern(pat *compiledRegexPattern) {
	m.pattern = pat
	m.groups = make([]int, (pat.capturingGroups+1)*2)
	m.locals = make([]int, pat.localCount)
	m.localsPos = make([]int, pat.localPosCount)
	m.first = -1
	for i := range m.groups {
		m.groups[i] = -1
	}
	for i := range m.locals {
		m.locals[i] = -1
	}
	for i := range m.localsPos {
		m.localsPos[i] = -1
	}
	m.hitEnd = false
	m.requireEnd = false
	m.modCount++
}

func (m *regexMatcherState) clearGroups() {
	for i := range m.groups {
		m.groups[i] = -1
	}
}

// matchAt attempts an anchored match starting at `from` with given acceptMode.
func (m *regexMatcherState) matchAt(from int, anchor int) bool {
	m.hitEnd = false
	m.requireEnd = false
	if from < 0 {
		from = 0
	}
	m.first = from
	if m.oldLast < 0 {
		m.oldLast = from
	}
	m.clearGroups()
	m.acceptMode = anchor
	result := m.pattern.root.match(m, from, m.text)
	if !result {
		m.first = -1
	}
	m.oldLast = m.last
	m.modCount++
	return result
}

// searchFrom searches for a match starting at or after `from` within [m.from, m.to].
func (m *regexMatcherState) searchFrom(from int) bool {
	m.hitEnd = false
	m.requireEnd = false
	if from < 0 {
		from = 0
	}
	if m.oldLast < 0 {
		m.oldLast = from
	}
	m.acceptMode = regexNoAnchor
	for pos := from; pos <= m.to; pos++ {
		m.clearGroups()
		m.first = pos
		if m.pattern.root.match(m, pos, m.text) {
			m.oldLast = m.last
			m.modCount++
			return true
		}
	}
	m.first = -1
	m.oldLast = m.last
	m.modCount++
	return false
}

func (m *regexMatcherState) matches() bool {
	return m.matchAt(m.from, regexEndAnchor)
}

func (m *regexMatcherState) lookingAt() bool {
	return m.matchAt(m.from, regexNoAnchor)
}

func (m *regexMatcherState) find() bool {
	nextSearchIndex := m.last
	if nextSearchIndex == m.first {
		nextSearchIndex++
	}
	if nextSearchIndex < m.from {
		nextSearchIndex = m.from
	}
	if nextSearchIndex > m.to {
		m.clearGroups()
		m.first = -1
		m.modCount++
		return false
	}
	return m.searchFrom(nextSearchIndex)
}

func (m *regexMatcherState) findFrom(start int) bool {
	m.resetState()
	return m.searchFrom(start)
}

// ============================================================================
// Node Implementations (Java Pattern.Node graph)
// ============================================================================

// regexLastNode is the terminal node of a compiled pattern.
type regexLastNode struct {
	regexBaseNode
}

func (n *regexLastNode) match(m *regexMatcherState, i int, seq []rune) bool {
	if m.acceptMode == regexEndAnchor && i != m.to {
		return false
	}
	m.last = i
	m.groups[0] = m.first
	m.groups[1] = m.last
	return true
}

// regexAcceptNode always succeeds; used to terminate lookarounds and atomic groups.
type regexAcceptNode struct {
	regexBaseNode
}

func (n *regexAcceptNode) match(m *regexMatcherState, i int, seq []rune) bool {
	return true
}

// regexRecordAcceptNode records the end index and succeeds (used by atomic groups and possessive loops).
type regexRecordAcceptNode struct {
	regexBaseNode
	slot int // index into m.localsPos
}

func (n *regexRecordAcceptNode) match(m *regexMatcherState, i int, seq []rune) bool {
	m.localsPos[n.slot] = i
	return true
}

// regexLookbehindAcceptNode succeeds iff i == m.lookbehindTo.
type regexLookbehindAcceptNode struct {
	regexBaseNode
}

func (n *regexLookbehindAcceptNode) match(m *regexMatcherState, i int, seq []rune) bool {
	return i == m.lookbehindTo
}

// regexCharPredNode matches a single rune using a predicate.
type regexCharPredNode struct {
	regexBaseNode
	pred func(rune) bool
}

func (n *regexCharPredNode) match(m *regexMatcherState, i int, seq []rune) bool {
	if i < m.to {
		if n.pred(seq[i]) {
			return n.next.match(m, i+1, seq)
		}
		return false
	}
	m.hitEnd = true
	return false
}

// regexSliceNode matches a sequence of literal runes.
type regexSliceNode struct {
	regexBaseNode
	buffer      []rune
	caseInsens  bool
	unicodeCase bool
}

func (n *regexSliceNode) match(m *regexMatcherState, i int, seq []rune) bool {
	length := len(n.buffer)
	if i+length > m.to {
		m.hitEnd = true
		return false
	}
	if !n.caseInsens {
		for j := 0; j < length; j++ {
			if seq[i+j] != n.buffer[j] {
				return false
			}
		}
	} else {
		for j := 0; j < length; j++ {
			if !runesEqualFold(seq[i+j], n.buffer[j], n.unicodeCase) {
				return false
			}
		}
	}
	return n.next.match(m, i+length, seq)
}

// regexLineEndingNode matches \R (\r\n or any Unicode vertical whitespace).
type regexLineEndingNode struct {
	regexBaseNode
}

func (n *regexLineEndingNode) match(m *regexMatcherState, i int, seq []rune) bool {
	if i >= m.to {
		m.hitEnd = true
		return false
	}
	c := seq[i]
	if c == '\r' {
		if i+1 < m.to && seq[i+1] == '\n' {
			if n.next.match(m, i+2, seq) {
				return true
			}
		}
		return n.next.match(m, i+1, seq)
	}
	if c == '\n' || c == '\v' || c == '\f' || c == '\u0085' || c == '\u2028' || c == '\u2029' {
		return n.next.match(m, i+1, seq)
	}
	return false
}

// Anchor nodes

// regexBeginNode matches \A or non-multiline ^.
type regexBeginNode struct {
	regexBaseNode
}

func (n *regexBeginNode) match(m *regexMatcherState, i int, seq []rune) bool {
	fromIndex := 0
	if m.anchoringBounds {
		fromIndex = m.from
	}
	if i == fromIndex {
		return n.next.match(m, i, seq)
	}
	return false
}

// regexCaretNode matches multiline ^.
type regexCaretNode struct {
	regexBaseNode
	unixLines bool
}

func (n *regexCaretNode) match(m *regexMatcherState, i int, seq []rune) bool {
	startIndex := 0
	endIndex := len(seq)
	if m.anchoringBounds {
		startIndex = m.from
		endIndex = m.to
	}
	if i == startIndex {
		return n.next.match(m, i, seq)
	}
	if i > startIndex && i < endIndex {
		prev := seq[i-1]
		if prev == '\n' {
			return n.next.match(m, i, seq)
		}
		if !n.unixLines {
			if prev == '\r' {
				// Not between \r and \n
				if seq[i] != '\n' {
					return n.next.match(m, i, seq)
				}
			} else if prev == '\u0085' || prev == '\u2028' || prev == '\u2029' {
				return n.next.match(m, i, seq)
			}
		}
	}
	return false
}

// regexEndNode matches \z (absolute end of input/region).
type regexEndNode struct {
	regexBaseNode
}

func (n *regexEndNode) match(m *regexMatcherState, i int, seq []rune) bool {
	endIndex := len(seq)
	if m.anchoringBounds {
		endIndex = m.to
	}
	if i == endIndex {
		m.hitEnd = true
		m.requireEnd = true
		return n.next.match(m, i, seq)
	}
	return false
}

// regexDollarNode matches $ (multiline or non-multiline) and \Z.
type regexDollarNode struct {
	regexBaseNode
	multiline bool
	unixLines bool
}

func (n *regexDollarNode) match(m *regexMatcherState, i int, seq []rune) bool {
	endIndex := len(seq)
	if m.anchoringBounds {
		endIndex = m.to
	}
	if !n.multiline {
		if i < endIndex {
			c := seq[i]
			if c == '\n' {
				if i+1 == endIndex {
					m.hitEnd = true
					m.requireEnd = true
					return n.next.match(m, i, seq)
				}
				return false
			}
			if !n.unixLines {
				if c == '\r' {
					if i+1 == endIndex || (i+2 == endIndex && seq[i+1] == '\n') {
						m.hitEnd = true
						m.requireEnd = true
						return n.next.match(m, i, seq)
					}
					return false
				}
				if (c == '\u0085' || c == '\u2028' || c == '\u2029') && i+1 == endIndex {
					m.hitEnd = true
					m.requireEnd = true
					return n.next.match(m, i, seq)
				}
			}
			return false
		}
		m.hitEnd = true
		m.requireEnd = true
		return n.next.match(m, i, seq)
	}
	// Multiline mode
	if i == endIndex {
		m.hitEnd = true
		return n.next.match(m, i, seq)
	}
	if i < endIndex {
		c := seq[i]
		if c == '\n' {
			// Not between \r and \n when not unixLines
			if !n.unixLines && i > 0 && seq[i-1] == '\r' {
				return false
			}
			return n.next.match(m, i, seq)
		}
		if !n.unixLines && (c == '\r' || c == '\u0085' || c == '\u2028' || c == '\u2029') {
			return n.next.match(m, i, seq)
		}
	}
	return false
}

// regexLastMatchNode matches \G.
type regexLastMatchNode struct {
	regexBaseNode
}

func (n *regexLastMatchNode) match(m *regexMatcherState, i int, seq []rune) bool {
	if i != m.oldLast {
		return false
	}
	return n.next.match(m, i, seq)
}

// regexBoundNode matches \b and \B.
type regexBoundNode struct {
	regexBaseNode
	isWordBoundary bool // true for \b, false for \B
	unicodeClass   bool
}

func (n *regexBoundNode) match(m *regexMatcherState, i int, seq []rune) bool {
	leftLimit := m.from
	rightLimit := m.to
	if m.transparentBounds {
		leftLimit = 0
		rightLimit = len(seq)
	}
	leftWord := false
	if i > leftLimit && i-1 < len(seq) {
		leftWord = isWordRune(seq[i-1], n.unicodeClass)
	}
	rightWord := false
	if i < rightLimit && i >= 0 {
		rightWord = isWordRune(seq[i], n.unicodeClass)
	} else {
		m.hitEnd = true
	}
	isBoundary := leftWord != rightWord
	if isBoundary == n.isWordBoundary {
		return n.next.match(m, i, seq)
	}
	return false
}

// Branch / Alternation nodes

type regexBranchConnNode struct {
	regexBaseNode
}

func (n *regexBranchConnNode) match(m *regexMatcherState, i int, seq []rune) bool {
	return n.next.match(m, i, seq)
}

type regexBranchNode struct {
	regexBaseNode
	atoms []regexNode
	conn  *regexBranchConnNode
}

func (n *regexBranchNode) match(m *regexMatcherState, i int, seq []rune) bool {
	for _, atom := range n.atoms {
		if atom == nil {
			if n.conn.next.match(m, i, seq) {
				return true
			}
		} else if atom.match(m, i, seq) {
			return true
		}
	}
	return false
}

// Capturing Group nodes

type regexGroupHeadNode struct {
	regexBaseNode
	groupIndex int
}

func (n *regexGroupHeadNode) match(m *regexMatcherState, i int, seq []rune) bool {
	idx := n.groupIndex * 2
	save := m.groups[idx]
	m.groups[idx] = i
	if n.next.match(m, i, seq) {
		return true
	}
	m.groups[idx] = save
	return false
}

type regexGroupTailNode struct {
	regexBaseNode
	groupIndex int
}

func (n *regexGroupTailNode) match(m *regexMatcherState, i int, seq []rune) bool {
	idx := n.groupIndex*2 + 1
	save := m.groups[idx]
	m.groups[idx] = i
	if n.next.match(m, i, seq) {
		return true
	}
	m.groups[idx] = save
	return false
}

// Quantifier nodes

// regexCharCurlyNode handles quantifiers on single-character predicates (fast, no deep recursion).
type regexCharCurlyNode struct {
	regexBaseNode
	pred  func(rune) bool
	cmin  int
	cmax  int
	qtype regexQuantifierType
}

func (n *regexCharCurlyNode) match(m *regexMatcherState, i int, seq []rune) bool {
	// First match mandatory cmin characters.
	j := 0
	for ; j < n.cmin; j++ {
		if i < m.to {
			if !n.pred(seq[i]) {
				return false
			}
			i++
		} else {
			m.hitEnd = true
			return false
		}
	}
	switch n.qtype {
	case quantGreedy:
		return n.matchGreedy(m, i, j, seq)
	case quantReluctant:
		return n.matchReluctant(m, i, j, seq)
	case quantPossessive:
		return n.matchPossessive(m, i, j, seq)
	}
	return false
}

func (n *regexCharCurlyNode) matchGreedy(m *regexMatcherState, i int, j int, seq []rune) bool {
	minPos := i
	for j < n.cmax && i < m.to && n.pred(seq[i]) {
		i++
		j++
	}
	if i == m.to && j < n.cmax {
		m.hitEnd = true
	}
	for i >= minPos {
		if n.next.match(m, i, seq) {
			return true
		}
		i--
	}
	return false
}

func (n *regexCharCurlyNode) matchReluctant(m *regexMatcherState, i int, j int, seq []rune) bool {
	for {
		if n.next.match(m, i, seq) {
			return true
		}
		if j >= n.cmax {
			return false
		}
		if i >= m.to {
			m.hitEnd = true
			return false
		}
		if !n.pred(seq[i]) {
			return false
		}
		i++
		j++
	}
}

func (n *regexCharCurlyNode) matchPossessive(m *regexMatcherState, i int, j int, seq []rune) bool {
	for j < n.cmax && i < m.to && n.pred(seq[i]) {
		i++
		j++
	}
	if i == m.to && j < n.cmax {
		m.hitEnd = true
	}
	return n.next.match(m, i, seq)
}

// regexPrologNode and regexLoopNode handle general quantifiers on groups/complex atoms
// using Java's Prolog/Loop linked-graph backtracking model.
type regexPrologNode struct {
	regexBaseNode
	loop *regexLoopNode
}

func (n *regexPrologNode) match(m *regexMatcherState, i int, seq []rune) bool {
	return n.loop.matchInit(m, i, seq)
}

type regexLoopNode struct {
	regexBaseNode
	body       regexNode
	cmin       int
	cmax       int
	countIndex int
	beginIndex int
	qtype      regexQuantifierType
}

func (n *regexLoopNode) matchInit(m *regexMatcherState, i int, seq []rune) bool {
	saveCount := m.locals[n.countIndex]
	savePos := m.localsPos[n.beginIndex]
	var ret bool

	switch n.qtype {
	case quantGreedy:
		if 0 < n.cmin {
			m.locals[n.countIndex] = 1
			m.localsPos[n.beginIndex] = i
			ret = n.body.match(m, i, seq)
		} else if 0 < n.cmax {
			m.locals[n.countIndex] = 1
			m.localsPos[n.beginIndex] = i
			ret = n.body.match(m, i, seq)
			if !ret {
				ret = n.next.match(m, i, seq)
			}
		} else {
			ret = n.next.match(m, i, seq)
		}
	case quantReluctant:
		if 0 < n.cmin {
			m.locals[n.countIndex] = 1
			m.localsPos[n.beginIndex] = i
			ret = n.body.match(m, i, seq)
		} else {
			if n.next.match(m, i, seq) {
				ret = true
			} else if 0 < n.cmax {
				m.locals[n.countIndex] = 1
				m.localsPos[n.beginIndex] = i
				ret = n.body.match(m, i, seq)
			}
		}
	}

	m.locals[n.countIndex] = saveCount
	m.localsPos[n.beginIndex] = savePos
	return ret
}

func (n *regexLoopNode) match(m *regexMatcherState, i int, seq []rune) bool {
	count := m.locals[n.countIndex]
	prevPos := m.localsPos[n.beginIndex]

	switch n.qtype {
	case quantGreedy:
		if count < n.cmin {
			m.locals[n.countIndex] = count + 1
			m.localsPos[n.beginIndex] = i
			ret := n.body.match(m, i, seq)
			m.locals[n.countIndex] = count
			m.localsPos[n.beginIndex] = prevPos
			return ret
		}
		if i == prevPos {
			// Zero-width match after satisfying cmin: avoid infinite loop.
			return n.next.match(m, i, seq)
		}
		if count < n.cmax {
			m.locals[n.countIndex] = count + 1
			m.localsPos[n.beginIndex] = i
			if n.body.match(m, i, seq) {
				m.locals[n.countIndex] = count
				m.localsPos[n.beginIndex] = prevPos
				return true
			}
			m.locals[n.countIndex] = count
			m.localsPos[n.beginIndex] = prevPos
		}
		return n.next.match(m, i, seq)

	case quantReluctant:
		if count < n.cmin {
			m.locals[n.countIndex] = count + 1
			m.localsPos[n.beginIndex] = i
			ret := n.body.match(m, i, seq)
			m.locals[n.countIndex] = count
			m.localsPos[n.beginIndex] = prevPos
			return ret
		}
		if n.next.match(m, i, seq) {
			return true
		}
		if i == prevPos {
			// Zero-width match: repeating won't advance.
			return false
		}
		if count < n.cmax {
			m.locals[n.countIndex] = count + 1
			m.localsPos[n.beginIndex] = i
			ret := n.body.match(m, i, seq)
			m.locals[n.countIndex] = count
			m.localsPos[n.beginIndex] = prevPos
			return ret
		}
		return false
	}
	return false
}

// regexPossessiveGroupCurlyNode handles possessive quantifiers on general atoms (e.g., (a|ab)++).
type regexPossessiveGroupCurlyNode struct {
	regexBaseNode
	body   regexNode
	accept *regexRecordAcceptNode
	cmin   int
	cmax   int
}

func (n *regexPossessiveGroupCurlyNode) match(m *regexMatcherState, i int, seq []rune) bool {
	savedGroups := make([]int, len(m.groups))
	copy(savedGroups, m.groups)

	count := 0
	pos := i
	for count < n.cmax {
		m.localsPos[n.accept.slot] = -1
		if !n.body.match(m, pos, seq) {
			break
		}
		nextPos := m.localsPos[n.accept.slot]
		count++
		if nextPos == pos && count >= n.cmin {
			pos = nextPos
			break
		}
		pos = nextPos
	}
	if count < n.cmin {
		copy(m.groups, savedGroups)
		return false
	}
	if n.next.match(m, pos, seq) {
		return true
	}
	copy(m.groups, savedGroups)
	return false
}

// Backreference node

type regexBackRefNode struct {
	regexBaseNode
	groupIndex  int
	caseInsens  bool
	unicodeCase bool
}

func (n *regexBackRefNode) match(m *regexMatcherState, i int, seq []rune) bool {
	start := m.groups[n.groupIndex*2]
	end := m.groups[n.groupIndex*2+1]
	if start < 0 || end < 0 {
		return false
	}
	groupLen := end - start
	if i+groupLen > m.to {
		m.hitEnd = true
		return false
	}
	if !n.caseInsens {
		for k := 0; k < groupLen; k++ {
			if seq[i+k] != seq[start+k] {
				return false
			}
		}
	} else {
		for k := 0; k < groupLen; k++ {
			if !runesEqualFold(seq[i+k], seq[start+k], n.unicodeCase) {
				return false
			}
		}
	}
	return n.next.match(m, i+groupLen, seq)
}

// Lookahead & Lookbehind nodes

type regexPosLookaheadNode struct {
	regexBaseNode
	cond regexNode
}

func (n *regexPosLookaheadNode) match(m *regexMatcherState, i int, seq []rune) bool {
	savedGroups := make([]int, len(m.groups))
	copy(savedGroups, m.groups)
	savedTo := m.to
	if m.transparentBounds {
		m.to = len(seq)
	}
	matched := n.cond.match(m, i, seq)
	m.to = savedTo
	if matched {
		if n.next.match(m, i, seq) {
			return true
		}
	}
	copy(m.groups, savedGroups)
	return false
}

type regexNegLookaheadNode struct {
	regexBaseNode
	cond regexNode
}

func (n *regexNegLookaheadNode) match(m *regexMatcherState, i int, seq []rune) bool {
	savedGroups := make([]int, len(m.groups))
	copy(savedGroups, m.groups)
	savedTo := m.to
	if m.transparentBounds {
		m.to = len(seq)
	}
	matched := n.cond.match(m, i, seq)
	m.to = savedTo
	copy(m.groups, savedGroups)
	if !matched {
		return n.next.match(m, i, seq)
	}
	return false
}

type regexPosLookbehindNode struct {
	regexBaseNode
	cond regexNode
	rmin int
	rmax int
}

func (n *regexPosLookbehindNode) match(m *regexMatcherState, i int, seq []rune) bool {
	savedFrom := m.from
	savedLookbehindTo := m.lookbehindTo
	from := m.from
	if m.transparentBounds {
		from = 0
	}
	m.lookbehindTo = i
	minStart := i - n.rmax
	if minStart < from {
		minStart = from
	}
	maxStart := i - n.rmin
	savedGroups := make([]int, len(m.groups))
	copy(savedGroups, m.groups)

	matched := false
	for j := maxStart; j >= minStart; j-- {
		if n.cond.match(m, j, seq) {
			matched = true
			break
		}
		copy(m.groups, savedGroups)
	}
	m.from = savedFrom
	m.lookbehindTo = savedLookbehindTo
	if matched {
		if n.next.match(m, i, seq) {
			return true
		}
	}
	copy(m.groups, savedGroups)
	return false
}

type regexNegLookbehindNode struct {
	regexBaseNode
	cond regexNode
	rmin int
	rmax int
}

func (n *regexNegLookbehindNode) match(m *regexMatcherState, i int, seq []rune) bool {
	savedFrom := m.from
	savedLookbehindTo := m.lookbehindTo
	from := m.from
	if m.transparentBounds {
		from = 0
	}
	m.lookbehindTo = i
	minStart := i - n.rmax
	if minStart < from {
		minStart = from
	}
	maxStart := i - n.rmin
	savedGroups := make([]int, len(m.groups))
	copy(savedGroups, m.groups)

	matched := false
	for j := maxStart; j >= minStart; j-- {
		if n.cond.match(m, j, seq) {
			matched = true
			break
		}
		copy(m.groups, savedGroups)
	}
	m.from = savedFrom
	m.lookbehindTo = savedLookbehindTo
	copy(m.groups, savedGroups)
	if !matched {
		return n.next.match(m, i, seq)
	}
	return false
}

// Atomic Group node ((?>...))

type regexAtomicGroupNode struct {
	regexBaseNode
	cond   regexNode
	accept *regexRecordAcceptNode
}

func (n *regexAtomicGroupNode) match(m *regexMatcherState, i int, seq []rune) bool {
	savedGroups := make([]int, len(m.groups))
	copy(savedGroups, m.groups)
	m.localsPos[n.accept.slot] = -1
	if n.cond.match(m, i, seq) {
		if n.next.match(m, m.localsPos[n.accept.slot], seq) {
			return true
		}
	}
	copy(m.groups, savedGroups)
	return false
}

// ============================================================================
// Character Helpers & Unicode / POSIX Predicates
// ============================================================================

func runesEqualFold(a, b rune, unicodeCase bool) bool {
	if a == b {
		return true
	}
	if !unicodeCase {
		// ASCII case-insensitive fold
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		return a == b
	}
	// Unicode case-insensitive fold
	if unicode.ToLower(unicode.ToUpper(a)) == unicode.ToLower(unicode.ToUpper(b)) {
		return true
	}
	return unicode.SimpleFold(a) == b || unicode.ToLower(a) == unicode.ToLower(b)
}

func isASCIILetter(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isASCIIDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func isASCIIWord(c rune) bool {
	return isASCIILetter(c) || isASCIIDigit(c) || c == '_'
}

func isWordRune(c rune, unicodeClass bool) bool {
	if !unicodeClass {
		return isASCIIWord(c)
	}
	return unicode.IsLetter(c) || unicode.IsMark(c) || unicode.IsDigit(c) || unicode.In(c, unicode.Pc)
}

func isASCIISpace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

func isUnicodeSpace(c rune) bool {
	return isASCIISpace(c) || unicode.IsSpace(c)
}

func isHorizontalSpace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\u00a0' || c == '\u1680' || c == '\u180e' ||
		(c >= '\u2000' && c <= '\u200a') || c == '\u202f' || c == '\u205f' || c == '\u3000'
}

func isVerticalSpace(c rune) bool {
	return c == '\n' || c == '\v' || c == '\f' || c == '\r' || c == '\u0085' || c == '\u2028' || c == '\u2029'
}

func isASCIIPunct(c rune) bool {
	return (c >= '!' && c <= '/') || (c >= ':' && c <= '@') || (c >= '[' && c <= '`') || (c >= '{' && c <= '~')
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func hexVal(c rune) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

func makeCharPred(ch rune, flags int) func(rune) bool {
	if flags&RegexCaseInsensitive == 0 {
		return func(r rune) bool { return r == ch }
	}
	unicodeCase := (flags & (RegexUnicodeCase | RegexUnicodeCharacterClass)) != 0
	return func(r rune) bool { return runesEqualFold(r, ch, unicodeCase) }
}

func makeRangePred(lo, hi rune, flags int) func(rune) bool {
	if flags&RegexCaseInsensitive == 0 {
		return func(r rune) bool { return r >= lo && r <= hi }
	}
	unicodeCase := (flags & (RegexUnicodeCase | RegexUnicodeCharacterClass)) != 0
	return func(r rune) bool {
		if r >= lo && r <= hi {
			return true
		}
		if !unicodeCase {
			if r >= 'A' && r <= 'Z' {
				l := r + ('a' - 'A')
				if l >= lo && l <= hi {
					return true
				}
			}
			if r >= 'a' && r <= 'z' {
				u := r - ('a' - 'A')
				if u >= lo && u <= hi {
					return true
				}
			}
			return false
		}
		u := unicode.ToUpper(r)
		if u >= lo && u <= hi {
			return true
		}
		l := unicode.ToLower(r)
		return l >= lo && l <= hi
	}
}

func makeDotPred(flags int) func(rune) bool {
	if flags&RegexDotAll != 0 {
		return func(r rune) bool { return true }
	}
	if flags&RegexUnixLines != 0 {
		return func(r rune) bool { return r != '\n' }
	}
	return func(r rune) bool {
		return r != '\n' && r != '\r' && r != '\u0085' && r != '\u2028' && r != '\u2029'
	}
}

func lookupPropertyPred(name string, flags int) (func(rune) bool, bool) {
	unicodeClass := (flags & RegexUnicodeCharacterClass) != 0
	caseInsens := (flags & RegexCaseInsensitive) != 0

	// Strip optional "Is" prefix for Unicode properties/scripts
	switch name {
	// POSIX character classes
	case "Lower":
		if unicodeClass {
			if caseInsens {
				return func(r rune) bool { return unicode.IsLower(r) || unicode.IsUpper(r) || unicode.IsTitle(r) }, true
			}
			return unicode.IsLower, true
		}
		if caseInsens {
			return isASCIILetter, true
		}
		return func(r rune) bool { return r >= 'a' && r <= 'z' }, true
	case "Upper":
		if unicodeClass {
			if caseInsens {
				return func(r rune) bool { return unicode.IsLower(r) || unicode.IsUpper(r) || unicode.IsTitle(r) }, true
			}
			return unicode.IsUpper, true
		}
		if caseInsens {
			return isASCIILetter, true
		}
		return func(r rune) bool { return r >= 'A' && r <= 'Z' }, true
	case "ASCII":
		return func(r rune) bool { return r >= 0 && r <= 0x7F }, true
	case "Alpha":
		if unicodeClass {
			return unicode.IsLetter, true
		}
		return isASCIILetter, true
	case "Digit":
		if unicodeClass {
			return unicode.IsDigit, true
		}
		return isASCIIDigit, true
	case "Alnum":
		if unicodeClass {
			return func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }, true
		}
		return func(r rune) bool { return isASCIILetter(r) || isASCIIDigit(r) }, true
	case "Punct":
		if unicodeClass {
			return unicode.IsPunct, true
		}
		return isASCIIPunct, true
	case "Graph":
		if unicodeClass {
			return unicode.IsGraphic, true
		}
		return func(r rune) bool { return r >= 0x21 && r <= 0x7E }, true
	case "Print":
		if unicodeClass {
			return unicode.IsPrint, true
		}
		return func(r rune) bool { return r >= 0x20 && r <= 0x7E }, true
	case "Blank":
		if unicodeClass {
			return func(r rune) bool { return r == '\t' || unicode.In(r, unicode.Zs) }, true
		}
		return func(r rune) bool { return r == ' ' || r == '\t' }, true
	case "Cntrl":
		if unicodeClass {
			return unicode.IsControl, true
		}
		return func(r rune) bool { return (r >= 0x00 && r <= 0x1F) || r == 0x7F }, true
	case "XDigit":
		return isHexDigit, true
	case "Space":
		if unicodeClass {
			return isUnicodeSpace, true
		}
		return isASCIISpace, true

	// java.lang.Character classes
	case "javaLowerCase":
		return unicode.IsLower, true
	case "javaUpperCase":
		return unicode.IsUpper, true
	case "javaWhitespace":
		return unicode.IsSpace, true
	case "javaLetter":
		return unicode.IsLetter, true
	case "javaDigit":
		return unicode.IsDigit, true
	case "javaLetterOrDigit":
		return func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }, true
	case "javaAlphabetic":
		return unicode.IsLetter, true
	case "javaTitleCase":
		return unicode.IsTitle, true
	case "javaISOControl":
		return unicode.IsControl, true
	case "javaDefined":
		return func(r rune) bool { return r >= 0 && r <= unicode.MaxRune }, true

	// Unicode binary properties
	case "IsAlphabetic", "Alphabetic":
		return unicode.IsLetter, true
	case "IsDigit":
		return unicode.IsDigit, true
	case "IsWhite_Space", "White_Space":
		return unicode.IsSpace, true
	case "IsLowercase", "Lowercase":
		return unicode.IsLower, true
	case "IsUppercase", "Uppercase":
		return unicode.IsUpper, true
	case "IsHex_Digit", "Hex_Digit":
		return isHexDigit, true
	case "IsASCII_Hex_Digit":
		return isHexDigit, true
	case "IsControl":
		return unicode.IsControl, true
	case "IsPunctuation":
		return unicode.IsPunct, true
	case "IsAlphanumeric":
		return func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }, true
	case "IsWord":
		return func(r rune) bool { return isWordRune(r, true) }, true
	case "IsBlank":
		return func(r rune) bool { return r == '\t' || unicode.In(r, unicode.Zs) }, true
	case "IsGraph":
		return unicode.IsGraphic, true
	case "IsPrint":
		return unicode.IsPrint, true
	}

	// Check Unicode General Categories (L, Lu, Ll, N, Nd, P, S, Z, C, M, etc.)
	catName := name
	if strings.HasPrefix(catName, "Is") {
		catName = catName[2:]
	}
	if tbl, ok := unicode.Categories[catName]; ok {
		return func(r rune) bool { return unicode.Is(tbl, r) }, true
	}
	if tbl, ok := unicode.Scripts[catName]; ok {
		return func(r rune) bool { return unicode.Is(tbl, r) }, true
	}
	if strings.HasPrefix(name, "In") {
		blockName := name[2:]
		if tbl, ok := unicode.Scripts[blockName]; ok {
			return func(r rune) bool { return unicode.Is(tbl, r) }, true
		}
	}
	// Handle case-insensitive script name lookup (e.g. IsLATIN, IsLatin)
	lowerCat := strings.ToLower(catName)
	for k, tbl := range unicode.Scripts {
		if strings.ToLower(k) == lowerCat {
			t := tbl
			return func(r rune) bool { return unicode.Is(t, r) }, true
		}
	}
	return nil, false
}

// ============================================================================
// Pattern Parser & Compiler (Java Pattern.compile() methodology)
// ============================================================================

// subGraph represents a compiled fragment (head..tail) along with static length bounds (for lookbehind).
type regexSubGraph struct {
	head     regexNode
	tail     regexNode
	minLen   int
	maxLen   int // -1 means unbounded
	charPred func(rune) bool // non-nil if this subgraph is a single charPredNode
}

type regexCompiler struct {
	pattern         string
	runes           []rune
	pos             int
	flags           int
	capturingGroups int
	localCount      int
	localPosCount   int
	namedGroups     map[string]int
}

func compileRegexPattern(pattern string, flags int) (*compiledRegexPattern, *regexSyntaxError) {
	c := &regexCompiler{
		pattern:     pattern,
		runes:       []rune(pattern),
		pos:         0,
		flags:       flags,
		namedGroups: make(map[string]int),
	}

	// LITERAL mode: treat entire pattern as a literal slice.
	if flags&RegexLiteral != 0 {
		last := &regexLastNode{}
		var root regexNode = last
		if len(c.runes) > 0 {
			slice := &regexSliceNode{
				buffer:      c.runes,
				caseInsens:  (flags & RegexCaseInsensitive) != 0,
				unicodeCase: (flags & (RegexUnicodeCase | RegexUnicodeCharacterClass)) != 0,
			}
			slice.setNext(last)
			root = slice
		}
		return &compiledRegexPattern{
			pattern:         pattern,
			flags:           flags,
			root:            root,
			capturingGroups: 0,
			namedGroups:     c.namedGroups,
		}, nil
	}

	sg, err := c.parseExpr(nil)
	if err != nil {
		return nil, err
	}
	if c.pos < len(c.runes) {
		return nil, c.syntaxErr("Unmatched closing ')'")
	}

	last := &regexLastNode{}
	var root regexNode
	if sg.head == nil {
		root = last
	} else {
		sg.tail.setNext(last)
		root = sg.head
	}

	return &compiledRegexPattern{
		pattern:         pattern,
		flags:           flags,
		root:            root,
		capturingGroups: c.capturingGroups,
		localCount:      c.localCount,
		localPosCount:   c.localPosCount,
		namedGroups:     c.namedGroups,
	}, nil
}

func (c *regexCompiler) syntaxErr(desc string) *regexSyntaxError {
	return &regexSyntaxError{
		desc:    desc,
		pattern: c.pattern,
		index:   c.pos,
	}
}

func (c *regexCompiler) syntaxErrAt(desc string, idx int) *regexSyntaxError {
	return &regexSyntaxError{
		desc:    desc,
		pattern: c.pattern,
		index:   idx,
	}
}

func (c *regexCompiler) skipComments() {
	if c.flags&RegexComments == 0 {
		return
	}
	for c.pos < len(c.runes) {
		ch := c.runes[c.pos]
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f' || ch == '\v' {
			c.pos++
			continue
		}
		if ch == '#' {
			c.pos++
			for c.pos < len(c.runes) && c.runes[c.pos] != '\n' && c.runes[c.pos] != '\r' {
				c.pos++
			}
			continue
		}
		break
	}
}

func (c *regexCompiler) peek() rune {
	c.skipComments()
	if c.pos >= len(c.runes) {
		return -1
	}
	return c.runes[c.pos]
}

// parseExpr parses alternation: sequence ('|' sequence)*
func (c *regexCompiler) parseExpr(endNode regexNode) (regexSubGraph, *regexSyntaxError) {
	first, err := c.parseSequence()
	if err != nil {
		return regexSubGraph{}, err
	}
	if c.peek() != '|' {
		if endNode != nil {
			if first.head == nil {
				return regexSubGraph{head: endNode, tail: endNode, minLen: 0, maxLen: 0}, nil
			}
			first.tail.setNext(endNode)
			first.tail = endNode
		}
		return first, nil
	}

	conn := &regexBranchConnNode{}
	if endNode != nil {
		conn.setNext(endNode)
	}
	branches := []regexSubGraph{first}
	for c.peek() == '|' {
		c.pos++ // consume '|'
		nextSeq, err := c.parseSequence()
		if err != nil {
			return regexSubGraph{}, err
		}
		branches = append(branches, nextSeq)
	}

	atoms := make([]regexNode, len(branches))
	minLen := branches[0].minLen
	maxLen := branches[0].maxLen
	for idx, br := range branches {
		if br.head == nil {
			atoms[idx] = nil
		} else {
			br.tail.setNext(conn)
			atoms[idx] = br.head
		}
		if br.minLen < minLen {
			minLen = br.minLen
		}
		if maxLen < 0 || br.maxLen < 0 {
			maxLen = -1
		} else if br.maxLen > maxLen {
			maxLen = br.maxLen
		}
	}

	branch := &regexBranchNode{atoms: atoms, conn: conn}
	tail := regexNode(conn)
	if endNode != nil {
		tail = endNode
	}
	return regexSubGraph{
		head:   branch,
		tail:   tail,
		minLen: minLen,
		maxLen: maxLen,
	}, nil
}

// parseSequence parses concatenation of quantified atoms until '|' or ')' or EOF.
func (c *regexCompiler) parseSequence() (regexSubGraph, *regexSyntaxError) {
	var head, tail regexNode
	minLen := 0
	maxLen := 0

	var literalBuf []rune
	var literalFlags int

	flushLiterals := func() {
		if len(literalBuf) == 0 {
			return
		}
		var node regexNode
		var cp func(rune) bool
		if len(literalBuf) == 1 {
			cp = makeCharPred(literalBuf[0], literalFlags)
			node = &regexCharPredNode{pred: cp}
		} else {
			bufCopy := make([]rune, len(literalBuf))
			copy(bufCopy, literalBuf)
			node = &regexSliceNode{
				buffer:      bufCopy,
				caseInsens:  (literalFlags & RegexCaseInsensitive) != 0,
				unicodeCase: (literalFlags & (RegexUnicodeCase | RegexUnicodeCharacterClass)) != 0,
			}
		}
		if head == nil {
			head = node
			tail = node
		} else {
			tail.setNext(node)
			tail = node
		}
		minLen += len(literalBuf)
		if maxLen >= 0 {
			maxLen += len(literalBuf)
		}
		literalBuf = literalBuf[:0]
	}

	appendGraph := func(sg regexSubGraph) {
		if sg.head == nil {
			return
		}
		if head == nil {
			head = sg.head
			tail = sg.tail
		} else {
			tail.setNext(sg.head)
			tail = sg.tail
		}
		minLen += sg.minLen
		if maxLen < 0 || sg.maxLen < 0 {
			maxLen = -1
		} else {
			maxLen += sg.maxLen
		}
	}

	for {
		ch := c.peek()
		if ch == -1 || ch == '|' || ch == ')' {
			break
		}

		// Dangling meta characters
		if ch == '*' || ch == '+' || ch == '?' {
			return regexSubGraph{}, c.syntaxErr(fmt.Sprintf("Dangling meta character '%c'", ch))
		}
		if ch == '{' {
			// Check if it looks like a dangling quantifier
			savedPos := c.pos
			if _, _, ok, qerr := c.tryParseBraceQuantifier(); ok || qerr != nil {
				c.pos = savedPos
				if qerr != nil {
					return regexSubGraph{}, qerr
				}
				return regexSubGraph{}, c.syntaxErr("Dangling meta character '{'")
			}
			c.pos = savedPos
		}

		// Check for literal character optimization when not followed by a quantifier
		if ch != '\\' && ch != '.' && ch != '^' && ch != '$' && ch != '[' && ch != '(' {
			c.pos++
			if !c.isQuantifierStart() {
				if len(literalBuf) > 0 && literalFlags != c.flags {
					flushLiterals()
				}
				literalFlags = c.flags
				literalBuf = append(literalBuf, ch)
				continue
			}
			flushLiterals()
			pred := makeCharPred(ch, c.flags)
			atom := regexSubGraph{
				head:     &regexCharPredNode{pred: pred},
				minLen:   1,
				maxLen:   1,
				charPred: pred,
			}
			atom.tail = atom.head
			qsg, err := c.applyQuantifier(atom)
			if err != nil {
				return regexSubGraph{}, err
			}
			appendGraph(qsg)
			continue
		}

		flushLiterals()

		atom, isInlineFlagOnly, err := c.parseAtom()
		if err != nil {
			return regexSubGraph{}, err
		}
		if isInlineFlagOnly {
			// Standalone inline flag like (?i) cannot be quantified
			continue
		}

		qsg, err := c.applyQuantifier(atom)
		if err != nil {
			return regexSubGraph{}, err
		}
		appendGraph(qsg)
	}

	flushLiterals()
	return regexSubGraph{
		head:   head,
		tail:   tail,
		minLen: minLen,
		maxLen: maxLen,
	}, nil
}

func (c *regexCompiler) isQuantifierStart() bool {
	ch := c.peek()
	if ch == '*' || ch == '+' || ch == '?' {
		return true
	}
	if ch == '{' {
		saved := c.pos
		_, _, ok, _ := c.tryParseBraceQuantifier()
		c.pos = saved
		return ok
	}
	return false
}

// tryParseBraceQuantifier parses {n}, {n,}, {n,m}.
// Returns (min, max, ok, err). max == math.MaxInt32 for unbounded.
func (c *regexCompiler) tryParseBraceQuantifier() (int, int, bool, *regexSyntaxError) {
	if c.pos >= len(c.runes) || c.runes[c.pos] != '{' {
		return 0, 0, false, nil
	}
	startPos := c.pos
	p := c.pos + 1
	if p >= len(c.runes) || !isASCIIDigit(c.runes[p]) {
		return 0, 0, false, nil
	}
	cmin := 0
	for p < len(c.runes) && isASCIIDigit(c.runes[p]) {
		d := int(c.runes[p] - '0')
		if cmin > (math.MaxInt32-d)/10 {
			return 0, 0, false, c.syntaxErrAt("Illegal repetition range", startPos)
		}
		cmin = cmin*10 + d
		p++
	}
	cmax := cmin
	if p < len(c.runes) && c.runes[p] == ',' {
		p++
		if p < len(c.runes) && c.runes[p] == '}' {
			cmax = math.MaxInt32
		} else if p < len(c.runes) && isASCIIDigit(c.runes[p]) {
			cmax = 0
			for p < len(c.runes) && isASCIIDigit(c.runes[p]) {
				d := int(c.runes[p] - '0')
				if cmax > (math.MaxInt32-d)/10 {
					return 0, 0, false, c.syntaxErrAt("Illegal repetition range", startPos)
				}
				cmax = cmax*10 + d
				p++
			}
		} else {
			return 0, 0, false, c.syntaxErrAt("Illegal repetition", startPos)
		}
	}
	if p >= len(c.runes) || c.runes[p] != '}' {
		return 0, 0, false, c.syntaxErrAt("Illegal repetition", startPos)
	}
	if cmax < cmin {
		return 0, 0, false, c.syntaxErrAt("Illegal repetition range", startPos)
	}
	c.pos = p + 1
	return cmin, cmax, true, nil
}

func (c *regexCompiler) applyQuantifier(atom regexSubGraph) (regexSubGraph, *regexSyntaxError) {
	ch := c.peek()
	cmin := 1
	cmax := 1
	hasQuant := false

	switch ch {
	case '*':
		c.pos++
		cmin, cmax = 0, math.MaxInt32
		hasQuant = true
	case '+':
		c.pos++
		cmin, cmax = 1, math.MaxInt32
		hasQuant = true
	case '?':
		c.pos++
		cmin, cmax = 0, 1
		hasQuant = true
	case '{':
		lo, hi, ok, err := c.tryParseBraceQuantifier()
		if err != nil {
			return regexSubGraph{}, err
		}
		if ok {
			cmin, cmax = lo, hi
			hasQuant = true
		}
	}

	if !hasQuant {
		return atom, nil
	}

	qtype := quantGreedy
	nextCh := c.peek()
	if nextCh == '?' {
		c.pos++
		qtype = quantReluctant
	} else if nextCh == '+' {
		c.pos++
		qtype = quantPossessive
	}

	// Calculate resulting length bounds
	newMin := atom.minLen * cmin
	newMax := -1
	if cmax < math.MaxInt32 && atom.maxLen >= 0 {
		newMax = atom.maxLen * cmax
	}

	// Fast path: single-character predicate atom
	if atom.charPred != nil {
		node := &regexCharCurlyNode{
			pred:  atom.charPred,
			cmin:  cmin,
			cmax:  cmax,
			qtype: qtype,
		}
		return regexSubGraph{
			head:   node,
			tail:   node,
			minLen: newMin,
			maxLen: newMax,
		}, nil
	}

	// Empty atom with quantifier -> no-op
	if atom.head == nil {
		return regexSubGraph{minLen: 0, maxLen: 0}, nil
	}

	// Possessive quantifier on general atom
	if qtype == quantPossessive {
		slot := c.localPosCount
		c.localPosCount++
		rec := &regexRecordAcceptNode{slot: slot}
		atom.tail.setNext(rec)
		node := &regexPossessiveGroupCurlyNode{
			body:   atom.head,
			accept: rec,
			cmin:   cmin,
			cmax:   cmax,
		}
		return regexSubGraph{
			head:   node,
			tail:   node,
			minLen: newMin,
			maxLen: newMax,
		}, nil
	}

	// General greedy/reluctant quantifier using Prolog + Loop
	countIdx := c.localCount
	c.localCount++
	beginIdx := c.localPosCount
	c.localPosCount++

	loop := &regexLoopNode{
		body:       atom.head,
		cmin:       cmin,
		cmax:       cmax,
		countIndex: countIdx,
		beginIndex: beginIdx,
		qtype:      qtype,
	}
	atom.tail.setNext(loop)
	prolog := &regexPrologNode{loop: loop}
	return regexSubGraph{
		head:   prolog,
		tail:   loop,
		minLen: newMin,
		maxLen: newMax,
	}, nil
}

// parseAtom parses a single atom ('.', '^', '$', '[...]', '(...)', '\...', or literal).
// Returns (subgraph, isInlineFlagOnly, err).
func (c *regexCompiler) parseAtom() (regexSubGraph, bool, *regexSyntaxError) {
	ch := c.peek()
	switch ch {
	case '.':
		c.pos++
		pred := makeDotPred(c.flags)
		node := &regexCharPredNode{pred: pred}
		return regexSubGraph{head: node, tail: node, minLen: 1, maxLen: 1, charPred: pred}, false, nil

	case '^':
		c.pos++
		var node regexNode
		if c.flags&RegexMultiline != 0 {
			node = &regexCaretNode{unixLines: (c.flags & RegexUnixLines) != 0}
		} else {
			node = &regexBeginNode{}
		}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, false, nil

	case '$':
		c.pos++
		node := &regexDollarNode{
			multiline: (c.flags & RegexMultiline) != 0,
			unixLines: (c.flags & RegexUnixLines) != 0,
		}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, false, nil

	case '[':
		pred, err := c.parseCharClass()
		if err != nil {
			return regexSubGraph{}, false, err
		}
		node := &regexCharPredNode{pred: pred}
		return regexSubGraph{head: node, tail: node, minLen: 1, maxLen: 1, charPred: pred}, false, nil

	case '(':
		return c.parseGroup()

	case '\\':
		sg, err := c.parseEscapeOutsideClass()
		return sg, false, err

	default:
		c.pos++
		pred := makeCharPred(ch, c.flags)
		node := &regexCharPredNode{pred: pred}
		return regexSubGraph{head: node, tail: node, minLen: 1, maxLen: 1, charPred: pred}, false, nil
	}
}

// parseGroup parses (...), (?:...), (?<name>...), (?=...), (?!...), (?<=...), (?<!...), (?>...), (?flags), (?flags:...).
func (c *regexCompiler) parseGroup() (regexSubGraph, bool, *regexSyntaxError) {
	openPos := c.pos
	c.pos++ // consume '('

	if c.pos < len(c.runes) && c.runes[c.pos] == '?' {
		c.pos++ // consume '?'
		if c.pos >= len(c.runes) {
			return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
		}
		next := c.runes[c.pos]
		switch next {
		case ':':
			// Non-capturing group (?:...)
			c.pos++
			savedFlags := c.flags
			sg, err := c.parseExpr(nil)
			c.flags = savedFlags
			if err != nil {
				return regexSubGraph{}, false, err
			}
			if c.peek() != ')' {
				return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
			}
			c.pos++
			return sg, false, nil

		case '=':
			// Positive lookahead (?=...)
			c.pos++
			savedFlags := c.flags
			acc := &regexAcceptNode{}
			sg, err := c.parseExpr(acc)
			c.flags = savedFlags
			if err != nil {
				return regexSubGraph{}, false, err
			}
			if c.peek() != ')' {
				return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
			}
			c.pos++
			node := &regexPosLookaheadNode{cond: sg.head}
			return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, false, nil

		case '!':
			// Negative lookahead (?!...)
			c.pos++
			savedFlags := c.flags
			acc := &regexAcceptNode{}
			sg, err := c.parseExpr(acc)
			c.flags = savedFlags
			if err != nil {
				return regexSubGraph{}, false, err
			}
			if c.peek() != ')' {
				return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
			}
			c.pos++
      node := &regexNegLookaheadNode{cond: sg.head}
			return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, false, nil

		case '>':
			// Atomic group (?>...)
			c.pos++
			slot := c.localPosCount
			c.localPosCount++
			rec := &regexRecordAcceptNode{slot: slot}
			savedFlags := c.flags
			sg, err := c.parseExpr(rec)
			c.flags = savedFlags
			if err != nil {
				return regexSubGraph{}, false, err
			}
			if c.peek() != ')' {
				return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
			}
			c.pos++
      node := &regexAtomicGroupNode{cond: sg.head, accept: rec}
			return regexSubGraph{head: node, tail: node, minLen: sg.minLen, maxLen: sg.maxLen}, false, nil

		case '<':
			c.pos++
			if c.pos >= len(c.runes) {
				return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
			}
			ch2 := c.runes[c.pos]
			if ch2 == '=' || ch2 == '!' {
				// Lookbehind (?<=...) or (?<!...)
				isPos := ch2 == '='
				c.pos++
				savedFlags := c.flags
				acc := &regexLookbehindAcceptNode{}
				sg, err := c.parseExpr(acc)
				c.flags = savedFlags
				if err != nil {
					return regexSubGraph{}, false, err
				}
				if c.peek() != ')' {
					return regexSubGraph{}, false, c.syntaxErrAt("Unclosed group", openPos)
				}
				c.pos++
				if sg.maxLen < 0 {
					return regexSubGraph{}, false, c.syntaxErrAt("Look-behind group does not have an obvious maximum length", openPos)
				}
				var node regexNode
				if isPos {
					node = &regexPosLookbehindNode{cond: sg.head, rmin: sg.minLen, rmax: sg.maxLen}
				} else {
					node = &regexNegLookbehindNode{cond: sg.head, rmin: sg.minLen, rmax: sg.maxLen}
				}
				return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, false, nil
			}
			// Named capturing group (?<name>...)
			name, err := c.parseGroupName()
			if err != nil {
				return regexSubGraph{}, false, err
			}
			if _, exists := c.namedGroups[name]; exists {
				return regexSubGraph{}, false, c.syntaxErrAt("Named capturing group <"+name+"> is already defined", openPos)
			}
			c.capturingGroups++
			groupIdx := c.capturingGroups
      c.namedGroups[name] = groupIdx
			return c.parseCapturingGroupBody(groupIdx, openPos)

		default:
			// Inline flags (?idmsuxU-idmsuxU) or (?idmsuxU-idmsuxU:...)
			savedFlags := c.flags
			if err := c.parseInlineFlags(); err != nil {
				return regexSubGraph{}, false, err
			}
			if c.pos >= len(c.runes) {
				return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
			}
			if c.runes[c.pos] == ')' {
				// Standalone flag modifier — persists for rest of enclosing scope
				c.pos++
				return regexSubGraph{}, true, nil
			}
			if c.runes[c.pos] == ':' {
				c.pos++
				sg, err := c.parseExpr(nil)
				c.flags = savedFlags
				if err != nil {
					return regexSubGraph{}, false, err
				}
				if c.peek() != ')' {
					return regexSubGraph{}, false, c.syntaxErrAt("Unclosed group", openPos)
				}
				c.pos++
				return sg, false, nil
			}
			return regexSubGraph{}, false, c.syntaxErr("Unknown inline modifier")
    }
	}

	// Regular capturing group (...)
	c.capturingGroups++
  groupIdx := c.capturingGroups
  return c.parseCapturingGroupBody(groupIdx, openPos)
}

func (c *regexCompiler) parseCapturingGroupBody(groupIdx int, openPos int) (regexSubGraph, bool, *regexSyntaxError) {
	savedFlags := c.flags
	head := &regexGroupHeadNode{groupIndex: groupIdx}
	tail := &regexGroupTailNode{groupIndex: groupIdx}
	sg, err := c.parseExpr(tail)
	c.flags = savedFlags
	if err != nil {
		return regexSubGraph{}, false, err
	}
	if c.peek() != ')' {
		return regexSubGraph{}, false, c.syntaxErr("Unclosed group")
	}
	c.pos++
	head.setNext(sg.head)
	return regexSubGraph{
		head:   head,
		tail:   tail,
		minLen: sg.minLen,
    maxLen: sg.maxLen,
  }, false, nil
}

func (c *regexCompiler) parseGroupName() (string, *regexSyntaxError) {
	startPos := c.pos
	if c.pos >= len(c.runes) || !isASCIILetter(c.runes[c.pos]) {
		return "", c.syntaxErrAt("capturing group name does not start with a Latin letter", startPos)
	}
	var sb strings.Builder
	for c.pos < len(c.runes) && c.runes[c.pos] != '>' {
		ch := c.runes[c.pos]
		if !isASCIILetter(ch) && !isASCIIDigit(ch) {
			return "", c.syntaxErrAt("named capturing group is missing trailing '>'", c.pos)
		}
		sb.WriteRune(ch)
		c.pos++
	}
	if c.pos >= len(c.runes) || c.runes[c.pos] != '>' {
		return "", c.syntaxErrAt("named capturing group is missing trailing '>'", startPos)
	}
  c.pos++ // consume '>'
  return sb.String(), nil
}

func (c *regexCompiler) parseInlineFlags() *regexSyntaxError {
	adding := true
	for c.pos < len(c.runes) {
		ch := c.runes[c.pos]
		var flag int
		switch ch {
		case 'i':
			flag = RegexCaseInsensitive
		case 'm':
			flag = RegexMultiline
		case 's':
			flag = RegexDotAll
		case 'd':
			flag = RegexUnixLines
		case 'u':
			flag = RegexUnicodeCase
		case 'x':
			flag = RegexComments
		case 'U':
			flag = RegexUnicodeCharacterClass | RegexUnicodeCase
		case '-':
			if !adding {
				return c.syntaxErr("Unknown inline modifier")
			}
			adding = false
			c.pos++
			continue
		case ')', ':':
			return nil
		default:
			return c.syntaxErr("Unknown inline modifier")
		}
		if adding {
			c.flags |= flag
		} else {
			c.flags &^= flag
		}
		c.pos++
  }
  return c.syntaxErr("Unclosed group")
}

// ============================================================================
// Escape Sequences (Outside & Inside Character Classes)
// ============================================================================

func (c *regexCompiler) parseEscapeOutsideClass() (regexSubGraph, *regexSyntaxError) {
	escPos := c.pos
	c.pos++ // consume '\'
	if c.pos >= len(c.runes) {
		return regexSubGraph{}, c.syntaxErrAt("Unexpected internal error", escPos)
	}
  ch := c.runes[c.pos]
	unicodeClass := (c.flags & RegexUnicodeCharacterClass) != 0

	switch ch {
	// Anchors & boundaries
	case 'A':
		c.pos++
		node := &regexBeginNode{}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, nil
	case 'z':
		c.pos++
		node := &regexEndNode{}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, nil
	case 'Z':
		c.pos++
		node := &regexDollarNode{multiline: false, unixLines: (c.flags & RegexUnixLines) != 0}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, nil
	case 'G':
		c.pos++
		node := &regexLastMatchNode{}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, nil
	case 'b':
		c.pos++
		node := &regexBoundNode{isWordBoundary: true, unicodeClass: unicodeClass}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, nil
	case 'B':
		c.pos++
    node := &regexBoundNode{isWordBoundary: false, unicodeClass: unicodeClass}
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: 0}, nil

	// Linebreak \R
	case 'R':
		c.pos++
    node := &regexLineEndingNode{}
		return regexSubGraph{head: node, tail: node, minLen: 1, maxLen: 2}, nil

	// Quoting \Q...\E
	case 'Q':
		c.pos++
		var buf []rune
		for c.pos < len(c.runes) {
			if c.runes[c.pos] == '\\' && c.pos+1 < len(c.runes) && c.runes[c.pos+1] == 'E' {
				c.pos += 2
				break
			}
			buf = append(buf, c.runes[c.pos])
			c.pos++
		}
		if len(buf) == 0 {
			return regexSubGraph{minLen: 0, maxLen: 0}, nil
		}
		if len(buf) == 1 {
			pred := makeCharPred(buf[0], c.flags)
			node := &regexCharPredNode{pred: pred}
			return regexSubGraph{head: node, tail: node, minLen: 1, maxLen: 1, charPred: pred}, nil
		}
		node := &regexSliceNode{
			buffer:      buf,
			caseInsens:  (c.flags & RegexCaseInsensitive) != 0,
			unicodeCase: (c.flags & (RegexUnicodeCase | RegexUnicodeCharacterClass)) != 0,
    }
		return regexSubGraph{head: node, tail: node, minLen: len(buf), maxLen: len(buf)}, nil

	case 'E':
		// Unmatched \E
    c.pos++
		return regexSubGraph{minLen: 0, maxLen: 0}, nil

	// Named backreference \k<name>
	case 'k':
		c.pos++
		if c.pos >= len(c.runes) || c.runes[c.pos] != '<' {
			return regexSubGraph{}, c.syntaxErrAt("\\k is not followed by '<' for named capturing group", escPos)
		}
		c.pos++
		name, err := c.parseGroupName()
		if err != nil {
			return regexSubGraph{}, err
		}
		groupIdx, ok := c.namedGroups[name]
		if !ok {
			return regexSubGraph{}, c.syntaxErrAt("(named capturing group <"+name+"> does not exit)", escPos)
		}
		node := &regexBackRefNode{
			groupIndex:  groupIdx,
			caseInsens:  (c.flags & RegexCaseInsensitive) != 0,
			unicodeCase: (c.flags & (RegexUnicodeCase | RegexUnicodeCharacterClass)) != 0,
    }
		return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: -1}, nil

	// Numbered backreference \1..\9 (and multi-digit)
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		refNum := int(ch - '0')
		c.pos++
		// Java's Pattern.ref() rule: consume additional digits only while refNum*10+d <= capturingGroups
		for c.pos < len(c.runes) && isASCIIDigit(c.runes[c.pos]) {
			nextNum := refNum*10 + int(c.runes[c.pos]-'0')
			if nextNum > c.capturingGroups {
				break
			}
			refNum = nextNum
			c.pos++
		}
		if refNum > c.capturingGroups {
			// In Java, a backreference to a non-existent group never matches.
			fail := &regexAlwaysFailNode{}
			return regexSubGraph{head: fail, tail: fail, minLen: 0, maxLen: 0}, nil
		}
		node := &regexBackRefNode{
			groupIndex:  refNum,
			caseInsens:  (c.flags & RegexCaseInsensitive) != 0,
			unicodeCase: (c.flags & (RegexUnicodeCase | RegexUnicodeCharacterClass)) != 0,
		}
    return regexSubGraph{head: node, tail: node, minLen: 0, maxLen: -1}, nil
	}

	// Predefined character classes & Unicode properties
	if pred, ok, err := c.tryParseClassEscape(); err != nil {
		return regexSubGraph{}, err
	} else if ok {
		node := &regexCharPredNode{pred: pred}
    return regexSubGraph{head: node, tail: node, minLen: 1, maxLen: 1, charPred: pred}, nil
	}

	// Single character escape (\n, \t, \xHH, \uHHHH, \0ooo, \cX, or literal escaped punctuation)
	r, err := c.parseCharEscape()
	if err != nil {
		return regexSubGraph{}, err
	}
	pred := makeCharPred(r, c.flags)
  node := &regexCharPredNode{pred: pred}
  return regexSubGraph{head: node, tail: node, minLen: 1, maxLen: 1, charPred: pred}, nil
}

type regexAlwaysFailNode struct {
  regexBaseNode
}

func (n *regexAlwaysFailNode) match(m *regexMatcherState, i int, seq []rune) bool {
  return false
}

// tryParseClassEscape checks for \d, \D, \s, \S, \w, \W, \h, \H, \v, \V, \p{...}, \P{...}.
// Assumes '\' has already been consumed and c.pos points to the char after '\'.
func (c *regexCompiler) tryParseClassEscape() (func(rune) bool, bool, *regexSyntaxError) {
  ch := c.runes[c.pos]
	unicodeClass := (c.flags & RegexUnicodeCharacterClass) != 0

	switch ch {
	case 'd':
		c.pos++
		if unicodeClass {
			return unicode.IsDigit, true, nil
		}
		return isASCIIDigit, true, nil
	case 'D':
		c.pos++
		if unicodeClass {
			return func(r rune) bool { return !unicode.IsDigit(r) }, true, nil
		}
		return func(r rune) bool { return !isASCIIDigit(r) }, true, nil
	case 's':
		c.pos++
		if unicodeClass {
			return isUnicodeSpace, true, nil
		}
		return isASCIISpace, true, nil
	case 'S':
		c.pos++
		if unicodeClass {
			return func(r rune) bool { return !isUnicodeSpace(r) }, true, nil
		}
		return func(r rune) bool { return !isASCIISpace(r) }, true, nil
	case 'w':
		c.pos++
		return func(r rune) bool { return isWordRune(r, unicodeClass) }, true, nil
	case 'W':
		c.pos++
		return func(r rune) bool { return !isWordRune(r, unicodeClass) }, true, nil
	case 'h':
		c.pos++
		return isHorizontalSpace, true, nil
	case 'H':
		c.pos++
		return func(r rune) bool { return !isHorizontalSpace(r) }, true, nil
	case 'v':
		c.pos++
		return isVerticalSpace, true, nil
	case 'V':
		c.pos++
		return func(r rune) bool { return !isVerticalSpace(r) }, true, nil
	case 'p', 'P':
		negate := ch == 'P'
		propPos := c.pos
		c.pos++
		var name string
		if c.pos < len(c.runes) && c.runes[c.pos] == '{' {
			c.pos++
			start := c.pos
			for c.pos < len(c.runes) && c.runes[c.pos] != '}' {
				c.pos++
			}
			if c.pos >= len(c.runes) {
				return nil, false, c.syntaxErrAt("Unclosed character family", propPos)
			}
			name = string(c.runes[start:c.pos])
			c.pos++ // consume '}'
		} else if c.pos < len(c.runes) {
			name = string(c.runes[c.pos])
			c.pos++
		} else {
			return nil, false, c.syntaxErrAt("Unclosed character family", propPos)
		}
		pred, ok := lookupPropertyPred(name, c.flags)
		if !ok {
			return nil, false, c.syntaxErrAt("Unknown character property name {"+name+"}", propPos)
		}
		if negate {
			return func(r rune) bool { return !pred(r) }, true, nil
		}
		return pred, true, nil
  }
  return nil, false, nil
}

// parseCharEscape parses a single escaped character after '\'.
func (c *regexCompiler) parseCharEscape() (rune, *regexSyntaxError) {
	escPos := c.pos
	ch := c.runes[c.pos]
	c.pos++
	switch ch {
	case 't':
		return '\t', nil
	case 'n':
		return '\n', nil
	case 'r':
		return '\r', nil
	case 'f':
		return '\f', nil
	case 'a':
		return '\a', nil
	case 'e':
		return 0x1B, nil
	case '0':
		// Octal escape \0n, \0nn, \0mnn (0 <= m <= 3)
		if c.pos >= len(c.runes) || c.runes[c.pos] < '0' || c.runes[c.pos] > '7' {
			return 0, c.syntaxErrAt("Illegal octal escape sequence", escPos)
		}
		val := int(c.runes[c.pos] - '0')
		c.pos++
		if c.pos < len(c.runes) && c.runes[c.pos] >= '0' && c.runes[c.pos] <= '7' {
			val = val*8 + int(c.runes[c.pos]-'0')
			c.pos++
			if val <= 037 && c.pos < len(c.runes) && c.runes[c.pos] >= '0' && c.runes[c.pos] <= '7' {
				val = val*8 + int(c.runes[c.pos]-'0')
				c.pos++
			}
		}
		return rune(val), nil
	case 'x':
		// \xHH or \x{H...}
		if c.pos < len(c.runes) && c.runes[c.pos] == '{' {
			c.pos++
			val := 0
			digits := 0
			for c.pos < len(c.runes) && c.runes[c.pos] != '}' {
				hv := hexVal(c.runes[c.pos])
				if hv < 0 {
					return 0, c.syntaxErrAt("Illegal hexadecimal escape sequence", escPos)
				}
				val = val*16 + hv
				if val > unicode.MaxRune {
					return 0, c.syntaxErrAt("Hexadecimal codepoint is too big", escPos)
				}
				digits++
				c.pos++
			}
			if digits == 0 || c.pos >= len(c.runes) || c.runes[c.pos] != '}' {
				return 0, c.syntaxErrAt("Unclosed hexadecimal escape sequence", escPos)
			}
			c.pos++
			return rune(val), nil
		}
		if c.pos+2 > len(c.runes) {
			return 0, c.syntaxErrAt("Illegal hexadecimal escape sequence", escPos)
		}
		h1 := hexVal(c.runes[c.pos])
		h2 := hexVal(c.runes[c.pos+1])
		if h1 < 0 || h2 < 0 {
			return 0, c.syntaxErrAt("Illegal hexadecimal escape sequence", escPos)
		}
		c.pos += 2
		return rune(h1*16 + h2), nil
	case 'u':
		// \uHHHH
		if c.pos+4 > len(c.runes) {
			return 0, c.syntaxErrAt("Illegal Unicode escape sequence", escPos)
		}
		val := 0
		for k := 0; k < 4; k++ {
			hv := hexVal(c.runes[c.pos+k])
			if hv < 0 {
				return 0, c.syntaxErrAt("Illegal Unicode escape sequence", escPos)
			}
			val = val*16 + hv
		}
		c.pos += 4
		return rune(val), nil
	case 'c':
		// Control character \cX
		if c.pos >= len(c.runes) {
			return 0, c.syntaxErrAt("Illegal control escape sequence", escPos)
		}
		ctrl := c.runes[c.pos]
		c.pos++
		return ctrl ^ 64, nil
	default:
		// In Java, escaping an ASCII letter that isn't a recognized escape is a PatternSyntaxException
		if isASCIILetter(ch) {
			return 0, c.syntaxErrAt("Illegal/unsupported escape sequence", escPos)
		}
    return ch, nil
  }
}

// ============================================================================
// Character Class Parser ([...], [^...], ranges, nested unions & && intersections)
// ============================================================================

func (c *regexCompiler) parseCharClass() (func(rune) bool, *regexSyntaxError) {
  openPos := c.pos
	c.pos++ // consume '['

	negate := false
	if c.pos < len(c.runes) && c.runes[c.pos] == '^' {
		negate = true
    c.pos++
	}

  var lhs func(rune) bool
	firstInClass := true

	for c.pos < len(c.runes) {
		ch := c.runes[c.pos]
		if ch == ']' && !firstInClass {
			c.pos++ // consume ']'
			if lhs == nil {
				return nil, c.syntaxErrAt("Empty character class", openPos)
			}
			if negate {
				inner := lhs
				return func(r rune) bool { return !inner(r) }, nil
			}
			return lhs, nil
    }
		firstInClass = false

		// Intersection &&
		if ch == '&' && c.pos+1 < len(c.runes) && c.runes[c.pos+1] == '&' {
			c.pos += 2
			var rhs func(rune) bool
			for c.pos < len(c.runes) && c.runes[c.pos] != ']' {
				if c.runes[c.pos] == '&' && c.pos+1 < len(c.runes) && c.runes[c.pos+1] == '&' {
					break
				}
				var itemPred func(rune) bool
				var err *regexSyntaxError
				if c.runes[c.pos] == '[' {
					itemPred, err = c.parseCharClass()
				} else {
					itemPred, err = c.parseClassRangeOrItem()
				}
				if err != nil {
					return nil, err
				}
				rhs = unionPred(rhs, itemPred)
			}
			if rhs != nil {
				if lhs == nil {
					lhs = rhs
				} else {
					a, b := lhs, rhs
					lhs = func(r rune) bool { return a(r) && b(r) }
				}
			}
      continue
		}

		// Nested character class [...]
		if ch == '[' {
			nested, err := c.parseCharClass()
			if err != nil {
				return nil, err
			}
			lhs = unionPred(lhs, nested)
      continue
		}

		itemPred, err := c.parseClassRangeOrItem()
		if err != nil {
			return nil, err
		}
    lhs = unionPred(lhs, itemPred)
	}

  return nil, c.syntaxErrAt("Unclosed character class", openPos)
}

func unionPred(a, b func(rune) bool) func(rune) bool {
	if a == nil {
		return b
	}
	if b == nil {
		return a
  }
  return func(r rune) bool { return a(r) || b(r) }
}

func (c *regexCompiler) parseClassRangeOrItem() (func(rune) bool, *regexSyntaxError) {
	itemPos := c.pos
	ch, pred, err := c.parseSingleClassItem()
	if err != nil {
		return nil, err
	}
	if pred != nil {
    return pred, nil
	}

	// Check for range a-z (where '-' is not immediately before ']' or '[')
	if c.pos < len(c.runes) && c.runes[c.pos] == '-' &&
		c.pos+1 < len(c.runes) && c.runes[c.pos+1] != ']' && c.runes[c.pos+1] != '[' {
		c.pos++ // consume '-'
		endCh, endPred, err := c.parseSingleClassItem()
		if err != nil {
			return nil, err
		}
		if endPred != nil {
			return nil, c.syntaxErrAt("Illegal character range", itemPos)
		}
		if endCh < ch {
			return nil, c.syntaxErrAt("Illegal character range", itemPos)
		}
    return makeRangePred(ch, endCh, c.flags), nil
	}

  return makeCharPred(ch, c.flags), nil
}

// parseSingleClassItem returns either (rune, nil, nil) for a single char,
// or (0, pred, nil) for a class escape like \d, \p{...}, or \Q...\E.
func (c *regexCompiler) parseSingleClassItem() (rune, func(rune) bool, *regexSyntaxError) {
	ch := c.runes[c.pos]
	if ch != '\\' {
		c.pos++
		return ch, nil, nil
	}
	escPos := c.pos
	c.pos++ // consume '\'
	if c.pos >= len(c.runes) {
		return 0, nil, c.syntaxErrAt("Unclosed character class", escPos)
	}
	if c.runes[c.pos] == 'Q' {
		c.pos++
		var quoted []rune
		for c.pos < len(c.runes) {
			if c.runes[c.pos] == '\\' && c.pos+1 < len(c.runes) && c.runes[c.pos+1] == 'E' {
				c.pos += 2
				break
			}
			quoted = append(quoted, c.runes[c.pos])
			c.pos++
		}
		var p func(rune) bool
		for _, qr := range quoted {
			p = unionPred(p, makeCharPred(qr, c.flags))
		}
		if p == nil {
			p = func(rune) bool { return false }
		}
		return 0, p, nil
	}
	if pred, ok, err := c.tryParseClassEscape(); err != nil {
		return 0, nil, err
	} else if ok {
		return 0, pred, nil
	}
	r, err := c.parseCharEscape()
	if err != nil {
		return 0, nil, err
  }
  return r, nil, nil
}
