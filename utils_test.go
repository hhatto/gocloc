package gocloc

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/afero"
)

func TestContainsComment(t *testing.T) {
	if !containsComment(`int a; /* A takes care of counts */`, [][]string{{"/*", "*/"}}) {
		t.Errorf("invalid")
	}
	if !containsComment(`bool f; /* `, [][]string{{"/*", "*/"}}) {
		t.Errorf("invalid")
	}
	if containsComment(`}`, [][]string{{"/*", "*/"}}) {
		t.Errorf("invalid")
	}
}

func TestStringLiteralLen(t *testing.T) {
	tests := []struct {
		language string
		line     string
		expected int
	}{
		{"Go", `"/*" + a`, 4},
		{"Go", `"a\"/*" + a`, 7},
		{"Go", "`\\` + a", 3},
		{"Go", `'"' + a`, 3},
		{"Go", `'\'' + a`, 4},
		{"Go", `'\u002a' + a`, 8},
		{"Go", `'世' + a`, 5},
		{"Go", `""`, 2},
		{"Go", `"not closed /*`, 0},
		{"Go", `"not closed \`, 0},
		{"Go", `"`, 0},
		{"Go", `'`, 0},
		{"Go", `'\`, 0},
		{"Go", `a + "/*"`, 0},
		{"JavaScript", `'*/*' + a`, 5},
		{"JavaScript", "`\\`/*` + a", 6},
		{"Python", `""" doc """`, 0},
		{"Python", `'"""' + a`, 5},
		{"Rust", `'a str) { /* the caller's`, 0},
		{"OCaml", `'a) = x (* the 'a type`, 0},
		{"Verilog", "`FOO; /* see `BAR", 0},
		{"SQL", `'\' /* it's`, 3},
		{"SQL", `'it''s /*' a`, 10},
		{"HTML", `"<!-- a -->"`, 0},
		{"Markdown", "`<!--` a", 6},
	}
	languages := NewDefinedLanguages()
	for _, tt := range tests {
		literals := stringScanner{line: tt.line, language: languages.Langs[tt.language]}
		if n := literals.literalLen(0); n != tt.expected {
			t.Errorf("invalid length. lang=%v, line=%v, expected=%v, actual=%v", tt.language, tt.line, tt.expected, n)
		}
	}
}

func TestStringLiteralLenInLine(t *testing.T) {
	tests := []struct {
		language string
		line     string
		pos      int
		expected int
	}{
		{"C#", `@"C:\"; /* say "hi"`, 1, 5},
		{"C#", `$@"C:\"; /* say "hi"`, 2, 5},
		{"C#", `@$"C:\"; /* say "hi"`, 2, 5},
		{"C#", `@"a ""/*""" + b`, 1, 10},
		{"Rust", `r"C:\"; /* say "hi"`, 1, 5},
		{"Rust", `r#"C:\"#; /* say "hi"`, 2, 6},
		{"Rust", `r#"say "/*" x"# + b`, 2, 13},
		{"Rust", `r##"a "# /*"## + b`, 3, 11},
		{"Rust", `r#"not closed "/*"`, 2, 0},
		{"JavaScript", `don't /* can't`, 3, 0}, // an apostrophe is not a quote
	}
	languages := NewDefinedLanguages()
	for _, tt := range tests {
		literals := stringScanner{line: tt.line, language: languages.Langs[tt.language]}
		if n := literals.literalLen(tt.pos); n != tt.expected {
			t.Errorf("invalid length. lang=%v, line=%v, expected=%v, actual=%v", tt.language, tt.line, tt.expected, n)
		}
	}
}

func TestStringLiteralLenNotClosed(t *testing.T) {
	language := NewDefinedLanguages().Langs["Go"]
	literals := stringScanner{line: `"a \" /*`, language: language}
	if n := literals.literalLen(0); n != 0 {
		t.Errorf("invalid length. actual=%v", n)
	}
	// the rest of the line must not be scanned again for each quote
	if !slices.Equal(literals.unclosed, []string{`"`}) {
		t.Errorf("invalid unclosed quotes. actual=%v", literals.unclosed)
	}
	if n := literals.literalLen(4); n != 0 {
		t.Errorf("invalid length. actual=%v", n)
	}
}

func TestCheckMD5SumIgnore(t *testing.T) {
	fileCache := make(map[string]struct{})

	if checkMD5Sum("./utils_test.go", fileCache) {
		t.Errorf("invalid sequence")
	}
	if !checkMD5Sum("./utils_test.go", fileCache) {
		t.Errorf("invalid sequence")
	}
}

func TestGetAllFilesJavaScriptAndTypeScriptModules(t *testing.T) {
	tests := []struct {
		name string
		lang string
	}{
		{"a.mjs", "JavaScript"},
		{"a.cjs", "JavaScript"},
		{"a.mts", "TypeScript"},
		{"a.cts", "TypeScript"},
		{"a.d.mts", "TypeScript"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tt.name)
			if err := os.WriteFile(path, []byte("export {};\n"), 0o600); err != nil {
				t.Fatal(err)
			}

			result, err := getAllFiles([]string{path}, NewDefinedLanguages(), NewClocOptions())
			if err != nil {
				t.Fatal(err)
			}
			if lang, ok := result[tt.lang]; !ok || len(lang.Files) != 1 {
				t.Errorf("invalid logic. want one %v file, got=%v", tt.lang, result)
			}
		})
	}
}

func TestGetAllFilesSkipsMTSVideo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "video.mts")
	if err := os.WriteFile(path, []byte("\x00\x00\x00\x00G@\x00\x10\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := getAllFiles([]string{path}, NewDefinedLanguages(), NewClocOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("invalid logic. want no file, got=%v", result)
	}
}

func TestLang2ExtsTypeScript(t *testing.T) {
	exts := strings.Split(lang2exts("TypeScript"), ", ")
	slices.Sort(exts)

	if got, want := strings.Join(exts, ", "), "cts, mts, ts, tsx"; got != want {
		t.Errorf("invalid logic. got=[%v] want=[%v]", got, want)
	}
}

func TestCheckDefaultIgnore(t *testing.T) {
	appFS := afero.NewMemMapFs()
	if err := appFS.Mkdir("/test", os.ModeDir); err != nil {
		t.Fatal(err)
	}
	_, _ = appFS.Create("/test/one.go")

	fileInfo, _ := appFS.Stat("/")
	if !checkDefaultIgnore("/", fileInfo, false) {
		t.Errorf("invalid logic: this is directory")
	}

	if !checkDefaultIgnore("/", fileInfo, true) {
		t.Errorf("invalid logic: this is vcs file or directory")
	}

	fileInfo, _ = appFS.Stat("/test/one.go")
	if checkDefaultIgnore("/test/one.go", fileInfo, false) {
		t.Errorf("invalid logic: should not ignore this file")
	}
}

type MockFileInfo struct {
	FileName    string
	IsDirectory bool
}

func (mfi MockFileInfo) Name() string       { return mfi.FileName }
func (mfi MockFileInfo) Size() int64        { return int64(8) }
func (mfi MockFileInfo) Mode() os.FileMode  { return os.ModePerm }
func (mfi MockFileInfo) ModTime() time.Time { return time.Now() }
func (mfi MockFileInfo) IsDir() bool        { return mfi.IsDirectory }
func (mfi MockFileInfo) Sys() interface{}   { return nil }

func TestCheckOptionMatch(t *testing.T) {
	opts := &ClocOptions{}
	fi := MockFileInfo{FileName: "/", IsDirectory: true}
	if !checkOptionMatch("/", fi, opts) {
		t.Errorf("invalid logic: renotmatchdir is nil")
	}

	opts.ReNotMatchDir = regexp.MustCompile("thisisdir-not-match")
	fi = MockFileInfo{FileName: "one.go", IsDirectory: false}
	if !checkOptionMatch("/thisisdir/one.go", fi, opts) {
		t.Errorf("invalid logic: renotmatchdir is nil")
	}

	opts.ReNotMatchDir = regexp.MustCompile("thisisdir")
	fi = MockFileInfo{FileName: "one.go", IsDirectory: false}
	if checkOptionMatch("/thisisdir/one.go", fi, opts) {
		t.Errorf("invalid logic: renotmatchdir is ignore")
	}

	opts = &ClocOptions{}
	opts.ReMatchDir = regexp.MustCompile("thisisdir")
	fi = MockFileInfo{FileName: "one.go", IsDirectory: false}
	if !checkOptionMatch("/thisisdir/one.go", fi, opts) {
		t.Errorf("invalid logic: renotmatchdir is not ignore")
	}

	opts.ReMatchDir = regexp.MustCompile("thisisdir-not-match")
	fi = MockFileInfo{FileName: "one.go", IsDirectory: false}
	if checkOptionMatch("/thisisdir/one.go", fi, opts) {
		t.Errorf("invalid logic: renotmatchdir is ignore")
	}

	opts = &ClocOptions{}
	opts.ReNotMatchDir = regexp.MustCompile("thisisdir-not-match")
	opts.ReMatchDir = regexp.MustCompile("thisisdir")
	fi = MockFileInfo{FileName: "one.go", IsDirectory: false}
	if !checkOptionMatch("/thisisdir/one.go", fi, opts) {
		t.Errorf("invalid logic: renotmatchdir is not ignore")
	}

	t.Run("--match option", func(t *testing.T) {
		opts = &ClocOptions{
			ReMatch: regexp.MustCompile("app.py"),
		}
		fi = MockFileInfo{FileName: "app.py", IsDirectory: false}
		if !checkOptionMatch("test_dir/app.py", fi, opts) {
			t.Errorf("invalid logic: match is not ignore")
		}
	})

	t.Run("--match option with --fullpath option", func(t *testing.T) {
		opts = &ClocOptions{
			ReMatch:  regexp.MustCompile("test_dir/app.py"),
			Fullpath: true,
		}
		fi = MockFileInfo{FileName: "app.py", IsDirectory: false}
		if !checkOptionMatch("test_dir/app.py", fi, opts) {
			t.Errorf("invalid logic: match(with fullpath) is not ignore")
		}
		if checkOptionMatch("app.py", fi, opts) {
			t.Errorf("invalid logic: match(with fullpath) is ignore")
		}
	})

	t.Run("--not-match option with --fullpath option", func(t *testing.T) {
		opts = &ClocOptions{
			ReNotMatch: regexp.MustCompile("test_dir/app.py"),
			Fullpath:   true,
		}
		fi = MockFileInfo{FileName: "app.py", IsDirectory: false}
		if checkOptionMatch("test_dir/app.py", fi, opts) {
			t.Errorf("invalid logic: not-match(with fullpath) is ignore")
		}
		if !checkOptionMatch("app.py", fi, opts) {
			t.Errorf("invalid logic: not-match(with fullpath) is not ignore")
		}
	})
}

func TestInsertPipesInTheMiddle(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  string
	}{
		{"File files", "File|files |"},
		{"File    files", "File | files |"},
		{"File files          blank", "File|files    |    blank |"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			if got := InsertPipesInTheMiddle(tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
