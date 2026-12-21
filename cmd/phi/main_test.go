package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func evalPhi(t *testing.T, tx, ty string) float64 {
	t.Helper()
	root := filepath.Join("..", "..", "testdata")
	cmd := exec.Command("go", "run", ".", "eval",
		"--a", filepath.Join(root, "square.json"),
		"--b", filepath.Join(root, "small.json"),
		"--tx", tx,
		"--ty", ty,
	)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("phi eval: %v\n%s", err, out)
	}
	var payload struct {
		Phi float64 `json:"phi"`
	}
	if err := json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("decode %s: %v", out, err)
	}
	return payload.Phi
}

func TestEvalPrintsNegativeForOverlapAndPositiveForAGap(t *testing.T) {
	// square.json is the 2x2 square. small.json sits inside it at (0.5, 0.5)
	// and is clear of it once shifted to x=3. The README sign is the command
	// output, not only the library value.
	overlap := evalPhi(t, "0.5", "0.5")
	if overlap >= 0 {
		t.Fatalf("overlap phi = %v, want a negative value", overlap)
	}
	gap := evalPhi(t, "3", "0")
	if gap <= 0 {
		t.Fatalf("gap phi = %v, want a positive value", gap)
	}
}

func TestClassifyRejectsConcavePolygon(t *testing.T) {
	// Run the binary directly so we check its exit code, not go run's.
	dir := t.TempDir()
	bin := filepath.Join(dir, "phi")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build phi: %v\n%s", err, out)
	}

	concave := filepath.Join(dir, "concave.json")
	data := `{"vertices":[[0,0],[3,0],[1,1],[3,2],[0,2]]}`
	if err := os.WriteFile(concave, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	square := filepath.Join("..", "..", "testdata", "square.json")
	classify := func(path string) ([]byte, error) {
		return exec.Command(bin, "classify", "--a", path, "--b", square, "--tx", "3").Output()
	}
	out, err := classify(concave)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("concave polygon: want exit 1, got %v", err)
	}
	if len(out) != 0 || !strings.Contains(string(exit.Stderr), "convex") {
		t.Fatalf("concave polygon: stdout=%q stderr=%q", out, exit.Stderr)
	}

	out, err = classify(square)
	if err != nil || !strings.HasPrefix(string(out), "disjoint ") {
		t.Fatalf("separated squares: want disjoint and exit 0, got %q, %v", out, err)
	}
}
