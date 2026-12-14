package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

type span struct{ start, end int }

var (
	goDirective = regexp.MustCompile(`^//([a-z0-9]+:[a-z]|line |export |extern |nolint)|^// \+build |^// Code generated .* DO NOT EDIT\.$`)
	jsDirective = regexp.MustCompile(`^/\*!|@license|@preserve|eslint-|@ts-|prettier-ignore|c8 ignore|istanbul ignore|webpackChunkName|@vite-ignore`)
)

func main() {
	dryRun := flag.Bool("n", false, "report what would change without writing")
	flag.Parse()
	files := flag.Args()
	if len(files) == 0 {
		out, err := exec.Command("git", "ls-files", "*.go", "*.js", "*.mjs", "*.cjs").Output()
		if err != nil {
			fail("git ls-files: %v", err)
		}
		files = strings.Fields(string(out))
	}
	changed, removed := 0, 0
	for _, name := range files {
		if strings.Contains(name, "node_modules/") || strings.HasPrefix(name, "scripts/strip-comments/") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			fail("%s: %v", name, err)
		}
		var spans []span
		if strings.HasSuffix(name, ".go") {
			if bytes.Contains(src, []byte(`import "C"`)) {
				fmt.Fprintf(os.Stderr, "skip %s: cgo preamble lives in comments\n", name)
				continue
			}
			spans, err = goComments(name, src)
		} else {
			spans, err = jsComments(src)
		}
		if err != nil {
			fail("%s: %v", name, err)
		}
		if len(spans) == 0 {
			continue
		}
		out := strip(src, spans)
		if strings.HasSuffix(name, ".go") {
			if out, err = format.Source(out); err != nil {
				fail("%s: stripped source no longer parses: %v", name, err)
			}
		}
		if bytes.Equal(out, src) {
			continue
		}
		changed++
		removed += len(spans)
		fmt.Printf("%4d  %s\n", len(spans), name)
		if !*dryRun {
			if err := os.WriteFile(name, out, 0o644); err != nil {
				fail("%s: %v", name, err)
			}
		}
	}
	fmt.Printf("%d comments removed from %d files\n", removed, changed)
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "strip-comments: "+f+"\n", a...)
	os.Exit(1)
}

func goComments(name string, src []byte) ([]span, error) {
	fset := token.NewFileSet()
	file := fset.AddFile(name, -1, len(src))
	var errs scanner.ErrorList
	var s scanner.Scanner
	s.Init(file, src, func(p token.Position, msg string) { errs.Add(p, msg) }, scanner.ScanComments)
	var spans []span
	for {
		pos, tok, _ := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.COMMENT {
			continue
		}
		start := file.Offset(pos)
		end := commentEnd(src, start)
		if goDirective.Match(src[start:end]) {
			continue
		}
		if bytes.HasPrefix(src[start:end], []byte("// Output:")) || bytes.HasPrefix(src[start:end], []byte("// Unordered output:")) {
			return nil, fmt.Errorf("example Output comment at offset %d; strip this file by hand", start)
		}
		spans = append(spans, span{start, end})
	}
	return spans, errs.Err()
}

func commentEnd(src []byte, start int) int {
	if src[start+1] == '/' {
		if i := bytes.IndexByte(src[start:], '\n'); i >= 0 {
			return start + i
		}
		return len(src)
	}
	return start + 2 + bytes.Index(src[start+2:], []byte("*/")) + 2
}

var regexAfterKeyword = map[string]bool{
	"return": true, "typeof": true, "instanceof": true, "in": true, "of": true, "new": true,
	"delete": true, "void": true, "throw": true, "case": true, "do": true, "else": true,
	"yield": true, "await": true,
}

func jsComments(src []byte) ([]span, error) {
	var spans []span
	type last int
	const (
		start last = iota
		operand
		operator
	)
	prev := start
	afterDot := false
	var braces []bool
	i := 0
	if bytes.HasPrefix(src, []byte("#!")) {
		i = bytes.IndexByte(src, '\n')
		if i < 0 {
			return nil, nil
		}
	}
	isIdent := func(c byte) bool {
		return c == '_' || c == '$' || c == '#' || c >= 0x80 || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
	}
	var template func() error
	template = func() error {
		for i++; i < len(src); i++ {
			switch {
			case src[i] == '\\':
				i++
			case src[i] == '`':
				i++
				prev = operand
				return nil
			case src[i] == '$' && i+1 < len(src) && src[i+1] == '{':
				i += 2
				braces = append(braces, true)
				prev = operator
				return nil
			}
		}
		return fmt.Errorf("unterminated template literal")
	}
	for i < len(src) {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			end := i + bytes.IndexByte(src[i:], '\n')
			if end < i {
				end = len(src)
			}
			if !jsDirective.Match(src[i:end]) {
				spans = append(spans, span{i, end})
			}
			i = end
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			j := bytes.Index(src[i+2:], []byte("*/"))
			if j < 0 {
				return nil, fmt.Errorf("unterminated block comment at offset %d", i)
			}
			end := i + 2 + j + 2
			if !jsDirective.Match(src[i:end]) {
				spans = append(spans, span{i, end})
			}
			i = end
		case c == '/' && prev != operand:
			inClass := false
			for i++; ; i++ {
				if i >= len(src) || src[i] == '\n' {
					return nil, fmt.Errorf("unterminated regex near offset %d", i)
				}
				if src[i] == '\\' {
					i++
				} else if src[i] == '[' {
					inClass = true
				} else if src[i] == ']' {
					inClass = false
				} else if src[i] == '/' && !inClass {
					break
				}
			}
			for i++; i < len(src) && isIdent(src[i]); i++ {
			}
			prev = operand
		case c == '"' || c == '\'':
			for i++; i < len(src) && src[i] != c; i++ {
				if src[i] == '\\' {
					i++
				} else if src[i] == '\n' {
					return nil, fmt.Errorf("unterminated string near offset %d", i)
				}
			}
			i++
			prev = operand
		case c == '`':
			if err := template(); err != nil {
				return nil, err
			}
		case c == '{':
			braces = append(braces, false)
			prev = operator
			i++
		case c == '}':
			inTemplate := len(braces) > 0 && braces[len(braces)-1]
			if len(braces) > 0 {
				braces = braces[:len(braces)-1]
			}
			if inTemplate {
				i--
				if err := template(); err != nil {
					return nil, err
				}
			} else {
				prev = operator
				i++
			}
		case isIdent(c):
			j := i
			for j < len(src) && (isIdent(src[j]) || c >= '0' && c <= '9' && src[j] == '.') {
				j++
			}
			word := string(src[i:j])
			if regexAfterKeyword[word] && !afterDot {
				prev = operator
			} else {
				prev = operand
			}
			afterDot = false
			i = j
			continue
		case c == ')' || c == ']':
			prev = operand
			i++
		case (c == '+' || c == '-') && i+1 < len(src) && src[i+1] == c:
			i += 2
		default:
			prev = operator
			i++
		}
		afterDot = c == '.'
	}
	return spans, nil
}

func strip(src []byte, spans []span) []byte {
	sort.Slice(spans, func(a, b int) bool { return spans[a].start < spans[b].start })
	var out bytes.Buffer
	at := 0
	for _, s := range spans {
		lineStart := bytes.LastIndexByte(src[:s.start], '\n') + 1
		lineEnd := len(src)
		if j := bytes.IndexByte(src[s.end:], '\n'); j >= 0 {
			lineEnd = s.end + j
		}
		codeBefore := len(bytes.TrimSpace(src[lineStart:s.start])) > 0
		codeAfter := len(bytes.TrimSpace(src[s.end:lineEnd])) > 0
		if !codeBefore && !codeAfter && lineStart >= at {
			out.Write(src[at:lineStart])
			at = min(lineEnd+1, len(src))
			if openedOrBlank(out.Bytes()) {
				at = skipBlankLines(src, at)
			}
			if endsInBlankLine(out.Bytes()) && closesBlock(src[at:]) {
				out.Truncate(len(bytes.TrimRight(out.Bytes(), " \t")) - 1)
			}
			continue
		}
		cut := s.start
		for cut > at && (src[cut-1] == ' ' || src[cut-1] == '\t') {
			cut--
		}
		out.Write(src[at:cut])
		at = s.end
		switch {
		case codeAfter && bytes.IndexByte(src[s.start:s.end], '\n') >= 0:
			out.WriteByte('\n')
		case codeAfter && codeBefore:
			out.WriteByte(' ')
		}
	}
	out.Write(src[at:])
	return out.Bytes()
}

func openedOrBlank(out []byte) bool {
	if len(bytes.TrimSpace(out)) == 0 || endsInBlankLine(out) {
		return true
	}
	line := bytes.TrimSpace(out[bytes.LastIndexByte(out[:len(out)-1], '\n')+1:])
	return bytes.HasSuffix(line, []byte("{")) || bytes.HasSuffix(line, []byte("(")) || bytes.HasSuffix(line, []byte("["))
}

func endsInBlankLine(out []byte) bool {
	t := bytes.TrimRight(out, " \t")
	return len(t) >= 2 && t[len(t)-1] == '\n' && t[len(t)-2] == '\n'
}

func closesBlock(rest []byte) bool {
	t := bytes.TrimLeft(rest, " \t")
	return len(t) > 0 && (t[0] == '}' || t[0] == ')' || t[0] == ']')
}

func skipBlankLines(src []byte, at int) int {
	for at < len(src) {
		j := bytes.IndexByte(src[at:], '\n')
		if j < 0 || len(bytes.TrimSpace(src[at:at+j])) > 0 {
			return at
		}
		at += j + 1
	}
	return at
}
