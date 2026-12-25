# P4 probe programs (1.26.12.1, December 2026)

Small hand-written programs over widely used modules. They are not registered tests; January's runner takes them in
(J250). Each folder is a Go module with one program that prints lines starting with `RESULT`.

- `modules/`: 12 programs, one per module (`gen.py` writes their `main.go`; `pkg` names the module asked of `go get`).
- `xsync-mapof/`: `github.com/puzpuzpuz/xsync/v3` `MapOf` with int, string, struct and interface keys.
- `bun-no-migrate/`: `github.com/uptrace/bun` queries without its `migrate` package.

## Run and compare with Go

    GO2CS=<go2cs binary> GO2CS_SRC=<go2cs src folder> ./run.sh modules/*/ xsync-mapof bun-no-migrate

## Known differences at 1e78772c53 (linux/amd64; `xsync-mapof` and `modules/gorm` run again at 90b6bccf64)

| Program | What happens | Also in 1.26.11.1 |
|:--|:--|:--|
| `modules/golangset` | C# build fails, `GO2CS0003` | does not build (J241) |
| `modules/bun` | C# build fails, `CS0311` in `migrate` | does not build (J242) |
| `xsync-mapof` | `MapOf` panics at its first use; Go prints values (the `iface` case panics in both) | yes, the same |
| `bun-no-migrate` | builds, panics at the first model query (through `xsync`) | `xsync` panics the same |

The other ten module programs built and printed Go's output at 2321e1c467, except `ginkgov2`, whose build error was
cured after that commit; it was not run again here.
