# This fork

This is a fork of [Open-Runner/OpenRunner](https://github.com/Open-Runner/OpenRunner). It starts from version 1.7.1 and is built from source. The documentation in `docs/` describes it; the website and the releases of the upstream project do not.

## What differs

- **No self-update.** The `openrunner update` command, the update button, the MCP tool `install_update` and the settings `auto_update` and `update_url` are gone. An old config file that names them still loads.
- **Default job image.** A container job that names no image runs in the official `ubuntu:24.04`, pinned by digest. It has far fewer tools than the upstream job images, so name an image or set `default_image`.
- **Secrets.** Jobs do not inherit the runner's own `ACTIONS_RUNNER_INPUT_*` and `OPENRUNNER_*` variables. A just-in-time config and its private key are masked in logs, and annotation titles and file names are masked too.
- **Job-started hook.** A job that the hook refuses runs no step at all, also none with `always()` and no `pre` script of an action.
- **Runner process.** On Linux it is not dumpable, so job steps of the same user cannot read its environment in `/proc`. A launcher that starts it should `exec` it, or the launcher keeps its own copy of what it passed on.
- **Tool cache.** A service whose jobs all run on the machine itself starts no root container to repair the owner of the cache.
- **Files.** Step scripts, event files and command files can be read by their owner only.
- **Other hardening.** No metrics listener for a just-in-time run, relative `PATH` entries are ignored, a chain of links in an archive cannot leave its folder, and no withdrawn crate is in `Cargo.lock`.
- **Agent plugin.** The README installs it from this fork, not from the upstream project, and its skill points to this fork's documentation and build steps.
- **Links.** The README files, the Quick Start and installation pages, the help link of the web interface, the plugin manifests, the homepage of the GitHub App that the server registers, the package homepage, the crate repository and the site configuration lead to this fork.
- **Checks and releases.** CI and CodeQL run on GitHub-hosted machines. The fork publishes no releases, packages, images or website.

## The locked build

Build the binary that serves real jobs on a computer and account that run no CI jobs: a job of the same account could change the compilers or the checkout.

You need Git, Go 1.27 or later, the Rust release that `rust-toolchain.toml` pins, and a C and C++ compiler with `make`. In a clean checkout of the commit you want, run:

```sh
go -C tools/lockedbuild run . -out "$HOME/openrunner-build/openrunner"
```

It refuses a checkout with local changes and another Rust release. It builds ICU and the crates in a new temporary folder, so every download is checked against its pinned digest again, links the locked AWS-LC source and builds with `cargo --locked`. It prints the commit and the SHA-256 of the binary. It covers Linux and macOS.

For a static Linux binary for another computer, such as an ARM64 board, name its target:

```sh
go -C tools/lockedbuild run . -target aarch64-unknown-linux-musl -out "$HOME/openrunner-build/openrunner-linux-arm64"
```

The `x86_64-unknown-linux-musl` target works the same way. It downloads the zig that `tools/icu/build.sh` names, checks its pinned SHA-256, installs the pinned cargo-zigbuild with its locked crates into the temporary folder, and needs `curl` and a `tar` that reads `xz`. No zig or cargo-zigbuild of the computer is used.

Install the file with the install script of your system, for example:

```sh
deploy/install-macos.sh --binary "$HOME/openrunner-build/openrunner"
```

See [Installation](docs/installation.md) for the options.

## Taking changes from upstream

`.github/upstream-openrunner.sha` holds the last upstream commit that this fork took. An outside check compares it with the `main` branch of the upstream project once a day.

1. Every new upstream commit is read as a diff and reviewed by Claude Sonnet at medium effort, or at high effort when the fork's maintainer agrees, with an eye on new network destinations, downloads, secrets, permissions and dependencies.
2. Only reviewed changes are merged, through a pull request that passes CI and CodeQL and moves the recorded commit. A change that brings back self-update is left out.
3. The same check follows [RustSec](https://rustsec.org/) advisories, security releases of Node.js 24 (the pinned Node.js only moves with a new build) and of ICU.

No change is offered to the upstream project without the agreement of this fork's maintainer for that pull request.
