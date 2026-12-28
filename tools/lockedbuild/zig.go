package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// zigbuildVersion is the cargo-zigbuild release that CI builds with too.
const zigbuildVersion = "0.24.1"

// zigDigests holds the SHA-256 of the official archive of each zig release and
// computer, by the names of the archive. tools/icu/build.sh names the release.
var zigDigests = map[string]string{
	"aarch64-linux-0.15.2": "958ed7d1e00d0ea76590d27666efbf7a932281b3d7ba0c6b01b0ff26498f667f",
	"aarch64-macos-0.15.2": "3cc2bab367e185cdfb27501c4b30b1b0653c28d9f73df8dc91488e66ece5fa6b",
	"x86_64-linux-0.15.2":  "02aa270f183da276e5b5920b1dac44a63f1a49e55050ebde3aecc9eb82f93239",
	"x86_64-macos-0.15.2":  "375b6909fc1495d16fc2c7db9538f707456bfc3373b14ee83fdd3e22b3d43f7f",
}

// pinnedZig returns the zig release that tools/icu/build.sh asks for.
func pinnedZig(repo string) (string, error) {
	text, err := os.ReadFile(filepath.Join(repo, "tools", "icu", "build.sh"))
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(text)) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "zig_pin="); ok {
			return value, nil
		}
	}
	return "", errors.New("tools/icu/build.sh names no zig_pin")
}

// zigArchive is the name of the archive of version for this computer.
func zigArchive(version string) string {
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	system := map[string]string{"darwin": "macos", "linux": "linux"}[runtime.GOOS]
	return arch + "-" + system + "-" + version
}

// fetchZig puts the pinned zig into work and returns its program. The archive
// is unpacked only after its digest matched.
func (r runner) fetchZig(work string) (string, error) {
	version, err := pinnedZig(r.dir)
	if err != nil {
		return "", err
	}
	name := zigArchive(version)
	want, ok := zigDigests[name]
	if !ok {
		return "", fmt.Errorf("no pinned digest for zig %s", name)
	}
	archive := filepath.Join(work, "zig.tar.xz")
	url := "https://ziglang.org/download/" + version + "/zig-" + name + ".tar.xz"
	if err := r.run("curl", "-fsSL", "--retry", "3", "-o", archive, url); err != nil {
		return "", err
	}
	got, err := digest(archive)
	if err != nil {
		return "", err
	}
	if got != want {
		return "", fmt.Errorf("%s: the SHA-256 digest is %s, want %s", url, got, want)
	}
	dir := filepath.Join(work, "zig")
	if err := os.Mkdir(dir, 0o755); err != nil {
		return "", err
	}
	if err := r.run("tar", "-xJf", archive, "-C", dir, "--strip-components=1"); err != nil {
		return "", err
	}
	return filepath.Join(dir, "zig"), nil
}

func digest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), nil
}

// remove deletes what matches the patterns inside work.
func remove(work string, patterns ...string) error {
	for _, pattern := range patterns {
		found, err := filepath.Glob(filepath.Join(work, pattern))
		if err != nil {
			return err
		}
		for _, path := range found {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
		}
	}
	return nil
}

// crossBuild builds the target for another system with the pinned zig, both
// for ICU and for the binary, and a cargo-zigbuild that this build installs.
func (r runner) crossBuild(work, target string) error {
	zig, err := r.fetchZig(work)
	if err != nil {
		return err
	}
	// cargo-zigbuild looks for the zig of a Python package first; only
	// CARGO_ZIGBUILD_ZIG_COMMAND comes before that.
	r.env = append(r.env, "ZIG="+zig, "CARGO_ZIGBUILD_ZIG_COMMAND="+zig)
	if err := r.run("cargo", "install", "--locked", "cargo-zigbuild", "--version", zigbuildVersion); err != nil {
		return err
	}
	// The intermediate files of cargo-zigbuild and of ICU take more room than
	// the build of the binary, which a small disk does not have beside them.
	if err := remove(work, "zig.tar.xz", "target"); err != nil {
		return err
	}
	if err := r.run(filepath.Join(r.dir, "tools", "icu", "build.sh"), target); err != nil {
		return err
	}
	if err := remove(work, "icu/download", "icu/src-*", "icu/build-*", "zig-cache"); err != nil {
		return err
	}
	zigbuild := filepath.Join(work, "cargo", "bin", "cargo-zigbuild")
	return r.run(zigbuild, "zigbuild", "--release", "--locked", "-p", "openrunner", "--target", target)
}
