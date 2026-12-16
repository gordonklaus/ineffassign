package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDiagnosticPaths(t *testing.T) {
	workspace := t.TempDir()
	binary := filepath.Join(workspace, "ineffassign.exe")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build ineffassign: %v\n%s", err, output)
	}

	if err := os.WriteFile(filepath.Join(workspace, "go.mod"), []byte("module example.com/diagnostic\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(workspace, "fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	filename := filepath.Join("fixture", "example.go")
	contents := "package fixture\n\nfunc f() {\n\tvalue := 1\n\tvalue = 2\n\t_ = value\n}\n"
	if err := os.WriteFile(filepath.Join(workspace, filename), []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		args []string
		path string
	}{
		{"absolute by default", []string{"./fixture"}, filepath.Join(workspace, filename)},
		{"relative by request", []string{"-relative", "./fixture"}, filename},
	} {
		t.Run(tt.name, func(t *testing.T) {
			command := exec.Command(binary, tt.args...)
			command.Dir = workspace
			command.Env = append(os.Environ(), "GOWORK=off", "GO111MODULE=on")
			output, err := command.CombinedOutput()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 {
				t.Fatalf("ineffassign returned %v, want exit status 3\n%s", err, output)
			}
			if want := fmt.Sprintf("%s:4:2: ineffectual assignment to value\n", tt.path); string(output) != want {
				t.Errorf("diagnostic = %q, want %q", output, want)
			}
		})
	}
}
