package gocloc

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func InsertPipesInTheMiddle(input string) string {
	var output strings.Builder
	re := regexp.MustCompile(`\s+`)
	words := strings.Fields(input)
	spaces := re.FindAllString(input, -1)

	for i := 0; i < len(words); i++ {
		if i < len(spaces) {
			// A single separating space leaves no room for padding.
			middle := max((len(spaces[i])/2)-1, 0)
			output.WriteString(words[i] + strings.Repeat(" ", middle) + "|" + strings.Repeat(" ", middle))
		} else {
			output.WriteString(words[i] + " |")
		}
	}

	return output.String()
}

func trimBOM(line string) string {
	l := len(line)
	if l >= 3 {
		if line[0] == 0xef && line[1] == 0xbb && line[2] == 0xbf {
			trimLine := line[3:]
			return trimLine
		}
	}
	return line
}

func containsComment(line string, multiLines [][]string) bool {
	for _, comments := range multiLines {
		for _, comm := range comments {
			if strings.Contains(line, comm) {
				return true
			}
		}
	}
	return false
}

// stringScanner finds the string literals of one line.
type stringScanner struct {
	line     string
	language *Language
	unclosed []string // closing delimiters that are not in the rest of the line
}

// literalLen returns the length of the string literal that starts at line[pos].
// It returns 0 if there is none, or if the literal does not end on this line.
func (s *stringScanner) literalLen(pos int) int {
	quote := s.line[pos]
	if quote != '"' && quote != '\'' && quote != '`' {
		return 0
	}
	for _, ml := range s.language.multiLines {
		// for example the docstrings of Python
		if ml[0] != "" && strings.HasPrefix(s.line[pos:], ml[0]) {
			return 0
		}
	}

	isRaw := strings.IndexByte(s.language.rawQuotes, quote) >= 0
	if !isRaw && strings.IndexByte(s.language.quotes, quote) < 0 {
		if quote == '\'' {
			return charLiteralLen(s.line[pos:])
		}
		return 0
	}
	end := s.line[pos : pos+1]
	for _, prefix := range s.language.rawPrefixes {
		if strings.HasSuffix(s.line[:pos], prefix) {
			isRaw = true
			// r#"..."# in Rust ends with as many "#" as it starts with
			if n := strings.Count(prefix, "#"); n > 0 {
				end += strings.Repeat("#", n)
			}
		}
	}
	if slices.Contains(s.unclosed, end) {
		return 0
	}

	for i := pos + 1; i < len(s.line); i++ {
		if s.line[i] == '\\' && !isRaw {
			i++ // escaped character
			continue
		}
		if !strings.HasPrefix(s.line[i:], end) {
			continue
		}
		if isRaw && len(end) == 1 && i+1 < len(s.line) && s.line[i+1] == quote {
			i++ // a doubled quote stands for the quote itself
			continue
		}
		if quote == '\'' && !isSingleQuoted(s.line, pos, i) {
			return 0
		}
		return i + len(end) - pos
	}
	s.unclosed = append(s.unclosed, end)
	return 0
}

// charLiteralLen returns the length of the literal of a single character at the start of s,
// like '"' or '\n'. It returns 0 for other uses of "'", like the lifetime 'a in Rust.
func charLiteralLen(s string) int {
	_, size := utf8.DecodeRuneInString(s[1:])
	end := 1 + size
	if strings.HasPrefix(s, `'\`) {
		_, size = utf8.DecodeRuneInString(s[2:])
		end = 2 + size
		// the digits of an escape like '\x41' or '\u{1F600}'
		for end < len(s) && (s[end] == '{' || s[end] == '}' || isAlnum(s[end])) {
			end++
		}
	}
	if end < len(s) && s[end] == '\'' {
		return end + 1
	}
	return 0
}

func isAlnum(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// isSingleQuoted tells a literal like '/*' from an apostrophe, as in don't.
func isSingleQuoted(line string, begin, end int) bool {
	if utf8.RuneCountInString(line[begin+1:end]) <= 1 || line[begin+1] == '\\' {
		return true
	}
	prev, _ := utf8.DecodeLastRuneInString(line[:begin])
	return !unicode.IsLetter(prev) && !unicode.IsDigit(prev)
}

func nextRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

// A Go generated code marker must occupy a whole line before any code.
// See https://go.dev/s/generatedcode.
func isGeneratedGo(content []byte) bool {
	content = bytes.TrimPrefix(content, []byte("\ufeff"))
	file := token.NewFileSet().AddFile("", -1, len(content))
	var s scanner.Scanner
	s.Init(file, content, nil, scanner.ScanComments)
	for {
		pos, tok, text := s.Scan()
		if tok != token.COMMENT {
			return false
		}
		rest, ok := strings.CutPrefix(text, "// Code generated ")
		if ok && strings.HasSuffix(rest, " DO NOT EDIT.") && file.PositionFor(pos, false).Column == 1 {
			return true
		}
	}
}

func checkMD5Sum(content []byte, fileCache map[string]struct{}) (ignore bool) {
	// calc md5sum
	hash := md5.Sum(content)
	c := fmt.Sprintf("%x", hash)
	if _, ok := fileCache[c]; ok {
		return true
	}

	fileCache[c] = struct{}{}
	return false
}

func isVCSDir(path string) bool {
	if len(path) > 1 && path[0] == os.PathSeparator {
		path = path[1:]
	}
	vcsDirs := []string{".bzr", ".cvs", ".hg", ".git", ".svn"}
	for _, dir := range vcsDirs {
		if strings.Contains(path, dir) {
			return true
		}
	}
	return false
}

func checkDefaultIgnore(path string, info os.FileInfo, isVCS bool) bool {
	if info.IsDir() {
		// directory is ignored
		return true
	}
	if !isVCS && isVCSDir(path) {
		// vcs file or directory is ignored
		return true
	}

	return false
}

func checkOptionMatch(path string, info os.FileInfo, opts *ClocOptions) bool {
	// check match directory & file options
	targetFile := info.Name()
	if opts.Fullpath {
		targetFile = path
	}

	if opts.ReNotMatch != nil && opts.ReNotMatch.MatchString(targetFile) {
		return false
	}
	if opts.ReMatch != nil && !opts.ReMatch.MatchString(targetFile) {
		return false
	}

	dir := filepath.Dir(path)
	if opts.ReNotMatchDir != nil && opts.ReNotMatchDir.MatchString(dir) {
		return false
	}

	if opts.ReMatchDir != nil && !opts.ReMatchDir.MatchString(dir) {
		return false
	}

	return true
}

// getAllFiles visits each selected file, reusing any bytes read for filtering.
func getAllFiles(paths []string, languages *DefinedLanguages, opts *ClocOptions,
	visit func(path string, lang *Language, content []byte),
) (result map[string]*Language, err error) {
	result = make(map[string]*Language, 0)
	fileCache := make(map[string]struct{})

	for _, root := range paths {
		vcsInRoot := isVCSDir(root)
		err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s\n", err)
				return nil
			}
			if ignore := checkDefaultIgnore(path, info, vcsInRoot); ignore {
				return nil
			}

			// check match & not-match directory
			if match := checkOptionMatch(path, info, opts); !match {
				return nil
			}

			if ext, ok := getFileType(path, opts); ok {
				if targetExt, ok := Exts[ext]; ok {
					// check exclude extension
					if _, ok := opts.ExcludeExts[targetExt]; ok {
						return nil
					}

					if len(opts.IncludeLangs) != 0 {
						if _, ok = opts.IncludeLangs[targetExt]; !ok {
							return nil
						}
					}

					var content []byte
					checkGenerated := opts.ExcludeGenerated && targetExt == "Go"
					if checkGenerated || !opts.SkipDuplicated {
						content, err = os.ReadFile(path)
						if err != nil {
							return nil
						}
					}
					if checkGenerated && isGeneratedGo(content) {
						return nil
					}
					if !opts.SkipDuplicated && checkMD5Sum(content, fileCache) {
						if opts.Debug {
							fmt.Printf("[ignore=%v] find same md5\n", path)
						}
						return nil
					}

					if _, ok := result[targetExt]; !ok {
						definedLang := NewLanguage(
							languages.Langs[targetExt].Name,
							languages.Langs[targetExt].lineComments,
							languages.Langs[targetExt].multiLines,
						)
						if len(languages.Langs[targetExt].regexLineComments) > 0 {
							definedLang.regexLineComments = languages.Langs[targetExt].regexLineComments
						}
						definedLang.quotes = languages.Langs[targetExt].quotes
						definedLang.rawQuotes = languages.Langs[targetExt].rawQuotes
						definedLang.rawPrefixes = languages.Langs[targetExt].rawPrefixes
						result[targetExt] = definedLang
					}
					result[targetExt].Files = append(result[targetExt].Files, path)
					visit(path, result[targetExt], content)
				}
			}
			return nil
		})
	}
	return
}
