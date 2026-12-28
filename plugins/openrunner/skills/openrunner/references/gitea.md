# Repositories on Gitea and Forgejo

Read this file only when the repository is on a Gitea or Forgejo server. It replaces parts of `SKILL.md`, step by step. A step or a part that this file does not name stays as `SKILL.md` says.

`SITE` is the web address of the server, for example `https://git.example.com`. `OWNER/REPO`, `HOST` and `NAME` are the same as in `references/server.md`. `KIND` is `gitea` or `forgejo`.

## Facts

These facts have their own numbers with a `G`. "Measured" means Gitea 1.27.0 and 28.5.0 and Forgejo 15.0.15 and 17.0.5.

- **G1. Versions.** OpenRunner serves these servers in version 1.7.0 and later. In 1.6.1 and older versions, `configure` has no `--server-type`. The server needs Gitea 1.27.0 or later, or Forgejo 15 or later, with Actions turned on. Docs: `gitea.md`.
- **G2. Address.** `--url` tells whose jobs the registration takes: `SITE/OWNER/REPO`, `SITE/ORG`, or `SITE` for the whole server. Docs: `gitea.md`, "Adding a Registration".
- **G3. Labels.** A label names the place of its jobs: `NAME:host` runs them on the machine, `NAME:docker://IMAGE` in a container of the image. The workflow uses only the part before the first `:`. `--labels` replaces the default labels, and `self-hosted` and `openrunner` are not added by themselves. Without `--labels`, a registration gets `ubuntu-latest`, `ubuntu-26.04`, `ubuntu-24.04` and `ubuntu-22.04`, and their jobs run in a container of the `default_image` that was set at that moment. To change labels later, register again with `--replace`. Docs: `gitea.md`, "Labels".
- **G4. Mode.** With `execution_mode = "auto"` the label decides. With `host`, a job whose label names an image fails. With `container`, a job whose label names the host fails, unless the job has a `container:` of its own. Docs: `gitea.md`, "Labels". Measured in `auto`: with a `NAME:host` label, a job with `container:` ran in its image and a job with `services:` ran in a container of `default_image`.
- **G5. Workflow directory.** The server reads only the first directory that exists. Forgejo: `.forgejo/workflows`, `.gitea/workflows`, `.github/workflows`. Gitea: `.gitea/workflows`, `.github/workflows`, unless its administrator set `WORKFLOW_DIRS`. Source of both servers: `modules/actions/workflows.go`, and `modules/setting/actions.go` of Gitea.
- **G6. Registration.** Gitea takes a registration token or an access token. Forgejo takes an access token, or the UUID and the token of a runner that the user created on the server; its registration tokens are not supported. The access token needs the scope `write:repository` for a repository, `write:organization` for an organization, `write:admin` for the whole server. OpenRunner does not save it. Docs: `gitea.md`. Measured: both ways with the token on stdin.
- **G7. Certificates.** Without an option, OpenRunner reaches the server only over `https` with a certificate that the system trusts. `--ca-file PATH` takes the PEM file of a private certificate authority. JavaScript actions trust it too, but programs of a `run:` step, such as `curl`, do not. `--allow-http` permits `http`: the tokens, the secrets of the jobs and the logs are then not encrypted on the way. Docs: `gitea.md`, "Servers with `http` or a Private Certificate Authority".
- **G8. Actions.** `uses: owner/repo@ref` comes from the address that the server names: `github.com` for Gitea and `data.forgejo.org` for Forgejo, unless its administrator changed it. A full address works too. An action that is written in Go needs Go on the machine or in the image. Docs: `gitea.md`, "Actions".
- **G9. Artifacts.** On Gitea, `actions/upload-artifact` and `actions/download-artifact` work. On Forgejo, use `forgejo/upload-artifact@v4` and `forgejo/download-artifact@v4`; `actions/upload-artifact` works in the versions 4 and 5 only. Docs: `gitea.md`, "Actions".
- **G10. Caches.** These servers have no storage for `actions/cache` and similar actions, so their registrations use the local cache server of OpenRunner unless `cache_server = false` is set. With `false`, these actions only write a warning. Docs: `gitea.md`, "Caches".
- **G11. Token of the job.** On Forgejo, every `run:` step finds the token of the job in `FORGEJO_TOKEN` and `GITHUB_TOKEN`. On Gitea, a step gets it only when the workflow asks for it. Docs: `gitea.md`, "Workflows on Forgejo".
- **G12. Parallel jobs and forks.** A registration runs one job at a time, as on GitHub, and `max_concurrent_jobs` counts the jobs of all servers together. `fork_pull_requests_disabled` works for these registrations too. Docs: `gitea.md`, "What Is Different from GitHub".
- **G13. Not available.** The GitHub App, `--jitconfig` and labels with `kubernetes://`. `--runnergroup`, `--work` and `--disableupdate` have no effect. Docs: `gitea.md`.
- **G14. No replacement.** Neither server replaces a runner. `configure --replace` adds a new one, and deletes the old one only with an access token. Docs: `gitea.md`, "Removing and Replacing a Registration".
- **G15. Log line.** The service log shows `[NAME] Connected to SITE/OWNER/REPO` for such a registration, and not `Listening for Jobs`. Measured.

## The access token

The skill needs an access token of the server for its calls and for the registration. It must never be in the conversation, in a command line or in the output, so the user puts it into a file and you use only the file.

1. Make a directory that only the user can read, and print its path: `mktemp -d /tmp/openrunner-token.XXXXXXXX`.
2. Ask the user to create a token on `SITE/user/settings/applications` with the scopes `write:repository` and `read:user`, or with the scope of G6 for an organization or the whole server.
3. Ask the user to run this command in a terminal of their own, with `DIR` filled in. It asks for the token and does not show it:

```sh
sh -c 'umask 077; printf "Access token: " >&2; stty -echo; IFS= read -r t; stty echo; printf "Authorization: token %s\n" "$t" > DIR/header; echo saved'
```

Never open or print `DIR/header`. After the last call, delete the directory with `rm -r DIR`, and tell the user that they can delete the token on the server, because the registrations do not need it.

Each call reads the file. For a private certificate authority add `--cacert CA.pem`:

```sh
curl -sS -m 30 -H @DIR/header SITE/api/v1/repos/OWNER/REPO/actions/runners
```

When the user gives no access token, skip the calls of this file, mark their results "not measured", and put the registration into the report as commands for the user.

## Step 1: Check the repository

`gh` does not know these servers. Take `SITE` and `OWNER/REPO` from `git remote -v`. An SSH remote does not name the web address: try `https://` with the same host, and ask the user when it does not answer.

```sh
curl -sS -m 30 SITE/api/v1/version
curl -sS -m 30 -H @DIR/header SITE/api/v1/repos/OWNER/REPO
```

The version of a Forgejo server has `+gitea-` in it, for example `15.0.15+gitea-1.22.0`; the part before it is the version of Forgejo. A Gitea server gives its version alone. A server that wants a sign-in for every page answers 403 without the token; send the header file then. Stop when the version is older than G1 allows, or when the server is of another kind, for example GitLab.

From the second answer, record `private`, `default_branch` and `permissions.admin`. Without `admin`, the user cannot register a runner for the repository: say so. `private: false` means a public repository, which needs the fork protection (G12).

Use the workflow directory of G5 for every scan and every change. When a later directory of the list exists too, tell the user that the server ignores it. A repository that also has a copy on GitHub can hold the files of GitHub in `.github/workflows`; do not change those here.

## Step 2: Scan the project

Run the searches of `SKILL.md` on the workflow directory of G5 in place of `.github`, and also on the local actions. In addition, look for these cases:

- `actions/upload-artifact` and `actions/download-artifact` on Forgejo (G9).
- `gh` commands and `github.com` addresses in `run` steps: `gh` works only with GitHub.
- The values of `runs-on`. The first name that is a label of the registration decides the place.

Read the `action.yml` of a remote action from the address of G8, not from GitHub, when the two differ.

## Step 3: Find the runner, then measure the server

```sh
curl -sS -m 30 -H @DIR/header SITE/api/v1/repos/OWNER/REPO/actions/runners
```

Gitea answers with `{"runners": [...]}` and the states `online` and `offline`, with `busy` beside them. Forgejo answers with a plain list and the states `idle`, `active` (a job runs) and `offline`. The list holds the runners of the repository itself. A runner of the organization or of the whole server can take the jobs too, and only the settings page of the repository shows it (**Settings > Actions > Runners**): ask the user what that page lists.

Record the labels of every runner. When another runner has a label that you are about to use, the server gives each job to one of the two, and you cannot tell which: use a label of its own then.

The measurement of the OpenRunner server over SSH stays as `references/server.md` says. When its version is 1.6.1 or older (G1), the move stops at the report: tell the user which version is there, and that 1.7.0 or later is needed. When the version is not measured, name this condition as the first line of the command list.

## Step 4: Report, then ask

The label takes the place of the mode. Ask for the place of the jobs with the reasons that `SKILL.md` gives for container mode and host mode, and offer:

- **A label of its own (recommended)**: `openrunner:docker://IMAGE` or `openrunner:host`, and `runs-on: openrunner` in each moved job. Only OpenRunner takes these jobs, and a job goes back by its old `runs-on` value.
- **The default labels**: no workflow change when the jobs use one of the names of G3. This is right only when no other runner has these labels. Every job of the repository with such a label moves at once.

Compare the choice with the effective `execution_mode` (G4). A server with `host` or `container` for all registrations needs a value of its own for this one: `execution_mode = "auto"`.

The GitHub App of the server is no way here (G13). For the caches, G10 holds and not facts 28.

## Step 5: Change the project

- Set `runs-on` as the user chose in Step 4. Add no `self-hosted` (G3).
- For container mode, the label names the image, so a job needs no `container:` key. A job that needs another image keeps its own `container:`.
- On Forgejo, replace the artifact actions with the ones of G9, the upload and the download together.
- `actionlint` knows only GitHub. It reports the contexts `gitea`, `forgejo` and `forge` as errors, so read its lines and do not follow those.

## Step 6: Change the server

Do the config part with `references/server.md`, section 5. A public repository goes into `fork_pull_requests_disabled` before the registration. Then add each registration. The token goes from the header file to the server on stdin:

```sh
set -o pipefail
sed -n 's/^Authorization: token //p' DIR/header \
| ssh -o BatchMode=yes -o ConnectTimeout=15 HOST '
IFS= read -r t; [ -n "$t" ] || { echo "empty token" >&2; exit 1; }
export ACTIONS_RUNNER_INPUT_PAT="$t"; unset t
as=""; [ "$(id -u)" = 0 ] || as="-n"
sudo $as -u openrunner --preserve-env=ACTIONS_RUNNER_INPUT_PAT /usr/local/bin/openrunner configure --unattended --server-type KIND --url SITE/OWNER/REPO --name NAME --registration NAME --labels "LABELS"
echo "configure_exit=$?"
'
```

Leave `--labels` out for the default labels. A server with a private certificate authority needs `--ca-file` with a path on the OpenRunner server that the service user can read. Use `--allow-http` only after the user accepted what G7 says about it.

When the user does not want to give an access token, the registration is a command for the user, in a terminal on the server. It asks for the token and does not show it when `--unattended` and `--token` are left out:

- Gitea: the registration token of **Settings > Actions > Runners > Create new Runner**.
- Forgejo: create the runner on that page, then add `--uuid UUID` to the command; the token is the one that the page shows once.

A running service takes the registration within a few seconds. Verify it with the runner call of Step 3 (`online` on Gitea, `idle` on Forgejo, with the expected labels), with the log line of G15, and with `openrunner status`.

To take a registration back, send the token in the same way to `openrunner remove --registration NAME`. It deletes the runner on the server too.

## Step 7: Verify with a real run

Push the commit, or start a workflow that has `workflow_dispatch`:

```sh
curl -sS -m 30 -o /dev/null -w '%{http_code}\n' -X POST -H @DIR/header -H 'Content-Type: application/json' -d '{"ref": "BRANCH"}' SITE/api/v1/repos/OWNER/REPO/actions/workflows/FILE.yml/dispatches
```

Read the jobs with a bounded background loop:

```sh
curl -sS -m 30 -H @DIR/header 'SITE/api/v1/repos/OWNER/REPO/actions/tasks?limit=50'
```

`workflow_runs` holds one entry for each job, with `name`, `head_sha`, `status`, `run_number` and `url`. Look only at the entries with the `head_sha` of your commit. `success` is a good end; `failure` and `cancelled` are not. The list has only jobs that a runner took. A job that still waits is not in it, and neither is a job that the server skipped, so compare the names with the jobs of the workflow before you call the run complete, and open the `url` of the run for a job that stays away.

On a failure, print the name and the `url`. Gitea gives the log of a job with `SITE/api/v1/repos/OWNER/REPO/actions/jobs/ID/logs`; take the `ID` from `.../actions/runs/RUN/jobs`, where `RUN` is the last number of `url`. The API of Forgejo 15 has no log: ask the user to open the `url`.

The step list of these servers has no "Initialize containers", so facts 15 does not prove the place. Read it in the log of the job: a job in a container has the group `Starting job container`, a job on the host does not.
