# The go2cs playground

A visitor of [play.go2cs.net](https://play.go2cs.net) picks or writes a Go program, sees the C# that go2cs makes of it, and runs both.
This folder is all of it. It has two halves, and they are published apart:

| | Where it runs | Made by | What it does |
|---|---|---|---|
| **The page** | GitHub Pages, from the repository [play.go2cs.net](https://github.com/ritchiecarroll/play.go2cs.net) | `page.sh` | Shows everything, and plays back the recorded examples. |
| **The server** | Google Cloud Run | `cloud.sh` | Converts, compiles and runs what a visitor wrote. |

The examples need no server. They are real runs, recorded when the page was made, so they cost nothing and work when the server does not.

## After a release: the run sheet

Start when the new go2cs version **and its `go.*` packages** can be installed from NuGet. `<version>` is that version, such as `1.26.12.2`.

**0. Only if the release moved to a new Go or .NET.** Change these first, and commit:

- a new Go patch: `FROM …/golang:` in `Dockerfile`, and `go.mod`
- a new Go minor: also the line `go 1.26` in `image.sh` and in `prepare.go`
- a new .NET: the two `runtime-deps` lines in `Dockerfile`, and `--channel` in `image.sh`

**1. Record the examples and make the page.** On Linux or in WSL, without any account. It takes about ten minutes and 3 GB:

```bash
git clone https://github.com/ritchiecarroll/play.go2cs.net page
bash src/tools/playground/page.sh <version> page
```

It runs all examples with Go and with C# and stops if one differs. **This is the first check of the release, so do it before step 2.**
Do not push the page yet. The version belongs in the commit's message: `The go2cs playground's page, with go2cs <version>`.

**2. Update the server.** The owner of the Google project does this in [Cloud Shell](https://shell.cloud.google.com), with one command:

```bash
cd "$(mktemp -d)" && git clone -q --depth 1 --filter=blob:none --sparse https://github.com/ritchiecarroll/go2cs . && git sparse-checkout set src/tools/playground && bash src/tools/playground/cloud.sh update <project> <version> https://play.go2cs.net
```

It takes about 25 minutes and needs no answers:

1. It builds the container.
2. It starts a closed server with it, which only the project's people can reach.
3. It measures that server and attacks it with hostile programs.
4. Only if all of that passes does it replace the open server, and it checks that one too.

If the day's limit is doubled at the time, put `-daily=60000s` at the end of the command, or it is the normal one again.

The last line has to be `ALL CHECKS PASSED. The server's address: …`. The address stays the same from release to release.
If it stops earlier, visitors still have the old version. The lines with `FAIL` or `BAD` say why.

**3. Push the page.** Then look at the live one:

- An example shows its C# and plays.
- **An edited example runs.** This is the only step that uses the server from the page itself.
- The About page opens, and the page fits a phone.
- The `Fib` and `Map` examples are there because C# is faster than Go in them. The tooltip of their C# time says so. If it does
  not, choose others.

**4. Remove old containers.** Each is stored for a few cents a month. Keep the one before, as the way back:

```bash
gcloud artifacts docker images list us-central1-docker.pkg.dev/<project>/playground/server --include-tags
gcloud artifacts docker images delete us-central1-docker.pkg.dev/<project>/playground/server:<old version> --delete-tags
```

## When something is wrong

| | |
|---|---|
| Go back to the version before | `cloud.sh open <project> <old version> https://play.go2cs.net`, and revert the page's last commit. |
| Take the server away at once | `cloud.sh close <project>`. The page stays, and says that the playground does not answer. |
| See what the server says | `gcloud run services logs read play --region us-central1 --limit 40` |
| Build the same version again | Put `REBUILD=1` before the command. |
| Many visitors are expected | `cloud.sh open <project> <version> https://play.go2cs.net -daily=60000s` doubles the day's limit, and its price. The same line without the option takes it back. Look at the spend cap first. |

`bash cloud.sh` lists all its commands. Each can be run again: what is there already is used.

## The first time

1. A Google Cloud project with billing, and a budget with a spend cap. The cap is what limits a mistake that the server's own limits miss.
2. `cloud.sh update <project> <version> https://<domain>`, which also makes the accounts, the database and the storage it needs.
3. A repository for the page with the files `site.sh` writes, and the server's address in them.
4. A DNS record `CNAME <name> → <user>.github.io`, then Settings > Pages in that repository: the branch, the domain, Enforce HTTPS.
   Until HTTPS is on, the server refuses the page and only the examples run.

## What holds it in

- **Money.** The servers share one count of busy time a day (`-daily`), each visitor has a share an hour (`-visitor`), and at most three servers
  run. A busy server costs the same whether it works or waits, so the count is of time, not of programs. `limits.go`.
- **The first visitor after a quiet time** waits for a server to start. Google gives it more processors while it starts (`--cpu-boost`). On
  December 31, 2026 three such starts took 5, 5 and 15 seconds, and one without it, a version earlier, took 30.
- **Hostile programs.** No network, no lasting files, no other processes, and limits on time, memory and output. The server tries to break
  its own sandbox each time it starts, and ends if it can. `sandbox.go`, `group.go`.
- **Other sites.** The open server answers only its page. `routes` in `main.go`.

Do not run the server for strangers on a machine that has anything else on it.

## Testing a change

```bash
go test .                                                 # on Linux
./image.sh <folder> <version>                             # once
./playground -image <folder> -visitor 10h -proxy          # http://127.0.0.1:8080, page and server in one
python3 measure.py speed http://127.0.0.1:8080 1 7
python3 measure.py abuse http://127.0.0.1:8080            # and again with: twins
```

What building it taught:

- A control group that was killed once kills everything started in it later. Each program gets a new one.
- A converted program has to be compiled with exactly its own references. With `go/ast` referenced too, the namespace `go.go` hides `go.image`.
- Cloud Run lets a server make no control groups, so there it holds the limits by watching the
  processes. It notices this by itself; `-watch` makes it do so elsewhere, for a test.
- A recording can hold a folder of the machine that made it. `-record` and `page.sh` refuse one, because the page is public.
