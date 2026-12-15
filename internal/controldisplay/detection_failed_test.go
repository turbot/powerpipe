package controldisplay

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/turbot/pipe-fittings/v2/backend"
	"github.com/turbot/pipe-fittings/v2/connection"
	"github.com/turbot/pipe-fittings/v2/constants"
	"github.com/turbot/pipe-fittings/v2/modconfig"
	"github.com/turbot/powerpipe/internal/cmdconfig"
	"github.com/turbot/powerpipe/internal/dashboardexecute"
	"github.com/turbot/powerpipe/internal/db_client"
	"github.com/turbot/powerpipe/internal/workspace"
)

// a detection benchmark with a group inside it: the first group's detections query a table
// that exists only when the test creates it
const detectionTestMod = `
mod "local" {
  title = "detection failure test"
}

benchmark "all" {
  title    = "All"
  type     = "detection"
  children = [benchmark.inner, detection.top]
}

benchmark "inner" {
  title    = "Inner"
  type     = "detection"
  children = [detection.first, detection.second]
}

detection "first" {
  title = "First"
  sql   = "select * from nginx_access_log"
}

detection "second" {
  title = "Second"
  sql   = "select * from nginx_access_log"
}

detection "top" {
  title = "Top"
  sql   = "select * from other_log"
}
`

// runDetectionTarget runs the named detection resource against a SQLite database and returns the display tree and its text
// (createTables run on the database first)
func runDetectionTarget(t *testing.T, name string, createTables ...string) (*dashboardexecute.DetectionBenchmarkDisplayTree, string) {
	t.Helper()
	ctx := context.Background()
	var err error
	if ControlColors, err = NewControlColorScheme(ColorSchemes["plain"]); err != nil {
		t.Fatal(err)
	}
	viper.Set("main.version", "0.0.0")
	cmdconfig.SetAppSpecificConstants()
	// the display width is not known when the output is not a terminal
	viper.Set(constants.ArgDisplayWidth, 0)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mod.pp"), []byte(detectionTestMod), 0o600); err != nil {
		t.Fatal(err)
	}
	w, ew := workspace.Load(ctx, dir, workspace.WithLateBinding(false))
	if ew.GetError() != nil {
		t.Fatal(ew.GetError())
	}

	connectionString := "sqlite://" + filepath.Join(dir, "test.db")
	client, err := db_client.NewDbClient(ctx, connectionString)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close(ctx) })
	for _, sql := range createTables {
		if _, err := client.ExecuteSync(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	searchPath := backend.SearchPathConfig{}
	dashboardexecute.Executor = dashboardexecute.NewDashboardExecutor(
		db_client.NewClientMap().Add(client, searchPath),
		connection.NewConnectionString(connectionString),
		searchPath)

	var target modconfig.ModTreeItem
	resources := w.GetPowerpipeModResources()
	if b, ok := resources.DetectionBenchmarks["local.benchmark."+name]; ok {
		target = b
	} else if d, ok := resources.Detections["local.detection."+name]; ok {
		target = d
	} else {
		t.Fatalf("no detection or detection benchmark %q in the test mod", name)
	}

	snap, err := dashboardexecute.GenerateSnapshot(ctx, w, target, dashboardexecute.NewInputValues())
	if err != nil {
		t.Fatalf("GenerateSnapshot: %v", err)
	}
	// this is where a run whose detections all failed used to end with a nil pointer dereference
	tree, err := SnapshotToExecutionTree(ctx, snap, w, target)
	if err != nil {
		t.Fatalf("SnapshotToExecutionTree: %v", err)
	}
	reader, err := TextFormatter{}.FormatDetection(ctx, tree)
	if err != nil {
		t.Fatalf("FormatDetection: %v", err)
	}
	text, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return tree, string(text)
}

// failedDetections counts the detections, in a group and the groups inside it, whose query failed
func failedDetections(g *dashboardexecute.DetectionBenchmarkDisplay) int {
	count := 0
	for _, run := range g.DetectionRuns {
		if run.GetError() != nil {
			count++
		}
	}
	for _, child := range g.Groups {
		count += failedDetections(child)
	}
	return count
}

// every detection in a benchmark fails: no panic, and each detection shows its own error
func TestDetectionBenchmark_EveryDetectionFails(t *testing.T) {
	tree, text := runDetectionTarget(t, "all")

	if got := failedDetections(tree.Root); got != 3 {
		t.Errorf("expected 3 failed detections, got %d\n%s", got, text)
	}
	// a detection's own error names the table that does not exist: SQLite says `no such table: <name>`
	if got := strings.Count(text, "no such table: nginx_access_log"); got != 2 {
		t.Errorf("expected the error of both detections in the group, got %d\n%s", got, text)
	}
	if !strings.Contains(text, "no such table: other_log") {
		t.Errorf("expected the error of the detection outside the group\n%s", text)
	}
	if got := strings.Count(text, "ERROR"); got != 3 {
		t.Errorf("expected 3 errors, got %d\n%s", got, text)
	}
}

// a single detection which fails shows its own error
func TestDetection_Fails(t *testing.T) {
	tree, text := runDetectionTarget(t, "top")

	if got := failedDetections(tree.Root); got != 1 {
		t.Errorf("expected 1 failed detection, got %d\n%s", got, text)
	}
	if !strings.Contains(text, "no such table: other_log") {
		t.Errorf("expected the detection's own error\n%s", text)
	}
}

// a run with data shows its results, and a failing detection beside them is shown with its error
func TestDetectionBenchmark_WithData(t *testing.T) {
	tree, text := runDetectionTarget(t, "all",
		"create table nginx_access_log (path text)",
		"insert into nginx_access_log values ('/a'), ('/b')")

	if got := failedDetections(tree.Root); got != 1 {
		t.Errorf("expected only the detection of the missing table to fail, got %d\n%s", got, text)
	}
	if !strings.Contains(text, "no such table: other_log") {
		t.Errorf("expected the error of the detection of the missing table\n%s", text)
	}
	if strings.Contains(text, "no such table: nginx_access_log") {
		t.Errorf("a detection with data must not show an error\n%s", text)
	}
	// each detection with data shows its two rows, and the total counts them
	for _, line := range []string{`First \.+ 2`, `Second \.+ 2`, `COUNT \.+ 4`} {
		if !regexp.MustCompile(line).MatchString(text) {
			t.Errorf("expected a line matching %q\n%s", line, text)
		}
	}
}
