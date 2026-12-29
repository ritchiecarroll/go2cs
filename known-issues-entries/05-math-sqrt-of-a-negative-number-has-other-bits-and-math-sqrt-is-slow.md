## <a id="math-sqrt-of-a-negative-number-has-other-bits-and-math-sqrt-is-slow"></a>With go2cs 1.26.12.3 or earlier, `math.Sqrt` is about 30 times slower than Go, and the NaN of a negative number has other bits

**Symptom.** Two differences, in `math.Sqrt`, `math.FMA`, `math.Floor`, `math.Ceil`, `math.Trunc` and `math.RoundToEven`:

* They are slow. One call on one x64 machine, in nanoseconds, with an optimized build:

  | Function | Go | go2cs 1.26.12.2 | the release after 1.26.12.3 |
  |---|---|---|---|
  | `math.Sqrt` | 1.6 | 45 | 5 |
  | `math.Hypot`, which calls `Sqrt` | 2.4 | 45 | 4 |
  | `math.FMA` | 1.0 | 14 | 1.3 |
  | `math.Floor`, `math.Ceil` | 0.6 | 5 | 2 |
  | `math.RoundToEven` | 0.6 | 3 | 0.8 |

* A NaN has other bits. `math.Float64bits(math.Sqrt(-1))` is `7ff8000000000001`, and Go on x64 gives `fff8000000000000`. `math.Pow(-1, 0.5)`
  has the same difference. A signaling NaN goes through unchanged, and Go returns the quiet one. This shows only where a program prints,
  stores or hashes the bits of a NaN. The numbers are Go's, and so is `math.IsNaN`.

**Cause.** Go's compiler writes each of these calls as one machine instruction. Converted code ran the portable functions of Go's `math` package,
which work bit by bit.

**Fix.** Convert the program with a go2cs after 1.26.12.3, which brings the newer `math` package.

**Workaround.** For the bits, return a NaN of your own where the argument is negative or a NaN. For the time there is none.
<!-- 2026-12-29 (P2, claude/p2-math-instructions), found by wazero 1.12's f64 spec tests, whose interpreter compares the sign of the NaN of
     f64.sqrt. Times: linux/amd64, five million calls, published 1.26.12.2 beside go1.26.12.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-math-instructions, with its guards. -->
