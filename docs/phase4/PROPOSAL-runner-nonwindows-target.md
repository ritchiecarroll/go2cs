# PROPOSAL: should BehavioralRunner refuse a non-windows start with no corpus flavour bound?

**2026-12-11: ruled REFUSE (COORD), cut as `claude/h-runner-nonwindows-refuse`.** BehavioralRunner on a non-windows host with `GoTargetOS` unset exits 2 naming `run-behavioral.ps1`; this record is kept as the evidence. `claude/h-linux-local-target-os` (18ba4f8ffb) is superseded by that seat. Part 2 below (warn on an unset `GO2CSPATH`) is **DEFERRED** to the post-.5 harness queue; the "Size" section's usage-text line is **IN**, one line in `PrintUsage` naming `run-behavioral.ps1` (both COORD, after P3's read, 2026-12-11).

Lane H, 2026-12-05. Routed by COORD as part (b) of `claude/h-linux-local-target-os`: a measured proposal, **not a cut**.
Read at master `826f66143c`. `src/_paths.ps1` stays the single owner of the defaults; nothing here moves them.

## The question

On a non-windows host, `run-behavioral.ps1` dot-sources `src/_paths.ps1`, which pins three variables when they are
unset: `GoTargetOS` = the host GOOS (`_paths.ps1:120`), `GoTargetArch` = the host's flavour arch when it is not amd64
(`:180`), and `GO2CSPATH` (`:219`). `BehavioralRunner` itself reads none of them. A caller that starts the runner
directly, without setting them, builds the **windows** flavour (the L3 csproj default, `src/core/Directory.Build.props`
`GoCheckLayoutTarget`), and every program then dies on `GoHostOfRecord.Verify`'s warning with exit 2. The question is
whether the runner should **refuse, or warn by name**, when it starts that way.

## Evidence: this class has been paid twice

| when | who | how the runner was started | reading |
|---|---|---|---|
| TRAIN L | COORD's linux-legs template | `BehavioralRunner` directly, no `GoTargetOS` | C# exit 2 vs Go 0 on 6 of 7 projects (`kernel32.dll` DllNotFound); fixed in the template as "TEMPLATE FIX 1" (`.claude/coord-scripts/templates/linux-legs.sh:303-306`) |
| 2026-12-05 | H, WSL Ubuntu 24.04.5, T27 union `b087c7ef4d` | `BehavioralRunner` directly (no `pwsh` on the distro yet) | Output 0 pass / 99 fail / 3 NOT COMPARED of 102; each failure is the GoHostOfRecord "windows build on a linux host" warning |

Each time, the run spent its whole build budget (about 17 minutes for 102 projects on H) before it said anything.
The template's fix is local to one script. H's was a launcher. Neither protects the next direct caller.

## Who starts the runner directly today

Census over `.github/`, `src/`, `.claude/` (`grep BehavioralRunner`, then reading each hit):

| caller | GoTargetOS | GoTargetArch | GO2CSPATH |
|---|---|---|---|
| `run-behavioral.ps1` (via `_paths.ps1`) | pinned | pinned when not amd64 | pinned |
| `os-matrix.yml` behavioral-full (`:1486-1490`) | job-level `matrix.goos` (`:1143`) | job-level `matrix.arch` (`:1148`) | **not set** |
| `.claude/coord-scripts/templates/linux-legs.sh` (`:306`) | `env GoTargetOS=linux` per command | not set (amd64 default, correct on its hosts) | **not set** |

## Proposal

1. **Refuse on `GoTargetOS`.** At the top of `Main`, before the MODE block (`BehavioralRunner/Program.cs`, about
   `:330`): if the host is not windows and `GoTargetOS` is empty, print one paragraph naming `run-behavioral.ps1` and
   `_paths.ps1:120`, and exit **2**, the runner's usage-error code. An explicit `GoTargetOS`, whatever its value,
   passes, so a deliberate cross-flavour build stays possible. The runner does NOT fill in the value, because
   `_paths.ps1` stays the one owner of the default.
2. **Warn only on `GO2CSPATH`.** If it is unset on a non-windows host, print one line naming `_paths.ps1:219` and
   continue. Refusing would break the two standing direct callers above, which run without it and produce readings.
   Whether the race `_paths.ps1:190-218` describes still exists at the tip is **not measured** here. Settling that
   would be the next measurement, and the warning can harden into a refusal once it is.
3. **`GoTargetArch`: nothing.** Its empty value is the correct amd64 default on every host but linux/arm64 and
   Apple silicon, and the hosted legs bind it there. A guard could not tell a correct empty value from a wrong one
   without re-deriving `Get-HostFlavorArch`, which would make a second owner.

## Effect on windows

**None, by construction.** Both checks are gated on a non-windows host (`RuntimeInformation.IsOSPlatform`, the same
test the runner already uses for `s_exeSuffix`, `Program.cs:129`). On windows the empty `GoTargetOS` is the correct
default, and nothing new runs.

## Risks

- **A direct caller that relies on the windows flavour on linux.** The census finds none, and an explicit
  `GoTargetOS=windows` still passes.
- **Darwin.** Hosted mac legs bind `GoTargetOS` at job level, so they pass. A local mac run without the wrapper would be
  refused, which is the intent: `_paths.ps1`'s own history records that a local darwin instrument silently took the
  windows flavour until 2026-09-02.
- **Exit code 2 vs 1.** Exit 2 keeps "the caller set the run up wrong" apart from "a project failed", so a sweep
  reading 1 as red does not bank a setup error as a behavioral failure.
- **Make it fail first.** The cut's acceptance is a red arm: start the bare runner on linux with `GoTargetOS` unset;
  it must exit 2 and print the paragraph, with no build started. Then the green arm: the same start with the variable
  set runs as today. On windows, a start with no variables set must be byte-identical in its first output lines to a
  start at the base.

## Size

About 25 lines in `Program.cs`, plus one usage-text line, with no golden or corpus change. The gates for a cut would be
the runner build, a filtered linux run in each arm above, and `go test ./...` (the embedded-asset and best-effort
guards read `Program.cs`).
