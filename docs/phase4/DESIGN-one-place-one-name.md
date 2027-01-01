# DESIGN: one place, one name (pointers)

> **Status: DESIGN, 2027-01-01, owner P1. Nothing is cut before COORD has read it.** It is the first piece of the release after
> 1.26.12.3 (orders 20261229T215514Z and 20270101T060054Z). Every figure was read on linux-x64 with .NET 10 on one cloud box
> with four cores, between the published packages of 1.26.12.3 and a **trial tree that exists only there**: December's last tree with
> all cures (`0406ce0b62`), P6's rule (`claude/p6-one-place-rule` 66b6578b75) and one small cure of mine. Windows, macOS, arm64
> and Native AOT are not measured.
>
> **RULED, 2027-01-01 (COORD 20270101T080133Z).** The rule is right, its exception too. Step 1 goes first and alone, with 210 and 221 as
> its Fixes; 148 leaves the list; 238 stays open and says so. The cost comes down before the seat: a collection within 10 percent of
> 1.26.12.3, the comparison not slower. Both bold columns are 0 before SEAT READY. **Read again the same day: section 8.**
>
> **RULED, the same day (COORD 20270101T092404Z).** The exception is **A**: one place keeps one number, and its 75 answers stand outside the two
> counts. KnownIssues.md names the form, what 1.26.12.3 had right in two ways, and a way round; a test holds the 25 ways as they are. The cost
> is taken, the map key too. **And a rule on size (20270101T085735Z): section 10.**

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

**Which of the two a number is** shows in the number. A place has its top bit set and bit 47 clear: in hexadecimal, sixteen digits that
begin with 8 or more. A memory address on the systems go2cs runs on is smaller. In golib's code `ManagedPointerTokens.IsTaggedToken(number)`
asks that, and no other test is allowed. What a pointer *is compared by* is always the place: `GoReflect.ArrayPlaceToken`.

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

*Answered: see the top of the page.* The question that came after, whether the exception's answers (section 8) may stand outside the two
counts, is answered too: yes.

## 8. Read again, 2027-01-01, with the cures of the day

Cured in the trial since section 3 was written, all in golib but one line of reflect: the number of a row; reflect's `Convert` of a slice to an array
pointer, which now gives the memory the array is in; the place of an inner array from reflect; a number of a place remembers its variable;
a pointer made as another type from a number keeps the element it is of.

| program | answers | wrong or panic, now right | right, now wrong in silence | panic, now wrong in silence | right, now a panic |
|:--|--:|--:|--:|--:|--:|
| ns3 | 387,828 | 28,181 | 0 | 0 | 0 |
| nt2 | 590,277 | 33,297 | 0 | 0 | 336 |
| nt11 | 549,315 | 24,810 | 0 | 0 | 0 |
| nw22 | 654,420 | 213,557 | **12** | **15** | 198 |
| nw31 | 654,420 | 220,182 | **27** | **21** | 486 |

**What is left is one thing, the exception of section 2.** It is an array without references in a generic struct, which has memory of its own.
The number of its element is that memory's address. In 1.26.12.3 two ways of 25 gave another number for the same element, a place:

| the same question, the same element | 1.26.12.3 | trial |
|:--|:--|:--|
| `uintptr(p) - uintptr(x)` is Go's offset | 23 ways no, 2 ways yes | 25 ways no |
| the number, after a collection, still finds the element | 23 ways wrong in silence, 2 ways a panic | 25 ways wrong in silence |

The two ways are `UnsafeAddr` of the whole array, moved on, as a pointer or as a number (60 of the 75 answers). Their numbers were equal
to none of the other 23. Six more answers are the second row for a pointer that was moved there from another array. The last nine are of a
*number* moved out of one such array into another: it finds another place there, where it found the right one. By the exception such a
number has lost its way, and a program that moves a *pointer* (`unsafe.Add`) is right now in every one of these structs.

Three ways to settle it, of which COORD took A. **A** (mine): these answers stand outside the two counts, named in KnownIssues.md and here. **B**: those two ways keep
their own numbers, and one place keeps two names. **C**: the numbers of such arrays become places too; then a system call that takes
one as a number gets no address, and what works today stops.

**The cost.** The least of three rounds, both by turns on the same box; ns, and ms for a collection.

| operation | 1.26.12.3 | trial |
|:--|--:|--:|
| typed `==`, array in a struct without / with references, slice | 73 / 87 / 3.3 | 78 / 87 / 2.1 |
| `unsafe.Pointer` `==`, the same three | 156 / 174 / 143 | 127 / 134 / 107 |
| two kept pointers in a loop, equal / unequal: an element | 27 / 26 | 7 / 4 |
| the same, a field of a struct with references | 54 / 44 | 32 / 47 |
| map key typed; of type `unsafe.Pointer` without / with references | 43 / 96 / 174 | 46 / **133** / 160 |
| number of a place, without / with references | 48 / 276 | 45 / 219 |
| number of a kept pointer to a field of a struct with references | 13 | **21** |
| `unsafe.Add` and a read, without / with references, slice | 143 / 151 / 140 | 137 / 159 / 133 |
| reflect: `UnsafeAddr` and a read; `Addr().UnsafePointer()` | 1,288 / 887 | 1,359 / 914 |
| a new variable and its first question, without / with references | 4,545 / 4,971 | 3,698 / 3,747 |
| a collection, with 0 / 2,000 / 20,000 / 100,000 asked pointers kept (ms) | 8.1 / 11.8 / 46 / 368 | 6.2 / 9.2 / 42 / 362 |

`unsafe.Pointer` `==` looks at the two pointers first: two elements of arrays by storage and index, two places by their numbers. Only what
those do not tell asks for the variable. So a comparison no longer gives an array's storage a name, and the collector has no entry to visit.

## 9. How step 1 is cut, and what it met

It is cut on master c60bca05fb, in two parts: reverts of the six merges that took December's cures out of the release, so that their rows, tests
and texts come back as they were; then P6's rule (66b6578b75) and the cures of the trial. One commit stays out, 93c14f32bf: reflect's
`PointerPointer` and `UnsafeAddrPointer` and the converter's half of 237 are step 2.

**A sixth cure, found by P3's two programs (XR32, XR36).** An array of arrays of numbers that a struct holds inline, `M [3][2]int32`, had no
pointer of its own once it was asked as a whole: 252 answers of XR32 were panics with 1.26.12.3. Its pointer keeps the field's now, its rows
lie in the struct, and their places count from it. Beside the trial's libraries all 2,426 answers of XR32 and all of XR36 are Go's.

**Not covered, beside section 6:** a pointer to a *shorter* array of arrays inside such a field, `(*[2][2]int32)(unsafe.Add(p, off))`, has the number
of the storage; to one of another shape, `(*[2][3]int32)`, the program stops with a message. 1.26.12.3 does the same in both.

**A flat array read whole out of other memory**, found by XR30: a pointer to a struct laid over a `[]uint64`, moved to an array field of it and read,
`*(*[2]int32)(unsafe.Add(unsafe.Pointer(x), 8))`. The place was known from another pointer that holds no memory itself, and the read stopped there.
It asks what the pointer carries now. An array of arrays in such memory has a pointer of its own too (`RowsOverMemory`).

## 10. The rule on size, and what it moved

Native AOT compiles each member of a generic class once for each type argument. A pointer type of a program is such an argument, so a member of a box
type exists 1,438 times in the walkthrough's program, and nothing merges the copies. The rule (COORD 20270101T085735Z): a member that uses no type
parameter, or needs one only through a virtual call, does not stand on a generic box type.

The walkthrough's program, published for linux-x64 and stripped, with the packages of 1.26.12.3 and golib, unsafe and reflect replaced:

| libraries | size in bytes | against 1.26.12.3 |
|:--|--:|--:|
| 1.26.12.3 | 202,835,408 | |
| step 1 as first cut | 213,818,672 | +10,983,264 |
| step 1 by the rule | 198,703,488 | **-4,131,920** |

What moved, each into one class or a default member of an interface that is not generic:

- the conversion of a number to a pointer: `ж<T>.FromNumber` to `PointerNumbers`, with what only T knows as a `Pointee`;
- the questions of a place to an array: `TryElementPlace`, `LearnArrayField` and their kin to `PointeeArrays`;
- the facts, the place and the comparison of a pointer to a field to `FieldRefBox`'s shared part, and most of the one to an array (`SharedArrayBox`).

What a member decides by the type alone (`typeof(T).IsValueType`, whether T holds references) may stay: the compiler drops the arm that T does not take.
