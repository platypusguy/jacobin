/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"sync"
	"testing"
)

func mustCompile(t *testing.T, pattern string, flags int) *compiledRegexPattern {
	t.Helper()
	p, err := compileRegexPattern(pattern, flags)
	if err != nil {
		t.Fatalf("compileRegexPattern(%q, %d) failed unexpectedly: %v", pattern, flags, err)
	}
	return p
}

func TestRegexEngine_LiteralsAndAnchors(t *testing.T) {
	p := mustCompile(t, `^hello\s+world$`, 0)
	if !newRegexMatcherState(p, "hello   world").matches() {
		t.Fatalf("expected match")
	}
	if newRegexMatcherState(p, "hello world!").matches() {
		t.Fatalf("expected non-match")
	}

	// Multiline ^ and $
	pm := mustCompile(t, `^line\d+$`, RegexMultiline)
	ms := newRegexMatcherState(pm, "first\nline1\nline2\nlast")
	var found []string
	for ms.find() {
		found = append(found, string(ms.text[ms.first:ms.last]))
	}
	if len(found) != 2 || found[0] != "line1" || found[1] != "line2" {
		t.Fatalf("expected [line1 line2], got %v", found)
	}

	// \A, \z, \Z, \b, \B, \G
	pb := mustCompile(t, `\bcat\b`, 0)
	if !newRegexMatcherState(pb, "the cat sat").find() {
		t.Fatalf("expected word boundary match")
	}
	if newRegexMatcherState(pb, "concatenate").find() {
		t.Fatalf("did not expect word boundary match in concatenate")
	}

	pg := mustCompile(t, `\G\w`, 0)
	mg := newRegexMatcherState(pg, "ab cd")
	var gMatches []string
	for mg.find() {
		gMatches = append(gMatches, string(mg.text[mg.first:mg.last]))
	}
	if len(gMatches) != 2 || gMatches[0] != "a" || gMatches[1] != "b" {
		t.Fatalf("expected [a b] for \\G, got %v", gMatches)
	}
}

func TestRegexEngine_Backreferences(t *testing.T) {
	// Numbered backreference
	p := mustCompile(t, `\b(\w+)\s+\1\b`, 0)
	m := newRegexMatcherState(p, "this is is a test")
	if !m.find() {
		t.Fatalf("expected backreference match")
	}
	if got := string(m.text[m.first:m.last]); got != "is is" {
		t.Fatalf("expected 'is is', got %q", got)
	}

	// Case-insensitive backreference
	pi := mustCompile(t, `(\w+)-\1`, RegexCaseInsensitive)
	if !newRegexMatcherState(pi, "Hello-HELLO").matches() {
		t.Fatalf("expected case-insensitive backreference match")
	}

	// Named capturing group and named backreference
	pn := mustCompile(t, `<(?<tag>[a-z]+)>.*?</\k<tag>>`, 0)
	mn := newRegexMatcherState(pn, "<b>hello</b>")
	if !mn.matches() {
		t.Fatalf("expected named backreference match")
	}
	if pn.namedGroups["tag"] != 1 {
		t.Fatalf("expected named group 'tag' at index 1, got %d", pn.namedGroups["tag"])
	}
	if got := string(mn.text[mn.groups[2]:mn.groups[3]]); got != "b" {
		t.Fatalf("expected group 1 'b', got %q", got)
	}
}

func TestRegexEngine_Lookaround(t *testing.T) {
	// Positive lookahead
	pla := mustCompile(t, `\w+(?=\d+)`, 0)
	m := newRegexMatcherState(pla, "abc123")
	if !m.find() || string(m.text[m.first:m.last]) != "abc12" {
		t.Fatalf("expected greedy \\w+(?=\\d+) to match 'abc12', got %q", string(m.text[m.first:m.last]))
	}

	// Negative lookahead
	nla := mustCompile(t, `foo(?!bar)`, 0)
	if newRegexMatcherState(nla, "foobar").find() {
		t.Fatalf("did not expect foo(?!bar) to match foobar")
	}
	if !newRegexMatcherState(nla, "foobaz").find() {
		t.Fatalf("expected foo(?!bar) to match foobaz")
	}

	// Positive lookbehind (fixed and variable bounded length)
	plb := mustCompile(t, `(?<=a|ab)c`, 0)
	if !newRegexMatcherState(plb, "ac").find() {
		t.Fatalf("expected (?<=a|ab)c to match ac")
	}
	if !newRegexMatcherState(plb, "abc").find() {
		t.Fatalf("expected (?<=a|ab)c to match abc")
	}
	if newRegexMatcherState(plb, "xc").find() {
		t.Fatalf("did not expect (?<=a|ab)c to match xc")
	}

	// Negative lookbehind
	nlb := mustCompile(t, `(?<!not )good`, 0)
	if newRegexMatcherState(nlb, "not good").find() {
		t.Fatalf("did not expect (?<!not )good to match 'not good'")
	}
	if !newRegexMatcherState(nlb, "very good").find() {
		t.Fatalf("expected (?<!not )good to match 'very good'")
	}

	// Unbounded lookbehind must fail compilation
	if _, err := compileRegexPattern(`(?<=a+)b`, 0); err == nil {
		t.Fatalf("expected syntax error for unbounded lookbehind")
	}
}

func TestRegexEngine_QuantifiersAndAtomicGroups(t *testing.T) {
	// Greedy vs reluctant vs possessive on single char
	pg := mustCompile(t, `a+a`, 0)
	if !newRegexMatcherState(pg, "aaa").matches() {
		t.Fatalf("greedy a+a should match aaa")
	}
	pp := mustCompile(t, `a++a`, 0)
	if newRegexMatcherState(pp, "aaa").matches() {
		t.Fatalf("possessive a++a must NOT match aaa")
	}

	pr := mustCompile(t, `<.*?>`, 0)
	mr := newRegexMatcherState(pr, "<a><b>")
	if !mr.find() || string(mr.text[mr.first:mr.last]) != "<a>" {
		t.Fatalf("reluctant <.*?> should match '<a>'")
	}

	// Backtracking into alternation inside group loop
	pAltLoop := mustCompile(t, `(a|ab)+c`, 0)
	if !newRegexMatcherState(pAltLoop, "abc").matches() {
		t.Fatalf("(a|ab)+c must match abc via backtracking")
	}

	// Atomic group prevents backtracking into alternation
	pAtomic := mustCompile(t, `(?>a|ab)c`, 0)
	if newRegexMatcherState(pAtomic, "abc").matches() {
		t.Fatalf("(?>a|ab)c must NOT match abc")
	}
	if !newRegexMatcherState(pAtomic, "ac").matches() {
		t.Fatalf("(?>a|ab)c should match ac")
	}

	// Possessive group quantifier
	pPossGrp := mustCompile(t, `(a|ab)++c`, 0)
	if newRegexMatcherState(pPossGrp, "abc").matches() {
		t.Fatalf("(a|ab)++c must NOT match abc")
	}

	// Zero-width loop termination
	pZero := mustCompile(t, `(a*)*b`, 0)
	if !newRegexMatcherState(pZero, "aaab").matches() {
		t.Fatalf("(a*)*b should match aaab")
	}
	if newRegexMatcherState(pZero, "aaa").matches() {
		t.Fatalf("(a*)*b should not match aaa")
	}

	// Exact brace quantifiers
	pBrace := mustCompile(t, `a{2,4}`, 0)
	if newRegexMatcherState(pBrace, "a").matches() {
		t.Fatalf("a{2,4} should not match 'a'")
	}
	if !newRegexMatcherState(pBrace, "aaa").matches() {
		t.Fatalf("a{2,4} should match 'aaa'")
	}
	if newRegexMatcherState(pBrace, "aaaaa").matches() {
		t.Fatalf("a{2,4} should not match 'aaaaa'")
	}
}

func TestRegexEngine_SharedPatternMatcherLocalState(t *testing.T) {
	pAtomic := mustCompile(t, `(?>a|ab)c`, 0)
	pPossessive := mustCompile(t, `(a|ab)++c`, 0)

	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if !newRegexMatcherState(pAtomic, "ac").matches() || newRegexMatcherState(pAtomic, "abc").matches() {
					t.Errorf("atomic group matcher state leaked between matches")
					return
				}
				if !newRegexMatcherState(pPossessive, "ac").matches() || newRegexMatcherState(pPossessive, "abc").matches() {
					t.Errorf("possessive matcher state leaked between matches")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestRegexEngine_CharClassesAndProperties(t *testing.T) {
	// Nested union, intersection, subtraction
	pSub := mustCompile(t, `[a-z&&[^aeiou]]+`, 0)
	if !newRegexMatcherState(pSub, "bcdfg").matches() {
		t.Fatalf("expected consonant match")
	}
	if newRegexMatcherState(pSub, "abc").matches() {
		t.Fatalf("did not expect vowel match")
	}

	pInter := mustCompile(t, `[a-z&&[def]]`, 0)
	if !newRegexMatcherState(pInter, "e").matches() {
		t.Fatalf("expected 'e' to match intersection")
	}
	if newRegexMatcherState(pInter, "a").matches() {
		t.Fatalf("did not expect 'a' to match intersection")
	}

	// POSIX & Unicode properties
	pPosix := mustCompile(t, `\p{Upper}\p{Lower}+\p{Digit}+`, 0)
	if !newRegexMatcherState(pPosix, "Hello123").matches() {
		t.Fatalf("expected POSIX property match")
	}
	pUni := mustCompile(t, `\p{Lu}\p{Ll}+`, 0)
	if !newRegexMatcherState(pUni, "Привет").matches() {
		t.Fatalf("expected Unicode category match")
	}

	// Escapes: \xHH, \x{H...}, \uHHHH, \0ooo, \Q...\E, \R
	pEsc := mustCompile(t, `\x41\u0042\0103\Q[a-z]+\E`, 0)
	if !newRegexMatcherState(pEsc, "ABC[a-z]+").matches() {
		t.Fatalf("expected escape sequence match")
	}
	pLine := mustCompile(t, `a\Rb`, 0)
	if !newRegexMatcherState(pLine, "a\r\nb").matches() || !newRegexMatcherState(pLine, "a\nb").matches() {
		t.Fatalf("expected \\R to match CRLF and LF")
	}
}

func TestRegexEngine_FlagsAndInlineModifiers(t *testing.T) {
	// DOTALL
	pDot := mustCompile(t, `a.b`, 0)
	if newRegexMatcherState(pDot, "a\nb").matches() {
		t.Fatalf("dot without DOTALL should not match newline")
	}
	pDotAll := mustCompile(t, `a.b`, RegexDotAll)
	if !newRegexMatcherState(pDotAll, "a\nb").matches() {
		t.Fatalf("dot with DOTALL should match newline")
	}

	// COMMENTS
	pComments := mustCompile(t, `
		\d+   # digits
		-     # hyphen
		[a-z]+ # letters
	`, RegexComments)
	if !newRegexMatcherState(pComments, "123-abc").matches() {
		t.Fatalf("COMMENTS mode failed")
	}

	// LITERAL
	pLit := mustCompile(t, `a+b*(c)`, RegexLiteral)
	if !newRegexMatcherState(pLit, "a+b*(c)").matches() {
		t.Fatalf("LITERAL mode should match literal metacharacters")
	}
	if newRegexMatcherState(pLit, "aaabc").matches() {
		t.Fatalf("LITERAL mode should not interpret metacharacters")
	}

	// Inline flags (?i:...) and (?-i:...)
	pInline := mustCompile(t, `(?i:abc)DEF`, 0)
	if !newRegexMatcherState(pInline, "AbCDEF").matches() {
		t.Fatalf("expected inline (?i:abc)DEF to match AbCDEF")
	}
	if newRegexMatcherState(pInline, "AbCdef").matches() {
		t.Fatalf("did not expect inline (?i:abc)DEF to match AbCdef")
	}

	// Standalone inline flags inside groups must not affect following expressions.
	for _, tc := range []struct {
		pattern string
		text    string
	}{
		{`(?:(?i)a)B`, "Ab"},
		{`(?=(?i)a.)A`, "aY"},
		{`(?!(?i)x.)A`, "aY"},
		{`(?>(?i)a)B`, "Ab"},
		{`(?<=(?i)a)B`, "ab"},
		{`(?<!(?i)x)B`, "ab"},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			if newRegexMatcherState(mustCompile(t, tc.pattern, 0), tc.text).find() {
				t.Errorf("inline flags escaped their group: pattern %q matched %q", tc.pattern, tc.text)
			}
		})
	}
}

func TestRegexEngine_SyntaxErrors(t *testing.T) {
	invalid := []string{
		`(abc`,
		`abc)`,
		`[abc`,
		`*abc`,
		`+abc`,
		`?abc`,
		`a{5,2}`,
		`[z-a]`,
		`(?<1bad>a)`,
		`(?<a>x)(?<a>y)`,
		`\p{NoSuchProperty}`,
		`(?<=a*)b`,
		`\q`,
	}
	for _, pat := range invalid {
		if _, err := compileRegexPattern(pat, 0); err == nil {
			t.Errorf("expected PatternSyntaxException for invalid pattern %q", pat)
		}
	}
}
