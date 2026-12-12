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
	"strings"
)

func InsertPipesInTheMiddle(input string) string {
	var output strings.Builder
	re := regexp.MustCompile(`\s+`)
	words := strings.Fields(input)
	spaces := re.FindAllString(input, -1)

	for i := 0; i < len(words); i++ {
		if i < len(spaces) {
			middle := (len(spaces[i]) / 2) - 1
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
