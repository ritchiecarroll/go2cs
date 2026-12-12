# T34 docs pre-assembly map (lane R, 2026-12-12)

A record for the T34 union's re-cite pass, made on COORD's order 20261212T105635Z. The data is read from
git objects only: no seat branch was merged, rebased or pushed to make it. This branch is never merged.

Base: master `d9b1b9f4d544966c630abe59274f03ca865381e6` (train 33). The 27 seat tips mapped are listed in
`t34map.py` (`SEATS`), at the tips COORD named on 2026-12-12; `t34map.json` carries each tip's full SHA.

## Files

| File | What it is |
|---|---|
| `t34map.py` | Builds each seat's tree on the base (`git merge-tree --write-tree base tip`), diffs it against the base with `-U0`, indexes every cite in the base's tracked `.md` files and works out which cites each seat moves. Writes `t34map.md` and `t34map.json`. Fails closed: a merge-tree that returns no tree stops it, and so does a positive control that must report a known conflict (RTC `18b89fb03a` x WE2's master merge, `deterministic-output.md`). |
| `citeparse.py` | The cite parser `t34map.py` uses (rules in its docstring). |
| `count_control.py` | Runs `citeparse.py` over one doc at the base and compares it with a hand count. |
| `pairs_real.py` | Pairwise conflicts between the REAL seat tips, which is how the union merges them, with two controls: one known conflict, and one stacked pair that must merge clean. |
| `cites_union.py` | Groups seats into families that share seat commits, then lists the cites two or more families move (A), the cites one family moved without re-citing them (B), and the cited ranges a seat edited (C). |
| `t34map.md` | Per seat: the docs ranges it touches (base line numbers), master-merge state and stack parent; then pairwise conflicts between trees replayed onto the base; then every moved cite with each seat's offset. |
| `pairs_real.md` | The pairwise conflicts between real tips, which is the table to use. |
| `cites_union.md` | Lists A, B and C. |
| `count-control.txt` | The hand counts and the parser's counts, file by file. |

Re-run from a clone that holds every tip:
`python -I t34map.py <repo> <out>`, then `python -I pairs_real.py <repo> <out>/t34map.json <out>/pairs_real.md`,
then `python -I cites_union.py <repo> <out>/t34map.json <out>/cites_union.md`.

## Reading it

- An offset is the seat's own: `+7` means the cited lines sit seven lines lower in that seat's tree. Two
  families moving one cite (list A) is the union's job: recompute it once at the union tree, never by adding
  offsets.
- `edited` means a seat changed lines inside the cited range. Re-read the cite, do not just re-number it.
- `re-cited` means the seat changed the citing line itself.
- `t34map.md`'s section 2 replays each seat's tree onto the base, which drops its history. That is why it shows
  conflicts inside a family (for example IMPL-ROOTS x DEFINED-ALIAS) that `pairs_real.md` does not.
  `pairs_real.md` is the one to use.

## What the parser does not count

These are stated residuals, measured by the count control. They are not errors.

- A cite with no extension (`convIdent:227`).
- A bare `:N` on a later line than the file it means.
- A shorthand name that is not a tracked path (`resume.md`, `board.md`, `mailbox-archive.md`).
- A basename that is ambiguous across flavours (`verify.cs` exists under windows, linux and darwin).

A missed cite is a cite this map does not flag, so the lists under-report by those classes.
