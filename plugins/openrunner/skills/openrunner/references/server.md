# Server procedures

`HOST` is the SSH host alias the user gave. `OWNER/REPO` is the repository. `NAME` is a registration name. Run every command from the local machine. The server may have no `rg`, Python or Ruby, so the remote parts use POSIX shell tools only (`sed`, `awk`, `tr`, `find`, `stat`) plus `systemctl`, `docker` and `curl`.

These procedures are for a Linux server with `systemd`. Section 8 has the differences on a Mac and when the server is the computer you work on. On a Windows server run none of them: give the user the `openrunner configure` command for PowerShell as an administrator, and check the result with the runner list of the repository.

The commands of `openrunner` run as the service user, because its files and its socket are closed to other users. The examples use the user `openrunner`; the inventory prints the one of the unit. They also use the full path `/usr/local/bin/openrunner`, because sudo's `secure_path` can miss it (facts 26). A non-root SSH user needs passwordless sudo; without it, list the commands for the user. When the inventory prints another config path than `/etc/openrunner/config.toml`, put `env OPENRUNNER_CONFIG=PATH` in front of each `openrunner` command.

Wrap every SSH call as `ssh -o BatchMode=yes -o ConnectTimeout=15 HOST '...'`. `BatchMode` makes a missing key fail at once instead of waiting for a password prompt. Pipe every output you show the user through `sed -E 's/([0-9]{1,3}\.){3}[0-9]{1,3}/<IP>/g'`.

## 1. Connection test

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'id -un; uname -sm; . /etc/os-release 2>/dev/null && echo "$PRETTY_NAME"'
```

Exit code 0 means the SSH path is usable. Any other exit code: show the user the error line and continue on the no-SSH path.

## 2. Read-only inventory

One SSH call. It changes nothing on the server. It hides the hashes of the web interface and of the MCP token, and the values of `extra_env` (facts 11, 37). Never print `config.toml` in another way.

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST '
cd /
bin=$(command -v openrunner 2>/dev/null || echo /usr/local/bin/openrunner)
unit() { systemctl show openrunner -p "$1" --value 2>/dev/null; }
unit_env() { unit Environment | tr " " "\n" | sed -n "s/^$1=//p"; }
user=$(unit User); user=${user:-openrunner}
as_user() { if [ "$(id -u)" = 0 ]; then runuser -u "$user" -- "$@"; else sudo -n -u "$user" "$@"; fi; }
hide() { sed -E "s/^( *(web_admin_password_hash|mcp_token_hash) *=).*/\1 <hidden>/; s/^(extra_env --registration [^ ]+ +[^= ]+=).*/\1<hidden>/; /extra_env\]/,/^ *\[/s/^( *[A-Za-z_][A-Za-z0-9_]* *=).*/\1 <hidden>/; s/^( *([^ ]*\.)?extra_env[^=]*=).*/\1 <hidden>/"; }
echo "== binary $bin"; as_user "$bin" --version 2>&1
echo "== unit"; systemctl show openrunner -p ActiveState -p User -p NoNewPrivileges -p ProtectSystem -p ProtectHome -p ReadWritePaths -p PrivateTmp 2>&1
echo "== unit environment names"; unit Environment | tr " " "\n" | sed -n "s/=.*//p"
cfg=$(unit_env OPENRUNNER_CONFIG); cfg=${cfg:-/etc/openrunner/config.toml}
echo "== config $cfg"; as_user stat -c "%U:%G %a" "$cfg" 2>&1; as_user cat "$cfg" 2>&1 | hide
data=$(unit_env OPENRUNNER_DATA_DIR)
[ -n "$data" ] || data=$(as_user sed -n "s/^data_dir *= *\"\(.*\)\"/\1/p" "$cfg" 2>/dev/null)
data=${data:-/var/lib/openrunner}
own() { as_user env OPENRUNNER_CONFIG="$cfg" OPENRUNNER_DATA_DIR="$data" "$bin" "$@" 2>&1; }
echo "== registrations in $data"; own list || as_user find "$data/registrations" -name .runner | while read -r f; do echo "$f $(as_user cat "$f" | tr -d "\r" | sed -n "s/.*\"gitHubUrl\" *: *\"\([^\"]*\)\".*/\1/p")"; done
echo "== status"; own status
echo "== settings"; own settings | hide
echo "== resources"; nproc; free -m | sed -n 2p; df -h "$data" | tail -1
echo "== docker"; as_user docker info --format "{{.ServerVersion}}" 2>&1
echo "== root-owned shared dirs"; as_user find "$data" -maxdepth 3 -user root -not -path "*/versions/*" 2>/dev/null
echo "== GitHub App"; as_user test -f "$data/github-app.json" && echo connected || echo "not connected"
'
```

`list`, `status` and `settings` exist in version 1.3.0 and later (facts 35). On an older version, `list` fails and the call reads the addresses from the `.runner` files instead.

Record from the output: the binary version, the unit `User` and hardening values, any `Environment=` keys that start with `OPENRUNNER_` (they override the file, see facts 8), the global `execution_mode` (missing means `auto`), `default_image` (when it is missing, facts 14 and 30 name the default of the version), `label` (missing means `openrunner`), `fork_pull_requests_disabled`, `max_concurrent_jobs` and `min_free_disk` (facts 1), `cache_server`, `keep_workspace`, `metrics_listen`, every `[registrations.*]` table, the registration names with their addresses, which registrations `status` does not show as connected, CPU count, total and available memory, free disk, Docker version, root-owned shared directories (facts 21), and whether the server is connected with a GitHub App (facts 33).

## 3. Tool probes

Probe the commands that the workflow steps call (the list from Step 2 of the skill). Replace `TOOLS` with that list.

In the job image (container mode). Probe only when the image is already on the server, because `docker run` downloads a missing image, and an image like `catthehacker/ubuntu` is several GB:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST '
img=IMAGE
docker image inspect "$img" --format "{{.Size}}" >/dev/null 2>&1 || { echo "image not present: $img"; exit 0; }
docker run --rm --entrypoint sh "$img" -c "id -un; for t in TOOLS; do command -v \$t >/dev/null || echo missing: \$t; done; echo probe_done"
'
```

To check that a missing tool can be installed, run the install in a throwaway container. `--rm` deletes the container and everything the install wrote into it:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'docker run --rm IMAGE sh -c "apt-get update -qq >/dev/null 2>&1 && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq PACKAGES >/dev/null 2>&1; echo install_exit=\$?"'
```

On the host (host mode). Probe as the service user, never as root, because a host job runs as that user:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST '
as_user() { if [ "$(id -u)" = 0 ]; then runuser -u openrunner -- "$@"; else sudo -n -u openrunner "$@"; fi; }
as_user sh -c "for t in TOOLS; do command -v \$t >/dev/null || echo missing: \$t; done; echo probe_done"
'
```

## 4. Idle check

Needed only before a restart (section 7). The service may restart only when no job runs on any registration of the server (facts 3).

In version 1.3.0 and later, `status` shows each registration as `idle` or with its job. It covers the registrations on Gitea and Forgejo too:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'sudo -n -u openrunner /usr/local/bin/openrunner status'
```

In an older version with `metrics_listen` set:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'curl -s http://METRICS_LISTEN/metrics | awk "/^openrunner_jobs_running /{print \$2}"'
```

`0` means idle. Without metrics, ask GitHub for every registration URL from the inventory (repository URLs use `repos/OWNER/REPO`, organization URLs use `orgs/ORG`):

```sh
gh api repos/OWNER/REPO/actions/runners --jq '.runners[] | {name, status, busy}'
```

Idle means every runner of every registration of the server shows `"busy": false`.

When the server is busy, wait with one bounded background loop that polls every 30 seconds for at most 60 minutes, then report and stop if it is still busy.

## 5. Config edit

First make a backup. The commands below and in section 7 use the default path `/etc/openrunner/config.toml`; use the path that the inventory printed after `== config`.

```sh
stamp=$(date +%Y%m%d-%H%M%S)
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST "sudo -n cp -p /etc/openrunner/config.toml /etc/openrunner/config.toml.bak-$stamp && sudo -n ls -l /etc/openrunner/config.toml.bak-$stamp"
```

When the unit sets an `OPENRUNNER_*` variable for a key you want to change, the change of the file has no effect (facts 8). Stop and ask the user before you touch the unit.

### Version 1.3.0 or later: `openrunner set`

Each command changes one setting, keeps the comments of the file, refuses a wrong value, and applies the change to the running service at once (facts 35):

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST '
set_() { sudo -n -u openrunner /usr/local/bin/openrunner set "$@"; echo "set_exit=$?"; }
set_ fork_pull_requests_disabled "OLD-NAMES,NAME,NAME-2"
set_ execution_mode host --registration NAME
set_ cpus 2 --registration NAME
set_ memory 2GB --registration NAME
'
```

- `fork_pull_requests_disabled` takes the whole list. Write the names that the inventory showed in front of the new ones, because a name that is missing loses its protection.
- For a public repository, set this list before the registration of section 6. It takes the name of a registration that does not exist yet.
- `--registration` works only for a registration that exists, so set these values after section 6. No job is lost in between, because the workflow is pushed later.
- `cpus` and `memory` limit container jobs only. Set only values that differ from the global ones.
- To undo a change, set the old value again. The value `""` removes a value of a registration.

### Older versions: the file

When a newer version would help (the facts that name a version), say so: the user builds and installs it, because OpenRunner does not update itself. The file can hold the hashes of facts 37: do not show the user its content, and delete the local copy at the end.

Edit the file locally with the file tools, never with `sed` or a heredoc on the server. These commands need `root` on the server:

```sh
work=$(mktemp -d /tmp/openrunner-cfg.XXXXXXXX)
scp -q HOST:/etc/openrunner/config.toml "$work/config.toml"
```

Edit `$work/config.toml`:

- Global keys (`execution_mode`, `default_image`, `fork_pull_requests_disabled`) stay above the first `[registrations.*]` header (facts 10).
- Add one table per new registration only when it needs a value that differs from the global one:

```toml
[registrations.NAME]
execution_mode = "host"   # only when it differs from the global execution_mode
cpus = 2                  # container jobs only
memory = "2GB"            # container jobs only
```

- For a public repository, add every registration name of that repository to `fork_pull_requests_disabled`.

Upload with the owner and mode the inventory recorded (`stat -c "%U:%G %a"`), and replace the file in one rename:

```sh
scp -q "$work/config.toml" HOST:/etc/openrunner/config.toml.new
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'cd /etc/openrunner && chown OWNER_GROUP config.toml.new && chmod MODE config.toml.new && mv config.toml.new config.toml && stat -c "%U:%G %a" config.toml'
rm -r "$work"
```

## 6. Registration

Request one registration token per registration (a token expires after one hour). The token goes from `gh` to the server on stdin and reaches `openrunner` only through `ACTIONS_RUNNER_INPUT_TOKEN`, so it is never printed and never appears in a process argument list. Run it in zsh or bash with `pipefail`, so a failed token request stops the command.

```sh
set -o pipefail
gh api -X POST repos/OWNER/REPO/actions/runners/registration-token --jq .token \
| ssh -o BatchMode=yes -o ConnectTimeout=15 HOST '
IFS= read -r t; [ -n "$t" ] || { echo "empty token" >&2; exit 1; }
export ACTIONS_RUNNER_INPUT_TOKEN="$t"; unset t
sudo -n -u openrunner --preserve-env=ACTIONS_RUNNER_INPUT_TOKEN /usr/local/bin/openrunner configure --unattended --url https://github.com/OWNER/REPO --name NAME --registration NAME
echo "configure_exit=$?"
'
```

Use the binary path from the inventory. For a repository on Gitea or Forgejo, use the command of `references/gitea.md`, Step 6.

Name the registrations `<server>-<repo>` and, for parallel ones, `<server>-<repo>-2`, `<server>-<repo>-3` and so on. Keep any name that already exists for this repository. A name that GitHub already knows needs `--replace` (docs: `updating-and-troubleshooting.md`).

## 7. Apply and verify

The version from the inventory and the changed keys decide the way (facts 2).

Version 1.1.0 or later, and no changed key that needs a restart: no restart and no idle check. The service takes the config edit and the new registrations by itself within a few seconds; the reload does it at once and prints the result, and running jobs go on:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'sudo -n -u openrunner /usr/local/bin/openrunner reload; echo "reload_exit=$?"; sleep 8; sudo -n journalctl -u openrunner --since "-60s" --no-pager -o cat | tail -40'
gh api repos/OWNER/REPO/actions/runners --jq '.runners[] | {name, status, busy, labels: [.labels[].name]}'
```

Expected: `reload_exit=0`, one `[NAME] Listening for Jobs` line per new registration (with `log_format = "json"`, one object with `registration` and that `message`), and every registration of this repository `online` with the expected labels. When the reload reports an error, the service keeps its old settings: restore the backup of section 5, reload again and report both outputs.

In version 1.3.0 and later, also run `openrunner status` (each new registration `connected`) and, when something is wrong, `openrunner doctor`: it names the reason of a problem with the settings, Docker, the connection or a registration.

A version before 1.1.0 does not read a changed config by itself and needs the restart below.

For such a version, or when a changed key needs a restart, run the idle check of section 4 directly before the restart:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'sudo -n systemctl restart openrunner; sleep 8; systemctl is-active openrunner; sudo -n journalctl -u openrunner --since "-60s" --no-pager -o cat | tail -40'
gh api repos/OWNER/REPO/actions/runners --jq '.runners[] | {name, status, busy, labels: [.labels[].name]}'
```

Expected: `active`, one `[NAME] Listening for Jobs` line per registration of the server, and every registration of this repository `online` with the expected labels.

When the service does not come back `active`, restore the backup, restart again and report both outputs:

```sh
ssh -o BatchMode=yes -o ConnectTimeout=15 HOST 'sudo -n cp -p /etc/openrunner/config.toml.bak-STAMP /etc/openrunner/config.toml && sudo -n systemctl restart openrunner; sleep 8; systemctl is-active openrunner'
```

## 8. A Mac, or the computer you work on

When the user says that OpenRunner runs on the computer you work on, run the commands without the `ssh ... HOST '...'` around them. On a Linux computer nothing else changes. When `sudo -n` fails there, give the user the command to run in a terminal of their own.

A Mac has no `systemd`, no service user and no `sudo` in these commands (facts 36). Set these two names first, and use `"$or"` in place of `sudo -n -u openrunner /usr/local/bin/openrunner`:

```sh
export OPENRUNNER_CONFIG="$HOME/.config/openrunner/config.toml"
or="$HOME/.local/bin/openrunner"
```

Inventory:

```sh
hide() { sed -E 's/^(extra_env --registration [^ ]+ +[^= ]+=).*/\1<hidden>/'; }
"$or" --version; "$or" list; "$or" status; "$or" settings | hide
sysctl -n hw.ncpu hw.memsize; df -h "$HOME/.local/share/openrunner" | tail -1
docker info --format '{{.ServerVersion}}' 2>&1
```

- **Probes**: run `command -v` for each tool in the environment of the service, not in your shell, because the `PATH` can differ: `launchctl print "gui/$(id -u)/com.openrunner.agent" | sed -n 's/^[[:space:]]*PATH => //p' | tail -1` shows it, and nothing else of the environment.
- **Config and registration**: `"$or" set ...` and `"$or" configure ...` as in sections 5 and 6, with the token in `ACTIONS_RUNNER_INPUT_TOKEN`.
- **Log**: `tail -40 "$HOME/Library/Logs/openrunner/openrunner.out.log"` in place of `journalctl`.
- **Restart**, only after the idle check: `launchctl kickstart -k "gui/$(id -u)/com.openrunner.agent"`.
