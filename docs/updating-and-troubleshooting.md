# Updating and Troubleshooting

This build of OpenRunner never updates itself. You build a newer version and install it.

## Updating OpenRunner

There is no `openrunner update` command, no update button and no automatic update. Build the newer version as [the locked build](../FORK.md#the-locked-build) describes, then run the install script of your system with `--binary` and the file that the build wrote.

### Restarting the Service After Update

You do not restart the service after an update. A running service checks `bin_link` every 5 seconds. When another binary is installed there, for example by a new run of the install script, the service does these steps:

1. It takes no new job. GitHub shows the idle registrations as offline.
2. It waits until the running jobs end. There is no time limit, and you can still cancel a job on GitHub.
3. It restarts itself on the new version with the same process ID. All registrations come online again.

Idle registrations stay offline until the longest running job ends. If you stop the service during the wait, it stops the running jobs and does not restart itself.

The automatic restart works only when the service was started through `bin_link`, as the installed `systemd` unit and `LaunchAgent` do. The service log shows `A new version is installed.` when the wait starts. If this line does not appear within 10 seconds after the update, the running version does not have the automatic restart. Restart the service once when no job runs:

=== "Linux (`systemd`)"

    ```sh
    sudo systemctl restart openrunner
    ```

=== "macOS (`LaunchAgent`)"

    ```sh
    launchctl kickstart -k "gui/$(id -u)/com.openrunner.agent"
    ```

=== "Windows"

    ```powershell
    Restart-Service openrunner
    ```

## Troubleshooting

Start with [`openrunner doctor`](cli.md#openrunner-doctor). It checks the settings, Docker, SELinux, the connection to GitHub, and each registration, and it names the reason of every problem it finds:

```sh
sudo -u openrunner openrunner doctor
```

### `Container operations are disabled in host execution mode` or `Container operations are only supported on Linux runners`

- **Cause**: A job declared `container:` or `services:`, or used a Docker action while `execution_mode = "host"` is active, or the registration runs on Windows, which refuses containers in every mode.
- **Fix**: Set `execution_mode = "auto"` or `"container"` on Linux (globally or under `[registrations.<name>]`) if Docker is installed, or target a Linux runner label (`[self-hosted, Linux, openrunner]`) for container workloads.

### Docker permission errors (`permission denied` on Docker socket)

- **Cause**: On Linux, the `openrunner` user is not in the `docker` group or the Docker daemon was installed after `deploy/install.sh`.
- **Fix**: Add the user and restart both groups/services:
  ```sh
  sudo usermod -aG docker openrunner
  sudo systemctl restart openrunner
  ```

### SELinux denies executing the binary from `systemd`

- **Cause**: On SELinux-enforcing hosts, `<data_dir>/versions` lacks the `bin_t` label (for example after moving `data_dir` to a custom directory).
- **Fix**: Apply persistent `bin_t` labeling:
  ```sh
  sudo semanage fcontext -a -t bin_t '/var/lib/openrunner/versions(/.*)?'
  sudo restorecon -RF /var/lib/openrunner/versions
  ```

### `running scripts is disabled on this system` on Windows

- **Cause**: Windows 10 and 11 run no PowerShell script by default. `install.ps1` allows them for the service, but a policy of your organization comes first. A service without this setting was not installed with `install.ps1`.
- **Fix**: Run `install.ps1` with `-Apply` again and restart the service when no job runs. If a policy forbids scripts, ask its administrator, or use `shell: cmd` or `shell: bash` in the steps.

### Registration fails with existing name

- **Cause**: A runner with the same name already exists in GitHub for that target.
- **Fix**: Pass `--replace` to `openrunner configure`, or specify a unique `--name <runner-name>` and `--registration <dir-name>`.

### Proxy is ignored for `ALL_PROXY`

- **Cause**: OpenRunner reads `https_proxy`/`HTTPS_PROXY`, `http_proxy`/`HTTP_PROXY`, and `no_proxy`/`NO_PROXY`, and intentionally ignores `ALL_PROXY`.
- **Fix**: Export `https_proxy` and `http_proxy` (plus `no_proxy` if needed) in the service environment.

### `LaunchAgent` ignores manual `config.toml` edits

- **Cause**: `openrunner` was run interactively without `OPENRUNNER_CONFIG="$HOME/.config/openrunner/config.toml"`, so the CLI fell back to `/etc/openrunner/config.toml` defaults instead of the user `LaunchAgent` config.
- **Fix**: Always pass `OPENRUNNER_CONFIG="$HOME/.config/openrunner/config.toml"` when running `configure`, `remove`, `reload`, `list`, `status`, `doctor`, `settings`, or `set` for a macOS `LaunchAgent` install. The `openrunner` command that Homebrew installs does this itself.

### `Fork pull request jobs are disabled for this registration.`

- **Cause**: The registration name is listed in `fork_pull_requests_disabled` (`OPENRUNNER_FORK_PULL_REQUESTS_DISABLED`) and a pull request originated from a fork.
- **Fix**: This protection is working as configured. Only remove the registration from `fork_pull_requests_disabled` if you trust external fork workflows on that runner.
