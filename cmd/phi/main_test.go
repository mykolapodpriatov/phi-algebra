package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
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
