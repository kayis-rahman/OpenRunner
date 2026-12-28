# Quick Start

This guide gets an OpenRunner instance installed, registered, and executing jobs in minutes on Linux (`x64` or `arm64`), Apple Silicon macOS (`arm64`), or Windows (`x64` or `arm64`).

## Prerequisites

- A `github.com` repository, organization, or enterprise where you can create a runner registration token.
- A checkout of [this fork](https://github.com/kayis-rahman/OpenRunner) and what its [locked build](https://github.com/kayis-rahman/OpenRunner/blob/main/FORK.md#the-locked-build) needs.
- Optional: Docker if your workflows use `container:`, `services:`, or Docker/Dockerfile actions. Plain jobs run directly on the host without Docker under the default `auto` execution mode.

## 1. Build the Binary

This fork publishes no releases, so build the binary from its source. Do not install a download or a Homebrew cask of the upstream project: it is not this fork's code.

```sh
git clone https://github.com/kayis-rahman/OpenRunner.git
cd OpenRunner
```

On Linux and macOS, run the [locked build](https://github.com/kayis-rahman/OpenRunner/blob/main/FORK.md#the-locked-build) on a computer and account that run no CI jobs. The commands below expect the binary at `$HOME/openrunner-build/openrunner`. On a separate server, copy the binary there and check out the same commit for the install scripts.

The locked build does not cover Windows. [Build the Windows binary from source](installation.md#windows-binary), install it as [Windows](installation.md#windows) describes, and continue with [step 3](#3-add-a-registration).

## 2. Install the System Files and Service

Both deploy scripts run in dry-run mode by default so you can inspect every action before writing to disk. Pass `--apply` when ready.

=== "Linux (`systemd`)"

    ```sh
    sudo deploy/install.sh --binary "$HOME/openrunner-build/openrunner" --version <version>
    sudo deploy/install.sh --binary "$HOME/openrunner-build/openrunner" --version <version> --apply
    ```

    This creates the `openrunner` user (adding it to the `docker` group if present), creates `/etc/openrunner/config.toml` (`0600`), installs `/var/lib/openrunner/versions/<version>/openrunner`, links `/usr/local/bin/openrunner`, applies SELinux `bin_t` labels if enforcing, and installs `openrunner.service`.

=== "macOS (`LaunchAgent`)"

    ```sh
    deploy/install-macos.sh --binary "$HOME/openrunner-build/openrunner" --version <version>
    deploy/install-macos.sh --binary "$HOME/openrunner-build/openrunner" --version <version> --apply
    ```

    This installs `$HOME/.local/share/openrunner/versions/<version>/openrunner`, writes `$HOME/.config/openrunner/config.toml` (`0600`), links `$HOME/.local/bin/openrunner`, and installs and loads `com.openrunner.agent`.

## 3. Add a Registration

Obtain a registration token from GitHub (**Settings -> Actions -> Runners -> New self-hosted runner**), then register the runner:

=== "Linux (`systemd`)"

    ```sh
    sudo -u openrunner openrunner configure \
      --unattended \
      --url https://github.com/<org>/<repo> \
      --token <token> \
      --registration <name>
    ```

=== "macOS (`LaunchAgent`)"

    ```sh
    OPENRUNNER_CONFIG="$HOME/.config/openrunner/config.toml" \
      "$HOME/.local/bin/openrunner" configure \
      --unattended \
      --url https://github.com/<org>/<repo> \
      --token <token> \
      --registration <name>
    ```

=== "Windows"

    In PowerShell as an administrator:

    ```powershell
    openrunner configure --unattended --url https://github.com/<org>/<repo> --token <token> --registration <name>
    ```

Add more registrations by re-running `configure` with a different `--registration <name>`. All registrations under the same `data_dir` are served by a single OpenRunner process. A running service takes a new registration within a few seconds, without a restart.

## 4. Start the Service

=== "Linux (`systemd`)"

    ```sh
    sudo systemctl enable --now openrunner
    sudo systemctl status openrunner
    ```

=== "macOS (`LaunchAgent`)"

    ```sh
    launchctl kickstart -k "gui/$(id -u)/com.openrunner.agent"
    launchctl print "gui/$(id -u)/com.openrunner.agent"
    ```

=== "Windows"

    `install.ps1` already started the service:

    ```powershell
    openrunner status
    ```

In GitHub (**Settings -> Actions -> Runners**), confirm that your runner appears with status **Idle** and includes the `openrunner` label.

## 5. Run a Test Workflow

Create `.github/workflows/openrunner-smoke.yml` in the registered repository:

```yaml
name: OpenRunner smoke test
on: workflow_dispatch

jobs:
  smoke:
    runs-on: [self-hosted, openrunner]
    steps:
      - uses: actions/checkout@v4
      - run: echo "Running on ${{ runner.os }} ${{ runner.arch }}"
```

## Next Steps

- Review [Configuration](configuration.md) to tune `execution_mode`, `cache_max_size`, or `metrics_listen`.
- Review [Execution Modes](execution-modes.md) to see how `auto`, `host`, and `container` select host vs Docker execution.
- Review [Security and Hooks](security-and-hooks.md) to block fork pull requests on sensitive registrations or attach lifecycle hooks.
