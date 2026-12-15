// Command unusedapi reports exported functions and methods under internal/ that no production code calls.
//
// It exists because an extraction can land a new package, with tests, that the client never wires in: the package
// looks finished, its tests are green, and the old code it was meant to replace keeps running. RTA-based tools such
// as golang.org/x/tools/cmd/deadcode treat every exported method as reachable through reflection, so they miss
// exactly this case. This check counts only references in non-test Go files.
//
// Usage: go run ./tools/unusedapi [-baseline file] [-write] <module root>
//
// A baseline lists the findings that were already present when the check was introduced, one "package.Name" per
// line. A finding in the baseline is not reported; a baseline entry that no longer fires is reported as stale so the
// list only shrinks. -write rewrites the baseline from the current findings.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
)

const (
	modulePath   = "github.com/SyntaxNyah/AsyncAO"
	internalPath = modulePath + "/internal/"
)

// stdInterfaceNames are standard-library interfaces a type satisfies implicitly (fmt, io, sort, encoding, sync,
// image); a method that completes one of them on its receiver is never reported. They are resolved from the
// loaded import graph, so the signatures are the real ones.
var stdInterfaceNames = map[string][]string{
	"fmt":           {"Stringer", "GoStringer", "Formatter"},
	"io":            {"Reader", "Writer", "Closer", "Seeker", "ReaderAt", "WriterAt", "ByteReader", "ByteWriter", "RuneReader", "StringWriter", "WriterTo", "ReaderFrom"},
	"encoding":      {"TextMarshaler", "TextUnmarshaler", "BinaryMarshaler", "BinaryUnmarshaler"},
	"encoding/json": {"Marshaler", "Unmarshaler"},
	"sort":          {"Interface"},
	"sync":          {"Locker"},
	"image/color":   {"Color"},
}

type finding struct {
	key string // "pkg.Name" or "pkg.Type.Name"
	pos string
}

func main() {
	baselinePath := flag.String("baseline", "", "file of known findings to ignore (and keep shrinking)")
	write := flag.Bool("write", false, "rewrite the baseline from the current findings")
	flag.Parse()
	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}

	findings, err := analyse(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "unusedapi:", err)
		os.Exit(2)
	}
	sort.Slice(findings, func(i, j int) bool { return findings[i].key < findings[j].key })

	if *write && *baselinePath != "" {
		if err := writeBaseline(*baselinePath, findings); err != nil {
			fmt.Fprintln(os.Stderr, "unusedapi:", err)
			os.Exit(2)
		}
		fmt.Printf("unusedapi: wrote %d entries to %s\n", len(findings), *baselinePath)
		return
	}

	known := map[string]bool{}
	if *baselinePath != "" {
		known, err = readBaseline(*baselinePath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "unusedapi:", err)
			os.Exit(2)
		}
	}

	failed := false
	seen := map[string]bool{}
	for _, f := range findings {
		seen[f.key] = true
		if known[f.key] {
			continue
		}
		fmt.Printf("%s: %s is exported but no production code uses it\n", f.pos, f.key)
		failed = true
	}
	var stale []string
	for k := range known {
		if !seen[k] {
			stale = append(stale, k)
		}
	}
	sort.Strings(stale)
	for _, k := range stale {
		fmt.Printf("%s: baseline entry no longer fires; remove it from %s\n", k, *baselinePath)
		failed = true
	}
	if failed {
		os.Exit(1)
	}
	fmt.Printf("unusedapi: no new unused exported API (%d baselined)\n", len(known))
}
