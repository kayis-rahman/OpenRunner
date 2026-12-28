// Command lockedbuild builds the openrunner binary from one commit and
// nothing that an earlier build or job left behind.
//
// Usage, in the repository:
//
//	go -C tools/lockedbuild run . [-target TRIPLE] -out FILE
//
// Without -target it builds for this computer. A Linux musl target, such as
// aarch64-unknown-linux-musl, gives a static binary, built with a zig of a
// pinned digest.
//
// The ICU sources and libraries, the crates and the build output are made new
// in a temporary folder, so each download is checked against its pinned digest
// again. Run it on a computer and account that run no CI jobs: a job of the
// same account can change the compilers and this checkout.
package main

import (
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	out := flag.String("out", "", "file the binary is written to")
	repo := flag.String("repo", "../..", "root of the repository")
	target := flag.String("target", "", "Rust target of a static Linux binary; this computer's when empty")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "lockedbuild: -out is required")
		os.Exit(2)
	}
	if err := build(*repo, *out, *target, os.Environ(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "lockedbuild:", err)
		os.Exit(1)
	}
}

// dropped names the variables that would let something from outside the
// commit into the binary. A name that ends in _ stands for every variable
// that starts with it.
var dropped = []string{
	"AR_", "AWS_LC_SYS_", "CARGO_BUILD_", "CARGO_ENCODED_RUSTFLAGS", "CARGO_HOME",
	"CARGO_PROFILE_", "CARGO_TARGET_", "CARGO_ZIGBUILD_", "CC_", "CFLAGS",
	"CXXFLAGS", "CXX_", "LDFLAGS", "OPENRUNNER_ICU_DIR", "RANLIB_", "RUSTC",
	"RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER", "RUSTFLAGS", "TARGET_",
}

func isDropped(variable string) bool {
	name, _, _ := strings.Cut(variable, "=")
	// zig reads many variables, not all of them with an underscore.
	return strings.HasPrefix(name, "ZIG") || slices.ContainsFunc(dropped, func(drop string) bool {
		return name == drop || strings.HasSuffix(drop, "_") && strings.HasPrefix(name, drop)
	})
}

// cleanEnv is env without the dropped variables, with every folder of the
// build inside work.
func cleanEnv(env []string, work string) []string {
	clean := slices.DeleteFunc(slices.Clone(env), isDropped)
	return append(clean,
		// Never link a crypto library of this computer in place of the
		// locked source.
		"AWS_LC_SYS_USE_SYSTEM=0",
		"CARGO_HOME="+filepath.Join(work, "cargo"),
		"CARGO_TARGET_DIR="+filepath.Join(work, "target"),
		"CARGO_ZIGBUILD_CACHE_DIR="+filepath.Join(work, "zigbuild-cache"),
		"OPENRUNNER_ICU_DIR="+filepath.Join(work, "icu"),
		"ZIG_GLOBAL_CACHE_DIR="+filepath.Join(work, "zig-cache"),
		"ZIG_LOCAL_CACHE_DIR="+filepath.Join(work, "zig-local-cache"),
	)
}

type runner struct {
	dir string
	env []string
	log io.Writer
}

func (r runner) command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env, cmd.Stderr = r.dir, r.env, os.Stderr
	return cmd
}

func (r runner) read(name string, args ...string) (string, error) {
	out, err := r.command(name, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (r runner) run(name string, args ...string) error {
	cmd := r.command(name, args...)
	cmd.Stdout = r.log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// pinned returns the Rust release that rust-toolchain.toml names.
func pinned(repo string) (string, error) {
	text, err := os.ReadFile(filepath.Join(repo, "rust-toolchain.toml"))
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(text)) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "channel = "); ok {
			return strings.Trim(value, `"`), nil
		}
	}
	return "", errors.New("rust-toolchain.toml names no channel")
}

// host returns the target of this computer after it checked that rustc is
// the pinned release.
func (r runner) host() (string, error) {
	want, err := pinned(r.dir)
	if err != nil {
		return "", err
	}
	version, err := r.read("rustc", "-vV")
	if err != nil {
		return "", err
	}
	fields := map[string]string{}
	for line := range strings.Lines(version) {
		if name, value, ok := strings.Cut(strings.TrimSpace(line), ": "); ok {
			fields[name] = value
		}
	}
	if fields["release"] != want {
		return "", fmt.Errorf("rustc is %q, the repository pins %q", fields["release"], want)
	}
	return fields["host"], nil
}

// build writes the binary of target to out; an empty target is this computer's.
func build(repo, out, target string, env []string, log io.Writer) error {
	repo, err := filepath.Abs(repo)
	if err != nil {
		return err
	}
	out, err = filepath.Abs(out)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "openrunner-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	r := runner{dir: repo, env: cleanEnv(env, work), log: log}

	changes, err := r.read("git", "status", "--porcelain")
	if err != nil {
		return err
	}
	if changes != "" {
		return fmt.Errorf("the checkout differs from its commit:\n%s", changes)
	}
	commit, err := r.read("git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	host, err := r.host()
	if err != nil {
		return err
	}
	switch {
	case target == "" || target == host:
		target = host
		err = r.nativeBuild(target)
	case strings.HasSuffix(target, "-unknown-linux-musl"):
		err = r.crossBuild(work, target)
	default:
		err = fmt.Errorf("%s: only Linux musl targets are built for another system", target)
	}
	if err != nil {
		return err
	}
	sum, err := copyBinary(filepath.Join(work, "target", target, "release", "openrunner"), out)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(log, "commit %s\nsha256 %x\nfile   %s\n", commit, sum, out)
	return err
}

func (r runner) nativeBuild(target string) error {
	if err := r.run(filepath.Join(r.dir, "tools", "icu", "build.sh"), target); err != nil {
		return err
	}
	return r.run("cargo", "build", "--release", "--locked", "-p", "openrunner", "--target", target)
}

// copyBinary copies the program at from to to and returns its digest.
func copyBinary(from, to string) ([]byte, error) {
	source, err := os.Open(from)
	if err != nil {
		return nil, err
	}
	defer source.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return nil, err
	}
	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return nil, err
	}
	digest := sha256.New()
	_, err = io.Copy(io.MultiWriter(target, digest), source)
	return digest.Sum(nil), errors.Join(err, target.Close())
}
