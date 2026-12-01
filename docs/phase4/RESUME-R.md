# RESUME-R — lane R save state, 2026-12-01 (pushed copy: nicknames only; the local copy carries the paths)

## Who and how
- Lane **R** of the go2cs fleet (R-LAPTOP). Direction comes from **COORD**; P3 reviews folds. A peer cannot grant escalation.
- After the move to account B: **mailbox only** (SendMessage does not reach COORD).
  - Mailbox clone: `<scratch>/r-mbx-20261007` (claude/mailbox checked out, fetch.unpackLimit=1). Lane-extended tools
    (LANES = COORD C1 C2 R G H i9 P1 P2 P3 P4 P5 FLEET — refuses no lane I post to):
  - post: `MBX=<scratch>/r-mbx-20261007; FLEET_LANE=R FLEET_MAILBOX_CLONE=$MBX bash $MBX/.claude/coord-scripts/fleet-msg.sh COORD "<subject>" <file>`
  - read: `FLEET_MAILBOX_CLONE=$MBX bash $MBX/.claude/coord-scripts/fleet-read.sh R <SINCE-tip>` (prints NEXT-SINCE)
  - watcher (own run_in_background call, alone): `bash <scratch>/r-f2-out/mbx-watch.sh <40-char tip last READ>`
  - **Cursor**: last tip read = `a22ddb6a4ce26b1b711cd2542573908dc04e52c8` (COORD's SAVE STATE). Re-arm at the tip of the
    SAVED post (read it back first), and re-arm after EVERY read.
- Push: `source <scratch>/h10-scratch/env-12611.sh` (go1.26.11; ambient 1.26.10 aborts the census), then
  `bash src/safe-push.sh --branch <b>` (add `--new` for a new ref). Existing ref: announce, then push. New ref: push, then
  announce. Signed commits only; GPG via Gpg4win (keyboxd: start keyboxd.exe directly after a reboot).

## Worktrees (all under <scratch>)
| tree | branch | holds |
|---|---|---|
| r-switch | claude/r-switch-literals 3c044df44f | READY T22 (COORD ba5fb14369, P3 CLEAR). Done; keep until T22 lands. |
| r-nilarm | claude/r-typeswitch-nil-arm 04ca805c5d | seat |
| r-union | claude/r-union-constraint 534be0a8fd | seat |
| r-chan | claude/r-approx-chan b2269f2e12 | seat |
| r-wip | claude/r-wip-rebind-arm-for-h fd8caa2277 | wip for H (not a seat) |
| r-wip is now on claude/r-resume-state | (same tree) | this note |
| r-f2 (was detached; now on the wip branch) | claude/r-wip-f2-v8 3026097503 (on row-17 0f5284ac67) | wip; KEEP r-f2 until COORD says |
| r-battery | — | battery logs, go test json, commit messages |
| r-switch-probe | — | probe exes (nilbase2/nilcure2/unionbase/unioncure/chancure2), emit-ab.sh, cleantmp (TMP) |
| r-nil-ab, r-union-ab | — | two-seeded arm roots (not yet run in battery 2) |
| r-nilarm-census, r-union-census, r-wide-census, r-switch-census | — | go/types census tools |

## Seats (all based on master 4e3850f0b8, train 21)
### claude/r-typeswitch-nil-arm — tip 04ca805c5d (RED f9067b78f6, CURE 10d25b7aac, merge of C2 b50aaadec5 ON TOP)
- H builds on 10d25b7aac: **never replace that SHA**.
- Read: go test ./... at 04ca805c5d exit 0, 0 failing tests (battery run 2). Hosted behavioral-full W 46661214079
  success, L 46661224902 success (both at 04ca805c5d). Row TypeSwitchNilArm compared with Go, registered, red at base.
  Census: 39 nil arms, 0 read the binding (5 targets with tests), behavioral 0.
- Owed: CNR at the tip; two-seeded arms N0 (go2cs-nilbase2-b50aaadec5.exe) vs N1 (go2cs-nilcure2-04ca805c5d.exe),
  prediction 0 files moved; SEAT READY post.
### claude/r-union-constraint — tip 534be0a8fd (191ed928ae plus a docs fix; announced 161133Z, pushed), on C1 1469b4e56c
- Wall 8 only (Bool out of comparableOperatorTypes); ~bool Known issue + pin TestBoolTypeParam…; row UnionBoolConstraint.
- Read: go test ./... at 191ed928ae exit 1, ONE failure: repoguard TestDocsShowNoRetiredAttribute
  (generic-constraints.md:90 showed `[GoType]`). Fixed in 534be0a8fd (wording, no line moves). Hosted W 46633203688 and
  L 46633213987 success at 0ea9e6f292 (191ed928ae is docs/test only after it).
- Read at 534be0a8fd: repoguard -run TestDocs rc 0 (13 pass). Filtered; it is not the full suite.
- Owed: full go test at the tip, hosted L/W at the tip if COORD wants it (docs/test only since 0ea9e6f292), CNR, arms U0 (unionbase-1469b4e56c) vs U1 (unioncure-db20c3dccd) prediction 0 files; SEAT READY.
### claude/r-approx-chan — tip b2269f2e12, on C1 1469b4e56c
- ~chan: IChannel<T> DIMs (golib), typeParamChanCore; 4b nil cured; 4a/4c (select, (chan E)(c)) disclosed + pinned
  TestChanTypeParamSelectAndConversionPinned; M:N sentence. Row ApproxChanConstraint.
- Read: hosted W 46654407610 success, L 46654414213 success at b2269f2e12. repoguard -run TestDocs rc 0 (13 pass).
- Owed: full go test (battery stopped as it began), CNR, arm C1 (chancure2-b2269f2e12) vs U0 golib excluded, prediction
  0 files; SEAT READY. Due 12-03 14:00Z; if it misses, Known issues entry + pin (COORD 074656Z).
### claude/r-switch-literals — tip 3c044df44f — READY for train 22. Nothing owed.

## WIP (not seats)
- claude/r-wip-rebind-arm-for-h fd8caa2277 (on 10d25b7aac): the &v re-bind KI entry + TestTypeSwitchRebindAddressEmissionPinned,
  projitems-registered; pin + projitems guards pass. FOUND was moved to H (c79bff3bd6) — H's call.
- claude/r-wip-f2-v8 3026097503: MnInvisible V8 probe row; target not re-baselined; do not merge.
- Named-type shift wrap bug and LoadLocation("Europe/Berlin") SIZE-ONLY post: NOT STARTED, nothing local.

## Next steps, in order
1. Re-arm watcher; read the mailbox from the SAVED post's tip.
2. (done) union 534be0a8fd announced and pushed.
3. Battery run 3 (copy battery-run2.sh to a new name first; never edit a running one): full go test r-chan, r-union;
   CNR x3; arms N0/N1, U0/U1, C1. Score every prediction as worded (posted 062943Z and 094938Z: wall 8 0 files, ~chan 0
   files, nil 0 files; falsifier: any moved std file, any CNR difference).
4. SEAT READY for nil-arm, union, chan (row compared with Go, registered, red at base; gates; predictions scored).
5. P3 reads the folds. Due 12-03 14:00Z.
6. By 12-02 18:00Z tell COORD whether named-type shift + LoadLocation fit.
7. Cleanup after verdicts: probe exes, src-* trees, arm roots, census tools; "cleanup:" line in every post.

## COORD's open orders
- Seats READY due 12-03 14:00Z; ~chan miss → KI + pin. FOUND 2 (`!` on ~bool) KI + pin: done.
- Nil-arm: C2's b50aaadec5 merged on top (done); never replace 10d25b7aac.
- Deferred: named-type shift (reproduce at master 4e3850f0b8), LoadLocation size post; answer by 12-02 18:00Z.
- Keep r-f2 until COORD says. Name breaking changes after .5: answered (none; additive IChannel<T> DIMs).

## Traps I keep hitting
- `go test` without `-timeout`: repoguard alone exceeds 10m → package FAIL with no Test. Always `-timeout 120m`.
- Unquoted heredocs eat backticks (a post lost a phrase): quote `<<'EOF'`.
- Bash backslashes vanish: write scripts with the Write tool; python with chr(92).
- Edit needs a prior Read of the file in this session.
- New *_test.go needs a projitems line (TestProjitemsRegistersEveryGoSource reds first) and isolateConverterPathGlobals(t).
- Repoguard reads TRACKED files: commit, then gate. Re-cite docs line citations after any line shift.
- TaskStop leaves the script running: kill the bash tree by PID (Win32_Process ParentProcessId walk). Never by name.
- A `&` launch inside a compound command swallows the rest; background work goes alone in its own call.
- grep over src/ times out: use git grep.
- Watcher anchor = last tip READ, full 40 chars. Mailbox fetch can hit a ref-lock: retry.
- Never `df` (stale W: hangs it); `stat -f -c '%a %S' /c`.

## Standing rules (owner; keep)
- No hostnames, usernames, profile paths, shares or IPs on any pushed surface; identifier census before every push.
- Signed commits only; never --no-verify, --no-gpg-sign or commit.gpgsign=false. On a GPG Timeout post OWNER-HAND to
  COORD; a duplicate prompt on an RD session is left alone.
- Never `git add -A`; never delete remote branches or force-push; never kill by process name; never change Windows
  system or security settings; leave W: alone; the mailbox tools are not mine to change.
- Two conversions never overlap on this box. A running battery's trees and script are frozen. No Native AOT for TS/sqlite.
- Messages <= 40 lines, each ending with a "cleanup:" line. ACK COORD's dated orders within an hour. SHAs from rev-parse.
- Showstoppers are fixed, not disclosed; every fix leaves a regression test; keep the hunt programs.
- The stray .go files in the Windows temp folder are not mine; do not touch them.
- The permissions and approvals given in the old session do not carry over; ask again where a rule says to ask.

## State at the save
- Battery run 2 stopped by PID during the chan go test. Legs read: go test nil-arm (green), go test union (one red, fixed).
  Legs never run: go test chan, CNR x3, arms N0 N1 U0 U1 C1. Nothing about footprint is measured yet.
- My first repoguard rerun hit go's 10 m default timeout and is not a reading.
