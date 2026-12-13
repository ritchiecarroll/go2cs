# T34 union cites pass (lane R, 2026-12-13)

A second derivation beside COORD's re-cite pass, made on COORD's order 20261213T002930Z. Read-only: the data is
read from git objects, and nothing on the assembly branch was changed to make it.

Trees: base master `d9b1b9f4d5`, the 36-seat union `a3ee63d387`, and the union tip `26a446ed9f`, which adds COORD's
re-cite commit `7f30d0ce1c` and the GPE x F1B pin.

## How a cite is judged

`../union_cites.py` reads every cite in every tracked `.md` at the union with `../citeparse.py`, the same parser the
pre-assembly map used. Each cite is judged against the tree its doc line was written on:

- a doc line the union carries unchanged from the base is judged from the base;
- a line T34 added or changed is judged from the commit `git blame` names for it at the union (or from the base,
  when blame aligns it to master history).

The cite is parsed and resolved in that tree, and its lines are followed into the union with `git diff -U0`.

| Verdict | Meaning |
|---|---|
| OK | The cited lines are untouched and in place. |
| MOVED k | The lines are intact, k lines lower or higher. |
| EDITED | A change touches the cited lines. The cited text is then searched for at the union: RELOCATED (one exact match), AMBIGUOUS, or TEXT GONE (re-read it). |
| FILE GONE | The target is not tracked at the union. |
| PRE-BROKEN | The range already ran past the target's end in the tree it was written on (not T34's). |

Records (`docs/phase4`, `docs/doctrine`, `docs/validation/<ver>`) are listed for completeness; they are
point-in-time and are not re-cited.

## Files

| File | What it is |
|---|---|
| `union-a3ee63d387.md` | Every cite that no longer resolves at the 36-seat union, before COORD's re-cites. |
| `union-26a446ed9f.md` | The same at the union tip, after `7f30d0ce1c`. |
| `compare-7f30d0ce1c.txt` | Each cite `7f30d0ce1c` changed, paired with this pass's prediction at `a3ee63d387` (`../compare_7f30.py`). |
| `fingerprints-<tree>.txt` | Every `path:N#hhhhhh` cite in every `.md`, checked with repoguard's own fingerprint rule, inside an HTML comment or not (`../fp_check.py`). |
| `controls.txt` | The controls and the instrument defect this pass found. |

`../union_report.py` writes the two `union-*.md` tables from the pass's JSON output.

Re-run: `CITEPARSE_UNICODE=1 python -I union_cites.py <repo> <union> d9b1b9f4d5 <out>`, then
`python -I union_report.py <out>/union_cites.json <table.md>`.

## Stated residuals

- The pass reads `.md` files only. A cite in a `.cs` or `.go` comment, such as the GolibTests reinterpret test's, is
  out of its scope.
- It follows LINES, not quotes. A cite whose range already missed its quoted text when written carries that miss
  forward.
- A bare `main.go:N` resolves to `src/go2cs/main.go`. Where a page means a behavioral test's `main.go`, the
  fingerprint check reports a mismatch that is the parser's, not the page's. That accounts for 8 of the 14 live
  rows in `fingerprints-d9b1b9f4d5.txt`.
- The parser's other residuals, listed in `../README.md`, still apply.
