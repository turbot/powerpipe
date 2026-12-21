package api

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// the controls that THREAT-MODEL.md must name, each with the file that holds it. The file must name both, and the
// file must still contain the symbol: a control that is renamed, moved or removed makes the threat model stale.
var threatModelControls = []struct{ file, symbol string }{
	{"internal/service/api/host.go", "allowedHostMiddleware"},
	{"internal/service/api/origin.go", "webSocketOriginCheck"},
	{"internal/service/api/benchmark_run.go", "registerBenchmarkRun"},
	{"internal/service/api/api.go", "maxRequestBodySize"},
}

// what the threat model must say in words
var threatModelPhrases = []string{
	"--listen network",
	"no authentication",
	"DNS rebinding",
	"DNS rebinding is not blocked",
	"--allowed-hosts",
	"application/json",
	"64 KiB",
	"Pipes token",
	"Database credentials",
	"Query results",
	"powerpipe benchmark run --host",
	"powerpipe mod install",
	"SPIPETOOLS_TOKEN",
}

var threatModelPath = regexp.MustCompile("`((?:internal|\\.github|ui)/[A-Za-z0-9_./*-]+)`")

// checkThreatModel returns what is wrong with a threat model: what it does not name, and what it names that is not
// in the repo at root. A threat model with no problems returns nothing.
func checkThreatModel(doc, root string) []string {
	var problems []string
	for _, c := range threatModelControls {
		if !strings.Contains(doc, c.file) {
			problems = append(problems, "does not name "+c.file)
		}
		if !strings.Contains(doc, c.symbol) {
			problems = append(problems, "does not name "+c.symbol)
		}
		source, err := os.ReadFile(filepath.Join(root, c.file))
		switch {
		case err != nil:
			problems = append(problems, "the control file is missing: "+c.file)
		case !strings.Contains(string(source), c.symbol):
			problems = append(problems, c.symbol+" is no longer in "+c.file)
		}
	}
	for _, phrase := range threatModelPhrases {
		if !strings.Contains(doc, phrase) {
			problems = append(problems, "does not say '"+phrase+"'")
		}
	}
	// os.Root keeps a named path inside root, so a path in the document cannot reach outside the repo
	repo, err := os.OpenRoot(root)
	if err != nil {
		return append(problems, "the repo root cannot be opened: "+err.Error())
	}
	defer func() { _ = repo.Close() }()
	for _, m := range threatModelPath.FindAllStringSubmatch(doc, -1) {
		if _, err := repo.Stat(m[1]); err != nil {
			problems = append(problems, "names a path that does not exist: "+m[1])
		}
	}
	return problems
}

// the repo root, from the test's working directory (internal/service/api)
const repoRoot = "../../.."

func TestThreatModel(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join(repoRoot, "THREAT-MODEL.md"))
	if err != nil {
		t.Fatalf("the repo has no threat model: %v", err)
	}
	for _, problem := range checkThreatModel(string(doc), repoRoot) {
		t.Errorf("THREAT-MODEL.md %s", problem)
	}
}

// the check must also find a threat model that is stale or that leaves out a boundary
func TestCheckThreatModel_FindsProblems(t *testing.T) {
	good, err := os.ReadFile(filepath.Join(repoRoot, "THREAT-MODEL.md"))
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		doc  string
		root string
		want string
	}{
		"empty document":              {doc: "", root: repoRoot, want: "does not name internal/service/api/host.go"},
		"origin check left out":       {doc: strings.ReplaceAll(string(good), "webSocketOriginCheck", "theOriginCheck"), root: repoRoot, want: "does not name webSocketOriginCheck"},
		"no statement on the network": {doc: strings.ReplaceAll(string(good), "no authentication", "open access"), root: repoRoot, want: "does not say 'no authentication'"},
		"names a path that is gone":   {doc: string(good) + "\n`internal/service/api/gone.go`\n", root: repoRoot, want: "names a path that does not exist: internal/service/api/gone.go"},
		"control no longer in source": {doc: string(good), root: t.TempDir(), want: "the control file is missing: internal/service/api/host.go"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			problems := checkThreatModel(test.doc, test.root)
			for _, problem := range problems {
				if problem == test.want {
					return
				}
			}
			t.Fatalf("expected the problem %q, got %q", test.want, problems)
		})
	}
	// a control that is renamed in its file makes the threat model stale
	root := t.TempDir()
	for _, c := range threatModelControls {
		path := filepath.Join(root, c.file)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		content := "package api\n"
		if c.symbol != "webSocketOriginCheck" {
			content += "// " + c.symbol + "\n"
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	problems := checkThreatModel(string(good), root)
	found := false
	for _, problem := range problems {
		if problem == "webSocketOriginCheck is no longer in internal/service/api/origin.go" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a stale control to be found, got %q", problems)
	}
}
