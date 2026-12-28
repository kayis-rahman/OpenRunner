package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Security audit finding 3: the build must not take anything that an earlier
// build or a job left on the computer, nor a crypto library of the system.

func script(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\nset -eu\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// checkout makes a repository with stand-ins for the tools, which write what
// they were called with to the returned file.
func checkout(t *testing.T, changes, release string) (repo, calls string, env []string) {
	t.Helper()
	root := t.TempDir()
	repo, calls = filepath.Join(root, "repo"), filepath.Join(root, "calls")
	bin := filepath.Join(root, "bin")
	record := `printf '%s|%s|%s|%s|%s|%s\n' "$(basename "$0") $*" "${OPENRUNNER_ICU_DIR-}" "${CARGO_HOME-}" "${AWS_LC_SYS_USE_SYSTEM-}" "${RUSTC_WRAPPER-unset}" "${CARGO_TARGET_DIR-}" >> "` + calls + `"
`
	script(t, filepath.Join(bin, "git"), `case $1 in status) printf '%s' '`+changes+`';; *) echo 0123abc;; esac`)
	script(t, filepath.Join(bin, "rustc"), `printf 'release: `+release+`\nhost: test-host\n'`)
	script(t, filepath.Join(bin, "cargo"), record+`mkdir -p "$CARGO_TARGET_DIR/test-host/release"
echo program > "$CARGO_TARGET_DIR/test-host/release/openrunner"`)
	script(t, filepath.Join(repo, "tools", "icu", "build.sh"), record)
	pin := "[toolchain]\nchannel = \"1.2.3\"\n"
	if err := os.WriteFile(filepath.Join(repo, "rust-toolchain.toml"), []byte(pin), 0o644); err != nil {
		t.Fatal(err)
	}
	path := bin + string(os.PathListSeparator) + os.Getenv("PATH")
	t.Setenv("PATH", path)
	env = []string{
		"PATH=" + path,
		"OPENRUNNER_ICU_DIR=/planted/icu",
		"CARGO_HOME=/planted/cargo",
		"CARGO_TARGET_DIR=/planted/target",
		"AWS_LC_SYS_USE_SYSTEM=1",
		"RUSTC_WRAPPER=/planted/wrapper",
	}
	return repo, calls, env
}

func TestBuildUsesNothingFromAnEarlierBuild(t *testing.T) {
	repo, calls, env := checkout(t, "", "1.2.3")
	out := filepath.Join(t.TempDir(), "openrunner")
	var log strings.Builder

	if err := build(repo, out, "", env, &log); err != nil {
		t.Fatal(err)
	}

	text, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(text)), "\n")
	want := []string{"build.sh test-host", "cargo build --release --locked -p openrunner --target test-host"}
	if len(lines) != len(want) {
		t.Fatalf("calls: %q", lines)
	}
	for i, line := range lines {
		fields := strings.Split(line, "|")
		if fields[0] != want[i] {
			t.Errorf("call %d is %q, want %q", i, fields[0], want[i])
		}
		for _, folder := range []string{fields[1], fields[2], fields[5]} {
			if !strings.Contains(folder, "openrunner-build-") {
				t.Errorf("%s uses the folder %q", want[i], folder)
			}
			if _, err := os.Stat(folder); !os.IsNotExist(err) {
				t.Errorf("%s was not removed", folder)
			}
		}
		if fields[3] != "0" || fields[4] != "unset" {
			t.Errorf("%s: AWS_LC_SYS_USE_SYSTEM=%q RUSTC_WRAPPER=%q", want[i], fields[3], fields[4])
		}
	}
	program, err := os.ReadFile(out)
	if err != nil || string(program) != "program\n" {
		t.Errorf("binary: %q, %v", program, err)
	}
	if !strings.Contains(log.String(), "commit 0123abc\n") {
		t.Errorf("log: %q", log.String())
	}
}

func TestBuildRefusesAChangedCheckoutAndAnotherCompiler(t *testing.T) {
	for name, state := range map[string]struct{ changes, release, want string }{
		"changed":  {" M Cargo.lock", "1.2.3", "differs from its commit"},
		"compiler": {"", "9.9.9", "the repository pins"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, calls, env := checkout(t, state.changes, state.release)
			err := build(repo, filepath.Join(t.TempDir(), "openrunner"), "", env, io.Discard)
			if err == nil || !strings.Contains(err.Error(), state.want) {
				t.Errorf("error: %v", err)
			}
			if _, err := os.Stat(calls); !os.IsNotExist(err) {
				t.Errorf("something was built: %v", err)
			}
		})
	}
}
