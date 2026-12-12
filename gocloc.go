package gocloc

import "bytes"

// Processor is gocloc analyzing processor.
type Processor struct {
	langs *DefinedLanguages
	opts  *ClocOptions
}

// Result defined processing result.
type Result struct {
	Total         *Language
	Files         map[string]*ClocFile
	Languages     map[string]*Language
	MaxPathLength int
}

// NewProcessor returns Processor.
func NewProcessor(langs *DefinedLanguages, options *ClocOptions) *Processor {
	return &Processor{
		langs: langs,
		opts:  options,
	}
}

// Analyze executes gocloc parsing for the directory of the paths argument and returns the result.
func (p *Processor) Analyze(paths []string) (*Result, error) {
	total := NewLanguage("TOTAL", []string{}, [][]string{{"", ""}})
	clocFiles := make(map[string]*ClocFile)
	maxPathLen := 0
	languages, err := getAllFiles(paths, p.langs, p.opts, func(path string, language *Language, content []byte) {
		var cf *ClocFile
		if content != nil {
			cf = AnalyzeReader(path, language, bytes.NewReader(content), p.opts)
		} else {
			cf = AnalyzeFile(path, language, p.opts)
		}
		cf.Lang = language.Name
		clocFiles[path] = cf
		maxPathLen = max(maxPathLen, len(path))

		language.Code += cf.Code
		language.Comments += cf.Comments
		language.Blanks += cf.Blanks
		total.Total++
		total.Blanks += cf.Blanks
		total.Comments += cf.Comments
		total.Code += cf.Code
	})
	if err != nil {
		return nil, err
	}

	return &Result{
		Total:         total,
		Files:         clocFiles,
		Languages:     languages,
		MaxPathLength: maxPathLen,
	}, nil
}
