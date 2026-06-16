// Package detect classifies a local file into a preview kind and code language.
package detect

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
)

// Result is the classification outcome for a file.
type Result struct {
	Kind     string // markdown | html | code | download
	Language string // chroma language name for Kind=="code"; "" otherwise
}

// File classifies the file at path. It uses extension heuristics first and
// falls back to content sniffing for ambiguous cases.
func File(path string) Result {
	// 0. Match the file's base name (no extension) — handles convention-named
	//    files like Dockerfile / Makefile / CMakeLists.txt that have no usable
	//    extension but are universally understood as a specific language.
	base := strings.ToLower(filepath.Base(path))
	if lang, ok := baseNameToLang[base]; ok {
		return Result{Kind: "code", Language: lang}
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "md", "markdown", "mdown", "mkd":
		return Result{Kind: "markdown"}
	case "html", "htm":
		return Result{Kind: "html"}
	}

	if lang, ok := extToLang[ext]; ok {
		return Result{Kind: "code", Language: lang}
	}

	kind, lang := sniff(path)
	if kind != "" {
		return Result{Kind: kind, Language: lang}
	}

	// Default to code (plaintext). Truly binary files are caught by sniff().
	return Result{Kind: "code", Language: "plaintext"}
}

// baseNameToLang maps full file names (lower-cased, as on disk) to chroma
// lexer names. These are checked BEFORE the extension table so that files
// without a recognised extension — but with a well-known name — still get the
// right language. Add entries here for any convention-named file you want to
// highlight reliably.
var baseNameToLang = map[string]string{
	"dockerfile":      "docker",
	"dockerfile.dev":  "docker",
	"dockerfile.prod": "docker",
	"makefile":        "makefile",
	"makefile.am":     "makefile",
	"cmakelists.txt":  "cmake",
	"rakefile":        "ruby",
	"gemfile":         "ruby",
	"gemfile.lock":    "ruby",
	".bashrc":         "bash",
	".bash_profile":   "bash",
	".zshrc":          "bash",
	".profile":        "bash",
	".vimrc":          "vim",
	".gitignore":      "gitignore",
	".gitattributes":  "gitignore",
	".env":            "bash",
	".editorconfig":   "ini",
	"justfile":        "makefile",
}

// extToLang maps file extensions to chroma lexer names for common languages.
var extToLang = map[string]string{
	"go": "go", "rs": "rust", "py": "python", "rb": "ruby",
	"js": "javascript", "jsx": "javascript", "mjs": "javascript",
	"ts": "typescript", "tsx": "typescript",
	"java": "java", "kt": "kotlin", "scala": "scala", "clj": "clojure",
	"c": "c", "h": "c", "cpp": "cpp", "cc": "cpp", "cxx": "cpp", "hpp": "cpp",
	"cs": "csharp", "fs": "fsharp",
	"php": "php", "pl": "perl", "lua": "lua", "swift": "swift",
	"sh": "bash", "bash": "bash", "zsh": "bash", "ps1": "powershell",
	"bat": "batch", "cmd": "batch",
	"sql": "sql", "graphql": "graphql", "gql": "graphql",
	"json": "json", "yaml": "yaml", "yml": "yaml", "toml": "toml",
	"xml": "xml", "svg": "xml",
	"ini": "ini", "cfg": "ini", "conf": "ini",
	"vim": "vim", "asm": "nasm", "s": "gas",
	"tf": "hcl", "tfvars": "hcl",
	"dart": "dart", "r": "r", "jl": "julia", "ex": "elixir", "exs": "elixir",
	"erl": "erlang", "hs": "haskell", "ml": "ocaml", "nim": "nim",
	"vue": "vue", "sass": "sass", "scss": "scss",
	"less": "css",
	"css": "css",
	"txt": "plaintext", "log": "plaintext",
	"diff": "diff", "patch": "diff",
}

// sniff reads up to 4 KiB to decide between text (code) and binary, using
// chroma's analyser to guess a language. Returns kind="" if undecidable.
func sniff(path string) (kind, lang string) {
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()

	sample := make([]byte, 4096)
	n, err := io.ReadFull(f, sample)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", ""
	}
	sample = sample[:n]

	if len(sample) > 0 {
		mime := http.DetectContentType(sample)
		if !strings.HasPrefix(mime, "text/") &&
			mime != "application/json" &&
			mime != "application/xml" &&
			mime != "application/javascript" &&
			!strings.Contains(mime, "+xml") {
			return "download", ""
		}
	}

	if lexer := lexers.Analyse(string(sample)); lexer != nil {
		return "code", strings.ToLower(lexer.Config().Name)
	}
	return "code", "plaintext"
}

// IsBinary is a lightweight helper: true if the file should not be inlined as text.
func IsBinary(path string) bool {
	return File(path).Kind == "download"
}
