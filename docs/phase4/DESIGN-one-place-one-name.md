# DESIGN: one place, one name (pointers)

> **Status: DESIGN, 2027-01-01, owner P1. Nothing is cut before COORD has read it.** It is the first piece of the release after
> 1.26.12.3 (orders 20261229T215514Z and 20270101T060054Z). Every figure was read on linux-x64 with .NET 10 on one cloud box
> with four cores, between the published packages of 1.26.12.3 and a **trial tree that exists only there**: December's last tree with
> all cures (`0406ce0b62`), P6's rule (`claude/p6-one-place-rule` 66b6578b75) and one small cure of mine. Windows, macOS, arm64
> and Native AOT are not measured.

## 1. What is wrong today

Go gives a place in memory one address, and everything reads that address: `==`, a map's hash, `%p`, `uintptr`, reflect.
Here the answer depends on **how much the pointer knows**:

| question | what 1.26.12.3 asks |
|:--|:--|
| `p == q`, typed | the kind of box: field + offset, storage + index, or an address |
| `unsafe.Pointer` `==`, hash | a place in the array's storage if the pointer carries one, else its bare number |
| `uintptr(unsafe.Pointer(p))` | the memory's address, or an order number if the value holds references |
| reflect's `Pointer`, `UnsafePointer`, `UnsafeAddr` | a bare number, which carries nothing |

An array in a struct has storage of its own. So `&t.a[1]` counts from the array, and `unsafe.Add(&t, 10)` counts from `t`.
Each cure of December joined two of these ways and parted two others. That is why the release took them back.

## 2. The rule

**The name of a place is: the variable Go would allocate, and Go's offset in it.**

1. **An array's element 0 is where the array is in its variable**; everything in the array counts on from there by Go's offsets,
   however deep it lies. The storage keeps its base once the first question has settled it. (P6's `HeldArrays.cs`.)
2. **Every question asks one function for the name**: typed `==`, `unsafe.Pointer` `==`, hash, map key, `%p`, `uintptr`, reflect, `weak`.
3. **A bare number is led back to its variable before it is compared or read.** (P6's work on #70, `PinnedRuns.cs`.)
4. **A place that cannot be named stops the program with a message.** It never answers with a guess.

**One exception.** The number of a place in an array *without references* stays the memory's address, since the kernel or C may read it.
So the distance between two rows of `[][3]int16` is not Go's 6. It is not Go's in 1.26.12.3 either.

## 3. What it cures

| issue | trial, old program, new libraries | trial, converted again | what it needs |
|:--|:--|:--|:--|
| 210, 221 | equal to Go | equal to Go | step 1 |
| 237 | stops with a message (a lost write today) | equal to Go | steps 1 and 2 |
| 238 | stops with a message (a lost write today) | stops with a message | **not cured**: the struct holds references. It stays open, as a loud fault |
| 100, 222 | as today | as today; equal to Go with `-inline-arrays=+...` | step 3 |
| 148 | as today | as today | not a pointer matter: converter and generator. It should leave this list |

My question programs ask every pair of ways to one place every question; three roots each (a variable, a field, a row). Programs
built against 1.26.12.3, run beside the trial's libraries. Sums over the three roots:

| program | answers | wrong or panic, now right | right, now wrong in silence | panic, now wrong in silence | right, now a panic |
|:--|--:|--:|--:|--:|--:|
| ns3 | 387,828 | 25,994 | **0** | **0** | 0 |
| nt2 | 590,277 | 33,297 | **0** | **0** | 336 |
| nw22 | 654,420 | 178,148 | **356** | **26,205** | 198 |
| nw31 | 654,420 | 186,019 | **2,633** | **22,231** | 486 |

A fifth program, nt11, had not finished when this was written.

**The two bold columns are what the rules of December refuse, so the cut is not ready before both are 0.** In every one of the 2,989
losses, both pointers are already unequal to some third way to the same place in 1.26.12.3: two wrong names were equal, and now one of
them is right. Nearly all of both columns come from three ways that do not ask for the name yet:

| way | right, now wrong | panic, now wrong |
|:--|--:|--:|
| reflect's `Convert` of a slice to an array pointer | 0 | 35,105 |
| a pointer first made as another type from a number, `(*T)(unsafe.Pointer((*int8)(at(n))))` | 476 | 6,945 |
| the place of an inner array from reflect (`UnsafeAddr`, `Addr().Pointer()`), then moved on | 2,504 | 6,070 |
| others | 9 | 316 |

## 4. What it costs

ns for one operation, one run each of the same built program; runs differ by up to about 15 in 100 on this box.

| operation | 1.26.12.3 | trial |
|:--|--:|--:|
| typed `==`, array in a struct without / with references | 80 / 75 | 82 / 90 |
| `unsafe.Pointer` `==`, the same two, and a slice | 156 / 175 / 143 | 238 / 264 / 174 |
| map key typed; of type `unsafe.Pointer` without / with references | 46 / 103 / 186 | 45 / 119 / 229 |
| number of a place, without / with references | 49 / 333 | 56 / 306 |
| `unsafe.Add` and a read, without / with references, slice | 135 / 152 / 120 | 143 / 149 / 139 |
| reflect: `UnsafeAddr` and a read; `Addr().UnsafePointer()` | 1,288 / 926 | 1,872 / 817 |
| a new variable and its first question, without / with references | 4,337 / 5,059 | 5,765 / 6,684 |
| a collection, with 0 / 2,000 / 20,000 / 100,000 asked pointers kept (ms) | 8.1 / 11.5 / 46 / 393 | 11.4 / 16.5 / 69 / 446 |
| heap with the 100,000 (MB): about 70 bytes more for each | 78 | 85 |

A program that never uses `unsafe.Pointer`, `%p` or reflect's addresses pays only in typed `==`. The collector's time is the
figure I want down before SEAT READY. I suspect the table that keeps each storage's base, whose entries the collector must visit; I have
not profiled it.

**Step 3 has a cost of its own, and the published option already has it.** With `-inline-arrays=+...`, 1.26.12.3 against itself without:
typed `==` 84 to 1,039, `unsafe.Pointer` `==` 152 to 11,078, number 49 to 3,946, a map key 44 to 1,759. The trial is the same within
the noise. Read in the code, not profiled: each `&x.In[i]` asks for an address, holds the struct still for it, and makes a new pointer to
memory. By the rule the name needs no address: field's offset + `i` × size. So step 3 starts with a pointer to an inline element that
knows its field, and holds the struct only when a number is asked. **If typed `==` does not come under about 150 ns, the default stays
as it is, and 100 and 222 stay open.**

## 5. Steps, and the way back

Each step is a branch of its own, green alone, and comes out with one revert of its merge.

| step | what | converted code changes | way back |
|:--|:--|:--|:--|
| 1 | golib: the rule, bare numbers led back (both on P6's branch), my cure for the number of a row, and the three ways of section 3 | none expected | revert; old programs run again as with 1.26.12.3 |
| 2 | reflect carries the pointer where it gives one (237) | `reflect`, and calls of its address methods | revert and convert again; step 1 stays |
| 3 | inline arrays by default (100, 222) | structs with arrays of numbers | the option with `-`; then the default |

- Step 1 meets 13 files of golib and its tests that changed on master since. That join is the first work, with P6 as its reader.
- No public member goes or changes. New ones carry go2cs's own mark.
- Tests: P6's rows, one row for each cured issue, the small programs of 237 and 238 that must stop *with the message*, and my question programs
  on every tip, in both forms (old program with new libraries; converted again). A tip with one answer in the two bold columns is not SEAT READY.
- Steps 1 and 2 ride together or step 1 alone. Step 3 never without both.

## 6. Not covered

- 238: a write through `unsafe` into a struct that holds references stays a message.
- `reflect.NewAt` over a pointer into an inline array (a lost write), and two such pointers compared.
- A pointer field moved to from reflect's pointer panics with a nil dereference, now and in the trial (a part of the entry
  *a pointer moved from a pointer of reflect is unequal to the variable's own*).
- Distances between separate arrays without references (section 2).

## 7. What I ask COORD

1. Is the rule right as it stands, with its one exception?
2. May step 1 go first, alone, with 210 and 221 as its "Fixes" and 237 and 238 made loud?
3. Is 70 bytes and up to 1.5 times the collection time for programs that keep many asked pointers bearable, or must it come down first?
