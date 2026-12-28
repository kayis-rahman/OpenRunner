package main

// Intent: the approved Pi plan builds a static aarch64 binary with a pinned
// zig and cargo-zigbuild, taking no zig, cache or compiler from outside.

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const muslTarget = "aarch64-unknown-linux-musl"

// crossCheckout adds to checkout the stand-ins of a cross build: curl serves
// an archive that holds a zig, and cargo installs a cargo-zigbuild. Each
// writes what it was called with and the variables that choose a compiler.
func crossCheckout(t *testing.T) (repo, calls string, env []string) {
	t.Helper()
	repo, calls, env = checkout(t, "", "1.2.3")
	root := filepath.Dir(repo)
	bin := filepath.Join(root, "bin")

	release := filepath.Join(root, "release", "zig-release")
	script(t, filepath.Join(release, "zig"), "")
	archive := filepath.Join(root, "zig.tar.xz")
	if out, err := exec.Command("tar", "-cJf", archive, "-C", filepath.Dir(release), "zig-release").CombinedOutput(); err != nil {
		t.Fatalf("tar: %v: %s", err, out)
	}
	record := `printf '%s|%s|%s|%s|%s|%s|%s\n' "$(basename "$0") $*" "${ZIG-unset}" "${CARGO_ZIGBUILD_ZIG_COMMAND-unset}" "${ZIG_GLOBAL_CACHE_DIR-unset}" "${CARGO_ZIGBUILD_CACHE_DIR-unset}" "${CC_aarch64_unknown_linux_musl-unset}" "${ZIGFLAGS-unset}" >> "` + calls + `"
`
	script(t, filepath.Join(bin, "curl"), record+`while [ "$1" != -o ]; do shift; done
cp "`+archive+`" "$2"`)
	script(t, filepath.Join(bin, "cargo"), record+`mkdir -p "$CARGO_HOME/bin"
cat > "$CARGO_HOME/bin/cargo-zigbuild" <<'END'
#!/bin/sh
set -eu
`+record+`mkdir -p "$CARGO_TARGET_DIR/`+muslTarget+`/release"
echo static > "$CARGO_TARGET_DIR/`+muslTarget+`/release/openrunner"
END
chmod +x "$CARGO_HOME/bin/cargo-zigbuild"`)
	// The line that the real script names its zig release on.
	script(t, filepath.Join(repo, "tools", "icu", "build.sh"), "zig_pin=4.5.6\n"+record)

	content, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	name := zigArchive("4.5.6")
	zigDigests[name] = fmt.Sprintf("%x", sha256.Sum256(content))
	t.Cleanup(func() { delete(zigDigests, name) })

	env = append(env,
		"ZIG=/planted/zig", "ZIGFLAGS=planted", "ZIG_GLOBAL_CACHE_DIR=/planted/zig-cache",
		"CARGO_ZIGBUILD_ZIG_COMMAND=/planted/zig", "CARGO_ZIGBUILD_CACHE_DIR=/planted/zigbuild",
		"CC_aarch64_unknown_linux_musl=/planted/cc")
	return repo, calls, env
}

func TestCrossBuildUsesOnlyThePinnedZig(t *testing.T) {
	repo, calls, env := crossCheckout(t)
	out := filepath.Join(t.TempDir(), "openrunner")

	if err := build(repo, out, muslTarget, env, io.Discard); err != nil {
		t.Fatal(err)
	}

	text, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(text)), "\n")
	want := []string{
		"curl -fsSL",
		"cargo install --locked cargo-zigbuild --version 0.24.1",
		"build.sh " + muslTarget,
		"cargo-zigbuild zigbuild --release --locked -p openrunner --target " + muslTarget,
	}
	if len(lines) != len(want) {
		t.Fatalf("calls: %q", lines)
	}
	for i, line := range lines {
		fields := strings.Split(line, "|")
		if !strings.HasPrefix(fields[0], want[i]) {
			t.Errorf("call %d is %q, want %q", i, fields[0], want[i])
		}
		if fields[5] != "unset" || fields[6] != "unset" {
			t.Errorf("%s: CC=%q ZIGFLAGS=%q", want[i], fields[5], fields[6])
		}
		folders := []string{fields[3], fields[4]}
		// curl fetches the zig, so only the calls after it have one.
		if i > 0 {
			folders = append(folders, fields[1], fields[2])
		}
		for _, folder := range folders {
			if !strings.Contains(folder, "openrunner-build-") {
				t.Errorf("%s uses %q", want[i], folder)
			}
		}
	}
	program, err := os.ReadFile(out)
	if err != nil || string(program) != "static\n" {
		t.Errorf("binary: %q, %v", program, err)
	}
}

func TestCrossBuildRefusesAZigWithAnotherDigestAndAnotherSystem(t *testing.T) {
	for name, state := range map[string]struct{ target, digest, want string }{
		"digest": {muslTarget, strings.Repeat("0", 64), "the SHA-256 digest is"},
		"no pin": {muslTarget, "", "no pinned digest for zig"},
		"system": {"x86_64-pc-windows-msvc", "", "only Linux musl targets"},
	} {
		t.Run(name, func(t *testing.T) {
			repo, calls, env := crossCheckout(t)
			if state.digest == "" {
				delete(zigDigests, zigArchive("4.5.6"))
			} else {
				zigDigests[zigArchive("4.5.6")] = state.digest
			}
			err := build(repo, filepath.Join(t.TempDir(), "openrunner"), state.target, env, io.Discard)
			if err == nil || !strings.Contains(err.Error(), state.want) {
				t.Errorf("error: %v", err)
			}
			text, _ := os.ReadFile(calls)
			if strings.Contains(string(text), "cargo") || strings.Contains(string(text), "build.sh") {
				t.Errorf("something was built: %s", text)
			}
		})
	}
}

// A new zig_pin needs the digests of its archives, and the locked build and CI
// use one cargo-zigbuild.
func TestThePinsFollowTheRepository(t *testing.T) {
	zig, err := pinnedZig("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, computer := range []string{"aarch64-linux-", "aarch64-macos-", "x86_64-linux-", "x86_64-macos-"} {
		if zigDigests[computer+zig] == "" {
			t.Errorf("no digest for zig %s%s", computer, zig)
		}
	}
	ci, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ci), "CARGO_ZIGBUILD_VERSION: "+zigbuildVersion+"\n") {
		t.Errorf("CI uses another cargo-zigbuild than %s", zigbuildVersion)
	}
}
