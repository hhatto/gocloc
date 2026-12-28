package gocloc

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnalyzeFile4Python(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.py")

	if err := os.WriteFile(tmpfile, []byte(`#!/bin/python

class A:
	"""comment1
	comment2
	comment3
	"""
	pass
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Python", []string{"#"}, [][]string{{"\"\"\"", "\"\"\""}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 4 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 3 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Python" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4PythonInvalid(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.py")

	if err := os.WriteFile(tmpfile, []byte(`#!/bin/python

class A:
	"""comment1
	comment2
	comment3"""
	pass
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Python", []string{"#"}, [][]string{{"\"\"\"", "\"\"\""}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 3 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 3 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Python" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4PythonNoShebang(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.py")

	if err := os.WriteFile(tmpfile, []byte(`#!/bin/python
	world
	'''

	b = 1
	"""hello
	commen
	"""

	print a, b
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Python", []string{"#"}, [][]string{{"\"\"\"", "\"\"\""}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 2 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 3 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 5 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Python" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4Go(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.go")

	if err := os.WriteFile(tmpfile, []byte(`package main

func main() {
	var n string /*
		comment
		comment
	*/
}
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Go", []string{"//"}, [][]string{{"/*", "*/"}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 3 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 4 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Go" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4GoWithOnelineBlockComment(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.go")

	if err := os.WriteFile(tmpfile, []byte(`package main

func main() {
	st := "/*"
	a := 1
	en := "*/"
	/* comment */
}
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Go", []string{"//"}, [][]string{{"/*", "*/"}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 1 { // cloc->3, tokei->1
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 6 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Go" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4JavaScriptWithCommentInString(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.js")

	if err := os.WriteFile(tmpfile, []byte(`const headers = { Accept: '*/*' };
const files = ["src/**/*.js", 'it\'s/*'];
const all = `+"`${dir}/*`"+`;
const n = 1; /* don't stop
at the "quotes" */
const quote = '"'; /* first
second */
run(files);
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewDefinedLanguages().Langs["JavaScript"]
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 0 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 2 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 6 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "JavaScript" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeWithCommentInString(t *testing.T) {
	files := map[string]string{
		"tmp.js": "const a = '*/*';\nconst b = `/*`;\n",
		"tmp.go": "var a = `/*\\`\nvar b = \"/*\"\n",
		"tmp.cs": "var a = @\"/*\\\";\nvar b = 1;\n",
	}
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("os.WriteFile() error. err=[%v]", err)
		}
	}

	result, err := NewProcessor(NewDefinedLanguages(), NewClocOptions()).Analyze([]string{dir})
	if err != nil {
		t.Fatalf("Analyze() error. err=[%v]", err)
	}
	if len(result.Files) != len(files) {
		t.Errorf("invalid logic. files=%v", len(result.Files))
	}
	for name, file := range result.Files {
		if file.Code != 2 || file.Comments != 0 {
			t.Errorf("invalid logic. name=%v, code=%v, comments=%v", name, file.Code, file.Comments)
		}
	}
}

func TestAnalyzeFileWithCommentAfterQuote(t *testing.T) {
	// a comment starts in the first line, although there are quotes before and after its marker
	tests := []struct {
		language string
		line     string
		end      string
	}{
		{"Rust", `fn f(x: &'a str) { /* the caller's buffer`, "*/"},
		{"OCaml", `let f (x : 'a) = x (* the 'a type`, "*)"},
		{"Scheme", `(foo 'a) #| the 'b symbol`, "|#"},
		{"Verilog", "assign a = `FOO; /* see `BAR", "*/"},
		{"C", `int n = 1'000; /* 1'000 items`, "*/"},
		{"C#", `var p = @"C:\"; /* say "hi"`, "*/"},
		{"SQL", `SELECT a LIKE b ESCAPE '\' /* it's`, "*/"},
		{"HTML", `<p>5" <!-- 6" wide`, "-->"},
	}
	languages := NewDefinedLanguages()
	for _, tt := range tests {
		t.Run(tt.language, func(t *testing.T) {
			tmpfile := filepath.Join(t.TempDir(), "tmp")
			content := tt.line + "\ncomment\ncomment\nend " + tt.end + "\ncode\n"
			if err := os.WriteFile(tmpfile, []byte(content), 0o600); err != nil {
				t.Fatalf("os.WriteFile() error. err=[%v]", err)
			}

			clocFile := AnalyzeFile(tmpfile, languages.Langs[tt.language], NewClocOptions())

			if clocFile.Comments != 3 {
				t.Errorf("invalid logic. comments=%v", clocFile.Comments)
			}
			if clocFile.Code != 2 {
				t.Errorf("invalid logic. code=%v", clocFile.Code)
			}
		})
	}
}

func TestAnalyzeFileWithAdjacentCommentMarkers(t *testing.T) {
	tests := []struct {
		name     string
		language string
		content  string
		code     int32
		comments int32
	}{
		{"empty comment", "JavaScript", "/**/\ncode\ncode\n", 2, 1},
		{"empty docstring", "Python", "\"\"\"\"\"\"\ncode\n", 1, 1},
		{"string after comment", "JavaScript", "f(/* a */\"/*\");\ncode\ncode\n", 3, 0},
		{"comment after comment", "JavaScript", "/* a *//* b\ncomment\nend */\ncode\n", 1, 3},
		{"code after comment", "JavaScript", "/* a */}\n", 1, 0},
		{"begin overlaps end in C", "C", "/*/*/\ncode\ncode\n", 2, 1},
		{"begin overlaps end in CSS", "CSS", "/*/*/ a{b:c} /* */\ncode\ncode\n", 3, 0},
		{"begin after begin", "Lua", "--[[--[[ a ]]\ncode\ncode\n", 2, 1},
		{"end is another begin", "Q", "\\\ncomment\n/\ncode\n", 1, 3},
		{"raw string", "Rust", "let a = r#\"say \"/*\" x\"#;\ncode\n", 2, 0},
	}
	languages := NewDefinedLanguages()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clocFile := AnalyzeReader("tmp", languages.Langs[tt.language], strings.NewReader(tt.content), NewClocOptions())

			if clocFile.Code != tt.code {
				t.Errorf("invalid logic. code=%v", clocFile.Code)
			}
			if clocFile.Comments != tt.comments {
				t.Errorf("invalid logic. comments=%v", clocFile.Comments)
			}
		})
	}
}

func TestAnalyzeWithCommentMarkers(t *testing.T) {
	// each file has 3 lines of comments and 2 lines of code
	files := map[string]string{
		"tmp.clj": "; a\n;; b\n#_(c)\n#(d)\n(e) ; f\n",
		"tmp.fs":  "module A\n/// a\n// b\n(* c *)\nlet d = 1 // e\n",
		"tmp.jl":  "#= a\nb =#\n# c\nd = 1\ne = 2 #= f =#\n",
		"tmp.pas": "{ a }\n(* b\nc *)\nd(1); { e }\nf('{');\n",
		"tmp.pl":  "=head1 a\n\nb\n\n=cut\n\n$c = 1;\n$d = 2;\n",
		"tmp.rb":  "=begin\na = 1\n=end\nb = 1\nc = 2\n",
	}
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("os.WriteFile() error. err=[%v]", err)
		}
	}

	result, err := NewProcessor(NewDefinedLanguages(), NewClocOptions()).Analyze([]string{dir})
	if err != nil {
		t.Fatalf("Analyze() error. err=[%v]", err)
	}
	if len(result.Files) != len(files) {
		t.Errorf("invalid logic. files=%v", len(result.Files))
	}
	for name, file := range result.Files {
		if file.Code != 2 || file.Comments != 3 {
			t.Errorf("invalid logic. name=%v, code=%v, comments=%v", name, file.Code, file.Comments)
		}
	}
}

func TestAnalyzeReaderWithBlockLines(t *testing.T) {
	tests := []struct {
		name     string
		language string
		content  string
		code     int32
		comments int32
	}{
		{"commands in a block", "Perl", "=over\n=item a\nb\n=back\n=cut\ncode\n", 1, 5},
		{"two blocks", "Perl", "=pod\na\n=cut\ncode\n=head1 b\n=cut\ncode\n", 2, 5},
		{"end with a suffix", "Perl", "=pod\n=cutter\n=cut a\ncode\n", 1, 3},
		{"block without an end", "Perl", "code\n__END__\n=head1 a\nb\n", 2, 2},
		{"no line start", "Perl", "$a\n =b();\n$c =head1();\n== 1;\n", 4, 0},
		{"CRLF", "Perl", "=pod\r\na\r\n=cut\r\ncode\r\n", 1, 3},
		{"text after the marker", "Ruby", "=begin a\nb\n=end c\ncode\n", 1, 3},
		{"longer word", "Ruby", "=begin\n=ending\n=end\ncode\n", 1, 3},
		{"no line start", "Ruby", "a\n  =begin_b\n=end_c\n", 3, 0},
	}
	languages := NewDefinedLanguages()
	for _, tt := range tests {
		t.Run(tt.language+" "+tt.name, func(t *testing.T) {
			clocFile := AnalyzeReader("tmp", languages.Langs[tt.language], strings.NewReader(tt.content), NewClocOptions())

			if clocFile.Code != tt.code {
				t.Errorf("invalid logic. code=%v", clocFile.Code)
			}
			if clocFile.Comments != tt.comments {
				t.Errorf("invalid logic. comments=%v", clocFile.Comments)
			}
		})
	}
}

func TestAnalyzeReaderWithNestedMarkers(t *testing.T) {
	tests := []struct {
		language string
		content  string
		code     int32
		comments int32
	}{
		{"Pascal", "{ a { b }\ncode\n", 1, 1},
		{"Pascal", "(* { *)\ncode\n{ (* }\ncode\n", 2, 2},
		{"Pascal", "(*{$ifdef a}\n(**)\ncode\n", 1, 2},
		{"Julia", "#= a #= b =#\nc =#\ncode\n", 1, 2},
		{"F#", "(* a (* b *)\nc *)\ncode\n", 1, 2},
	}
	languages := NewDefinedLanguages()
	for _, tt := range tests {
		t.Run(tt.language+" "+tt.content, func(t *testing.T) {
			clocFile := AnalyzeReader("tmp", languages.Langs[tt.language], strings.NewReader(tt.content), NewClocOptions())

			if clocFile.Code != tt.code {
				t.Errorf("invalid logic. code=%v", clocFile.Code)
			}
			if clocFile.Comments != tt.comments {
				t.Errorf("invalid logic. comments=%v", clocFile.Comments)
			}
		})
	}
}

func TestAnalyzeFile4GoWithCommentInnerBlockComment(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.go")

	if err := os.WriteFile(tmpfile, []byte(`package main

func main() {
	// comment /*
	a := 1
	b := 2
}
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Go", []string{"//"}, [][]string{{"/*", "*/"}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 1 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 5 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Go" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4GoWithNoComment(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.go")

	if err := os.WriteFile(tmpfile, []byte(`package main

	func main() {
		a := "/*                */"
		b := "//                  "
	}
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Go", []string{"//"}, [][]string{{"/*", "*/"}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 0 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 5 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Go" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4ATSWithDoubleMultilineComments(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.java")

	if err := os.WriteFile(tmpfile, []byte(`/* com */
(* co *)

vo (*
com *)

vo /*
jife */

vo /* ff */
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("ATS", []string{"//"}, [][]string{{"(*", "*)"}, {"/*", "*/"}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 3 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 4 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 3 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "ATS" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4JavaWithCommentInCodeLine(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.java")

	if err := os.WriteFile(tmpfile, []byte(`public class Sample {
		public static void main(String args[]){
		int a; /* A takes care of counts */
		int b;
		int c;
		String d; /*Just adding comments */
		bool e; /*
		comment*/
		bool f; /*
		comment1
		comment2
		*/
		/*End of Main*/
		}
		}
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Java", []string{"//"}, [][]string{{"/*", "*/"}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 0 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 5 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 10 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Java" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4Makefile(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "Makefile.am")

	if err := os.WriteFile(tmpfile, []byte(`# This is a simple Makefile with comments
	.PHONY: test build

	build:
		mkdir -p bin
		GO111MODULE=on go build -o ./bin/gocloc cmd/gocloc/main.go

	# Another comment
	update-package:
		GO111MODULE=on go get -u github.com/hhatto/gocloc

	run-example:
		GO111MODULE=on go run examples/languages.go
		GO111MODULE=on go run examples/files.go

	test:
		GO111MODULE=on go test -v
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Makefile", []string{"#"}, [][]string{{"", ""}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 4 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 2 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 11 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Makefile" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeReader(t *testing.T) {
	buf := bytes.NewBuffer([]byte(`#!/bin/python

class A:
	"""comment1
	comment2
	comment3
	"""
	pass
`))

	language := NewLanguage("Python", []string{"#"}, [][]string{{"\"\"\"", "\"\"\""}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeReader("test.py", language, buf, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 4 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 3 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Python" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeReaderShebangAfterFirstLine(t *testing.T) {
	buf := bytes.NewBufferString("print('hello')\n#!/usr/bin/env python\n")
	language := NewLanguage("Python", []string{"#"}, nil)
	result := AnalyzeReader("test.py", language, buf, NewClocOptions())

	if result.Code != 1 || result.Comments != 1 {
		t.Errorf("got %d code lines and %d comment lines, want 1 of each", result.Code, result.Comments)
	}
}

func TestAnalyzeReader_OnCallbacks(t *testing.T) {
	buf := bytes.NewBuffer([]byte(`foo
		"""bar

`))

	var lines int
	language := NewLanguage("Python", []string{"#"}, [][]string{{"\"\"\"", "\"\"\""}})
	clocOpts := NewClocOptions()
	clocOpts.OnCode = func(line string) {
		if line != "foo" {
			t.Errorf("invalid logic. code_line=%v", line)
		}
		lines++
	}

	clocOpts.OnBlank = func(line string) {
		if line != "" {
			t.Errorf("invalid logic. blank_line=%v", line)
		}
		lines++
	}

	clocOpts.OnComment = func(line string) {
		if line != "\"\"\"bar" {
			t.Errorf("invalid logic. comment_line=%v", line)
		}
		lines++
	}

	AnalyzeReader("test.py", language, buf, clocOpts)

	if lines != 3 {
		t.Errorf("invalid logic. lines=%v", lines)
	}
}

func TestAnalyzeFile4Imba(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "test.imba")

	if err := os.WriteFile(tmpfile, []byte(`###
This color is my favorite
I need several lines to really
emphasize this fact.
###
const color = "blue"

# this is line comment
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Imba", []string{"#"}, [][]string{{"###", "###"}})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 1 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 6 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 1 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Imba" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}

func TestAnalyzeFile4Just(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "tmp.jf")

	if err := os.WriteFile(tmpfile, []byte(`polyglot: python js perl sh ruby nu

python:
  #!/usr/bin/env python3
  print('Hello from python!')

js:
  #!/usr/bin/env node
  console.log('Greetings from JavaScript!')  # with comment

# this is comment
`),
		0o600); err != nil {
		t.Fatalf("os.WriteFile() error. err=[%v]", err)
	}

	language := NewLanguage("Just", []string{"#"}, [][]string{{"", ""}}).
		WithRegexLineComments([]string{`^#[^!].*`})
	clocOpts := NewClocOptions()
	clocFile := AnalyzeFile(tmpfile, language, clocOpts)

	if clocFile.Blanks != 3 {
		t.Errorf("invalid logic. blanks=%v", clocFile.Blanks)
	}
	if clocFile.Comments != 1 {
		t.Errorf("invalid logic. comments=%v", clocFile.Comments)
	}
	if clocFile.Code != 7 {
		t.Errorf("invalid logic. code=%v", clocFile.Code)
	}
	if clocFile.Lang != "Just" {
		t.Errorf("invalid logic. lang=%v", clocFile.Lang)
	}
}
