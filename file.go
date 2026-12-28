package gocloc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode"
)

// ClocFile is collecting to line count result.
type ClocFile struct {
	Code     int32  `xml:"code,attr" json:"code"`
	Comments int32  `xml:"comment,attr" json:"comment"`
	Blanks   int32  `xml:"blank,attr" json:"blank"`
	Name     string `xml:"name,attr" json:"name"`
	Lang     string `xml:"language,attr" json:"language"`
}

// ClocFiles is gocloc result set.
type ClocFiles []ClocFile

func (cf ClocFiles) SortByName() {
	sortFunc := func(i, j int) bool {
		return cf[i].Name < cf[j].Name
	}
	sort.Slice(cf, sortFunc)
}

func (cf ClocFiles) SortByComments() {
	sortFunc := func(i, j int) bool {
		if cf[i].Comments == cf[j].Comments {
			return cf[i].Code > cf[j].Code
		}
		return cf[i].Comments > cf[j].Comments
	}
	sort.Slice(cf, sortFunc)
}

func (cf ClocFiles) SortByBlanks() {
	sortFunc := func(i, j int) bool {
		if cf[i].Blanks == cf[j].Blanks {
			return cf[i].Code > cf[j].Code
		}
		return cf[i].Blanks > cf[j].Blanks
	}
	sort.Slice(cf, sortFunc)
}

func (cf ClocFiles) SortByCode() {
	sortFunc := func(i, j int) bool {
		return cf[i].Code > cf[j].Code
	}
	sort.Slice(cf, sortFunc)
}

// AnalyzeFile is analyzing file, this function calls AnalyzeReader() inside.
func AnalyzeFile(filename string, language *Language, opts *ClocOptions) *ClocFile {
	fp, err := os.Open(filename)
	if err != nil {
		// ignore error
		return &ClocFile{Name: filename}
	}
	defer fp.Close()

	return AnalyzeReader(filename, language, fp, opts)
}

// AnalyzeReader is analyzing file for io.Reader.
func AnalyzeReader(filename string, language *Language, file io.Reader, opts *ClocOptions) *ClocFile {
	if opts.Debug {
		fmt.Printf("filename=%v\n", filename)
	}

	clocFile := &ClocFile{
		Name: filename,
		Lang: language.Name,
	}

	var inComments [][2]string
	inBlock := false // in a comment that consists of whole lines
	reader := bufio.NewReader(file)

scannerloop:
	for isFirstLine := true; ; isFirstLine = false {
		lineOrg, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			fmt.Printf("ERROR - could not read file (-> skip): %v\n", err)
			break
		}

		// prevent infinite loop
		if len(lineOrg) == 0 && err == io.EOF {
			break
		}

		line := strings.TrimSpace(lineOrg)

		if len(line) == 0 {
			onBlank(clocFile, opts, inBlock || len(inComments) > 0, line, lineOrg)
			continue
		}

		// shebang line is 'code'
		if isFirstLine && strings.HasPrefix(line, "#!") {
			onCode(clocFile, opts, len(inComments) > 0, line, lineOrg)
			continue
		}

		if inBlock {
			inBlock = !language.blockEnd.MatchString(lineOrg)
			onComment(clocFile, opts, inBlock, line, lineOrg)
			continue
		}
		if language.blockBegin != nil && language.blockBegin.MatchString(lineOrg) {
			inBlock = true
			onComment(clocFile, opts, inBlock, line, lineOrg)
			continue
		}

		if len(inComments) == 0 {
			if isFirstLine {
				line = trimBOM(line)
			}

			if len(language.regexLineComments) > 0 {
			singleloopRegex:
				for _, singleCommentRegex := range language.regexLineComments {
					if singleCommentRegex.MatchString(line) {
						// check if single comment is a prefix of multi comment
						for _, ml := range language.multiLines {
							if ml[0] != "" && strings.HasPrefix(line, ml[0]) {
								break singleloopRegex
							}
						}
						onComment(clocFile, opts, len(inComments) > 0, line, lineOrg)
						continue scannerloop
					}
				}
			} else {
			singleloop:
				for _, singleComment := range language.lineComments {
					if strings.HasPrefix(line, singleComment) {
						// check if single comment is a prefix of multi comment
						for _, ml := range language.multiLines {
							if ml[0] != "" && strings.HasPrefix(line, ml[0]) {
								break singleloop
							}
						}
						onComment(clocFile, opts, len(inComments) > 0, line, lineOrg)
						continue scannerloop
					}
				}
			}

			if len(language.multiLines) == 0 {
				onCode(clocFile, opts, len(inComments) > 0, line, lineOrg)
				continue scannerloop
			}
		}

		if len(inComments) == 0 && !containsComment(line, language.multiLines) {
			onCode(clocFile, opts, len(inComments) > 0, line, lineOrg)
			continue scannerloop
		}

		lenLine := len(line)
		if len(language.multiLines) == 1 && len(language.multiLines[0]) == 2 && language.multiLines[0][0] == "" {
			onCode(clocFile, opts, len(inComments) > 0, line, lineOrg)
			continue
		}
		isCode := false
		literals := stringScanner{line: line, language: language}
	posloop:
		for pos := 0; pos < lenLine; {
			if n := len(inComments); n > 0 {
				// the end comes first, it can also be the begin of another comment, like in Q
				if end := inComments[n-1][1]; strings.HasPrefix(line[pos:], end) {
					inComments = inComments[:n-1]
					pos += len(end)
					continue
				}
			} else if n := literals.literalLen(pos); n > 0 {
				// a comment marker inside a string literal does not start a comment
				isCode = true
				pos += n
				continue
			}

			for _, ml := range language.multiLines {
				begin, end := ml[0], ml[1]
				if begin != "" && strings.HasPrefix(line[pos:], begin) && (len(inComments) == 0 || begin != end && !language.isFlat) {
					inComments = append(inComments, [2]string{begin, end})
					pos += len(begin)
					if !strings.HasPrefix(line[pos:], end) {
						pos++ // "/*/*/" is one comment, not a nested one
					}
					continue posloop
				}
			}

			if len(inComments) == 0 && !unicode.IsSpace(nextRune(line[pos:])) {
				isCode = true
			}
			pos++
		}

		if isCode {
			onCode(clocFile, opts, len(inComments) > 0, line, lineOrg)
		} else {
			onComment(clocFile, opts, len(inComments) > 0, line, lineOrg)
		}

		if err == io.EOF {
			break
		}
	}

	return clocFile
}

func onBlank(clocFile *ClocFile, opts *ClocOptions, isInComments bool, line, lineOrg string) {
	clocFile.Blanks++
	if opts.OnBlank != nil {
		opts.OnBlank(line)
	}

	if opts.Debug {
		fmt.Printf("[BLNK, cd:%d, cm:%d, bk:%d, iscm:%v] %s\n",
			clocFile.Code, clocFile.Comments, clocFile.Blanks, isInComments, lineOrg)
	}
}

func onComment(clocFile *ClocFile, opts *ClocOptions, isInComments bool, line, lineOrg string) {
	clocFile.Comments++
	if opts.OnComment != nil {
		opts.OnComment(line)
	}

	if opts.Debug {
		fmt.Printf("[COMM, cd:%d, cm:%d, bk:%d, iscm:%v] %s\n",
			clocFile.Code, clocFile.Comments, clocFile.Blanks, isInComments, lineOrg)
	}
}

func onCode(clocFile *ClocFile, opts *ClocOptions, isInComments bool, line, lineOrg string) {
	clocFile.Code++
	if opts.OnCode != nil {
		opts.OnCode(line)
	}

	if opts.Debug {
		fmt.Printf("[CODE, cd:%d, cm:%d, bk:%d, iscm:%v] %s\n",
			clocFile.Code, clocFile.Comments, clocFile.Blanks, isInComments, lineOrg)
	}
}
