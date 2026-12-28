# DESIGN — `sync.WaitGroup`: a reused WaitGroup panics where Go panics, instead of hanging

COORD's seat of 2026-11-27 (docs/phase4/inbox/P4/20261127T234312Z-COORD.md), agreed with G. The finding is the BOARD
row of 2026-11-27 ("a plain sync.WaitGroup.Wait HANGS where Go panics"). Written out here for G's read before any code.

**Stacked on the Wait twin** (branch claude/p4-wg-twin at 6204ef9c12f, DESIGN-mn-waitgroup-twin.md): both seats
rewrite the waiter list, `Add`'s zero arm and the wait itself, so this one branches from the twin's tip and lands after
it.

## 1. What is wrong

A plain waiter sleeps on `WaitGroupState.Idle`, one `ManualResetEventSlim` for the WaitGroup's whole life. `Add` sets it
at zero and resets it at any non-zero count. A waiter that the zero-reaching `Add` has signalled re-checks the event
when its thread resumes. An `Add` that raises the count before then resets the event under it, and the waiter sleeps
through its own generation: it returns only when a later generation drains, or never.

Go (sync/waitgroup.go at 1.26.11, lines 206 to 213): after the semaphore returns, `Wait` re-reads the state, and a
non-zero state is `panic("sync: WaitGroup is reused before previous Wait has returned")`. The program is misusing the
WaitGroup and Go says so by name.

Measured (the BOARD row; linux/amd64, Release): one goroutine in `Wait` on a count of 1, the main thread calls `Done()`
then `Add(1)` at once. golib: the waiter had not returned 2 s later in 100 of 100 rounds. Go 1.26.11, the same
sequence: the panic in 3 of 3 runs.

The twin (`Waitꞏtwin`) does not sleep there, because its slot keeps the wake. It does not panic either: it returns
as if nothing were wrong. So the twin is immune to the hang and still differs from Go.

## 2. The change

Two parts, both in the hand-owned src/core/sync/waitgroup.cs.

**(a) Each zero-reaching generation releases its own waiters.** `Idle` goes. `WaitGroupState` gains
`long Generation`, guarded by `Gate`. A plain waiter, under the hold of `Gate` in which it registered, records the
generation and waits on the lock itself:

```
long generation = s.Generation;
using (Goroutine.Park(reason)) {
    while (s.Generation == generation) {
        Monitor.Wait(s.Gate);
    }
    reused = s.Counter != 0 || s.Parked.Count != 0 || s.Bubbled;   // Go's wg.state.Load() != 0
    Monitor.Exit(s.Gate);
}
```

(This block is the design as G first read it. The cut adds a spin before the sleep and pulses only when a plain waiter
was registered: section 8.)

`Add` at zero, under `Gate`, after it has readied every waiter and woken every twin slot: `s.Generation++` and
`Monitor.PulseAll(s.Gate)`. Nothing resets anything: the generation only counts up, and a waiter tests it under the
lock that writes it, so an `Add` from zero back up cannot put a released waiter back to sleep. `Add`'s non-zero arm
loses its `Idle.Reset()` and does nothing in its place.

`Monitor.Wait` releases `Gate` and re-takes it on wake, so the registration, the park entry and the wait keep Go's
commit order (the waiter is published to `Add` before it can miss a wake), as the plain `Wait` has today.

`Gate` is released BEFORE the park scope is disposed. Leaving a plain park on the M:N scheduler re-takes a P, which can
block; holding `Gate` across that would let the goroutines that hold the Ps and want `Gate` deadlock the waiter.

**(b) Go's re-read, and Go's panic.** `reused` above is Go's `wg.state.Load() != 0` over the same three parts of the
state: the counter (high word), the waiter count (`Parked.Count`, the low bits) and the bubble flag (`Bubbled`). `Add`
at zero with waiters clears all three under `Gate` (it already does: Go's `wg.state.Store(0)`), so a waiter of that
generation reads them non-zero only if a later `Add` ran before its read. Then, outside the lock and after the park
scope:

```
if (reused) {
    throw panic("sync: WaitGroup is reused before previous Wait has returned");
}
```

The twin gets the same read at the same point: after `await slot` and the scope's dispose, it takes `Gate`, reads the
three parts, releases, and throws the same panic. One read under one hold, as in the plain path. The read sits on the
normal path of `waitParkedAsync`, after the await, and a helper that is not async does it. (In that state machine a
`lock` does not release once an await has thrown out of the awaiter's `OnCompleted`: the twin note's section 10.1. On
the normal path it would release; the helper keeps the method free of the question.) A refused park rethrows before
the read and reads nothing.

**Why a generation on `Gate` and not one event per generation.** An event per generation also meets G's shape (a
waiter captures its generation's event under `Gate`, `Add` at zero sets it and drops it, nothing is ever reset). It
costs an allocation for every generation that has a blocking plain waiter, and a second object beside the lock that
already publishes the waiter. The counter allocates nothing and its whole correctness argument is "tested under the
lock that writes it". Its cost: `PulseAll` wakes every thread waiting on `Gate`, a later generation's waiters
included (each re-tests its own generation and waits again), and each released waiter re-takes `Gate` once, one after
another. The re-read of part (b) needs that hold in either shape. I recommend the counter. If G prefers the event,
sections 3 to 6 stand unchanged.

## 3. What the race looks like after the change

The reuse is a race in Go too: a woken waiter that reads the state before the new `Add` returns normally. Both
outcomes stay possible here, decided by who takes `Gate` first. What goes is the third outcome Go does not have: the
waiter that neither returns nor panics.

A waiter woken into a state that went up and came back to zero before its read returns normally, in Go and here.

## 4. Red first, then the rows

| row | where | red at the twin's tip because |
|---|---|---|
| U1 the hang | GolibTests, in-process. The BOARD measurement as a row: one goroutine in the plain `Wait` on a count of 1; once it is parked with the WaitGroup reason the test calls `Done()` then `Add(1)` at once; 100 rounds, a fresh WaitGroup each. Every round's waiter must END before its deadline, by returning or by the panic of section 2 (both are Go's outcomes). The row prints how many ended each way | the waiter of round 1 is still parked at its deadline (measured 100 of 100) |
| U2 the panic, exact | GolibTests, in-process. K plain waiters parked on one count. The test holds `Gate` (by reflection, as BubbledWaitGroupTests reaches `wgAddBubble`) across `Done()` and `Add(1)`, so no waiter can read the state in between. All K end with a PanicException whose text is Go's, byte for byte | the waiters are still parked at the deadline |
| U3 no panic at zero | GolibTests. As U2 with `Done()`, `Add(1)`, `Done()` under the hold: the state is zero at every waiter's read, all K return normally. Go does the same | green at the tip too; it bounds the fix (a check that read "was there ever a later Add" would red it) |
| U4 the flag | GolibTests, inside a synctest bubble. As U2 with `Done()` then `Add(0)` under the hold: the counter is 0 and the bubble flag is set, so Go's state is non-zero. The waiter panics | the waiter returns normally |
| U5 two generations, used correctly | GolibTests. K waiters, drained, all returned; then `Add(1)`, K more waiters, drained. No panic, every waiter returns, on one WaitGroup | green at the tip too; it guards the generation swap |
| U6 the twin | GolibTests, the `GO2CS_MN=1` child of WaitGroupTwinTests. K twinned waiters, the U2 sequence. Each awaited twin throws the panic, and none handed a P off | the twins return normally |
| U7 mixed | The same child: K twinned waiters and one plain waiter in the U2 sequence. All K+1 panic | the twins return, the plain waiter is still parked |
| U8 behavioral | `WaitGroupReuse`, `[GoTestMatchingConsoleOutput]`, compared with `go run`. 20 rounds, a fresh WaitGroup each: 8 goroutines call `wg.Wait()` under a deferred `recover` and report what they recovered; main sleeps 10 ms, calls `wg.Done()` then `wg.Add(1)`, collects the 8 reports, then `wg.Done()`. It prints the number of reports (160), whether any report was the panic (true), and the panic's text. Under the runner's `--mn` the waiter is a twin, so the same row reads the twin | Output differs: no waiter ever panics, so the second line reads false and the third is empty |

U8 prints "any", not a count: in Go a waiter that another P steals during the release loop reads zero and returns, so
the number that panic is not fixed. One round losing the race on every waiter needs main descheduled between two
adjacent calls for longer than 8 wake-ups; 20 independent rounds all doing so is not a rate worth a number.

**Neuters (floor 13), each restored byte-identical.** (1) `Add`'s non-zero arm made to bump the generation back
(the old reset, in the new state): U1 and U2 red by their deadlines. (2) `reused` forced false in the plain path: U2
and U4 red by name, U6 green. (3) the same in the twin: U6 red by name, U2 green.

## 5. Gates

GolibTests Release and Debug, unfiltered, `-p:GoTargetOS=linux`; converter `go test` (repoguard included); CNR; the
behavioral row filtered, plain and `--mn`; `MnWaitGroup` again, plain and `--mn` (its three generations reuse one
WaitGroup correctly, and must stay silent). No twin census: no member is added and no caller's selection changes.
No frozen surface moves: `WaitGroupState` is internal.

## 6. Not changed, and two named limits

- `Add`'s counter, its negative-count panic and the bubble fatals; the zero-count return of `Wait` and of the twin;
  `Go`; the waker's order (ready, then wake).
- **Go's two `Add`-side misuse panics stay unreachable** ("sync: WaitGroup misuse: Add called concurrently with
  Wait", waitgroup.go:121 and :132). Both fire in the window between Go's atomic add that reaches zero and its
  `Store(0)`. Here that window is inside one hold of `Gate`, so no other `Add` can observe it. The same misuse then
  shows at the waiter's read, which is the other place Go reports it. Not in this cut.
- **The frame's position stays the C# one.** "At Go's point" is met as the point in the body: after the wait returns,
  the re-read, then the panic. A traceback through the hand-owned `Wait` prints waitgroup.cs and its line, not
  waitgroup.go:213. The hand-kept `GoPositionMap` record may map `go` statements only: repoguard
  `TestHandOwnedGoStatementsMapToGo` rule (c), from COORD's ruling of 2026-10-19 part 2, refuses any other mapped
  line. Mapping the two throw lines to Go line 213 would need that ruling changed, so it is a question for COORD and
  not a line in this seat.

## 7. Questions for G

1. The counter on `Gate` (section 2), or an event per generation?
2. The twin panics too (section 2b). The twin seat's note and BOARD row say "immune"; that stays true of the sleep
   only, and this note says so.
3. The position limit of section 6: accepted, or is the ruling to be asked?

## 8. After G's read: the answers, the cost reading, and one addition

**G (COORD 20261128T015335Z): APPROVED, with one required reading. Then (COORD 20261128T025814Z): the reading
ACCEPTED, with one more row (U9, below) and this section's table required in the note.** Confirmed in the first
ruling: no lost pulse (the generation is re-tested under `Gate` around `Monitor.Wait`), the lock order, that the twin
never shares `Generation`, and the bubble flag (U4). The answers to section 7: (1) the counter on `Gate`; (2) yes, the
twin panics too, and the twin note and the BOARD row now say "immune to the sleep; panics as Go does since this seat";
(3) the position limit of section 6 is accepted as named.

**The required reading: the default-mode cost of the plain `Wait`.** linux/amd64, 4 processors, Release, `GO2CS_MN`
unset. A generation is `Add(1)`, the waiters in the plain `Wait`, `Done()`. Each number is the median of 5 repetitions
in one process, in ns per generation; every run is listed. "Before" is the Wait twin's tip 6204ef9c12f with the same
harness on the same box. The harness is `ChildWaitGroupCostReading` in GolibTests WaitGroupReuseTests.cs, which does
nothing unless `GO2CS_TEST_WGREUSE_COST=1`.

Where `Done` follows the registration at once:

| shape | before | section 2 as written | with the spin (the cut) |
|---|---|---|---|
| 1 waiter, 100,000 generations, the goroutines kept | 2312 1880 1897 2049 1966 2133 | 18856 18679 | 1851 1807 1951 2147 1968 1883 |
| 1 waiter, 100,000 generations, a goroutine per generation | 8963 8396 9071 8401 7761 8401 | 30131 31002 | 8579 8884 9334 9038 8458 8420 |
| 64 waiters on one group, 10,000 generations | 296819 290370 246285 256576 248324 259973 | 1994641 2110708 | 252200 271183 243642 272299 249945 247588 |

Where every waiter is asleep before `Done` (the test holds 1 ms before `Done`; the 1 ms is subtracted), run in both
orders:

| shape | before | with the spin (the cut) | the spin, sleeping on a second lock (not adopted) |
|---|---|---|---|
| 1 waiter, 5,000 generations | 87300 87348 81738 81733 | 91021 88234 84177 79914 | 78618 85055 79624 83242 |
| 64 waiters, 1,000 generations | 1819257 1778908 1809697 1809166 | 1991009 1986897 1987510 1841767 | 1776361 1859044 1914829 1937388 |

**Section 2 as written was 7 to 9 times slower** where `Done` follows closely. `ManualResetEventSlim.Wait` spins before
it sleeps (its `SpinCount` read 35 on this box; it is 1 on a single processor), and in those shapes the `Done` arrives
inside the spin. `Monitor.Wait(Gate)` does not spin, so every generation paid a thread sleep and wake and then a queue
for `Gate`.

**The addition: the same spin, written out.** After the waiter has registered and left `Gate`, and before it takes
`Gate` again to sleep:

```
int spins = Environment.ProcessorCount == 1 ? 1 : 35;       // ManualResetEventSlim's own defaults
SpinWait spinner = default;

while (spinner.Count < spins && Volatile.Read(ref s.Generation) == generation) {
    spinner.SpinOnce(sleep1Threshold: -1);
}

Monitor.Enter(s.Gate, ref locked);

while (s.Generation == generation) {
    Monitor.Wait(s.Gate);
}
```

The spin's read is a hint. The test that decides is still the one under `Gate` before every `Monitor.Wait`, so the
no-lost-pulse argument G confirmed is unchanged. With it the three close shapes read level with before (means -5, +3
and -4 percent, inside the spread of the runs), and so does one sleeping waiter (+1.5 percent).

**`Add` advances the generation and pulses only when a plain waiter was registered** (an entry whose slot is null). A
WaitGroup whose waiters are all twins takes no pulse.

**The recorded cost, ACCEPTED by G (COORD 20261128T025814Z): 64 sleeping waiters read 8 percent slower** (mean
1,951,796 against 1,804,257 ns; the four runs are +1 to +12 percent against the before runs). That is about 2.3 us per
waiter per generation, against a wake that costs about 28 us per waiter in both versions. The cause is the serial
re-takes of `Gate` after `Monitor.Wait`: each woken waiter re-takes `Gate`, one after another, where the event's
waiters queued on the event's private lock; here they queue behind the next generation's `Add` and registrations. G
ruled the atomic-state re-read below NOT required, and approved the spin and the pulse-only-when-plain rule. G's check
of the spin: it runs after the registration and the park, outside `Gate`, with the P released (where the event's own
spin ran); its read is a hint and its exit always takes `Gate` and enters the approved loop; a waiter still in its spin
is registered, so the zero arm counts it as a plain waiter and pulses.

**The other side: what a WaitGroup no longer allocates.** Each `WaitGroupState` held one `ManualResetEventSlim`,
allocated with the state. The first waiter to sleep on it made it allocate its private lock object. Both are gone; the
waiters sleep on `Gate`, which every WaitGroup already had. G's ruling names the saving as "one allocation plus its
lazy kernel event". Read by reflection on this box: after a waiter has slept on a `ManualResetEventSlim` and been set,
its lock field holds an object and its kernel event field is still null (that event is created only when `WaitHandle`
is read, which waitgroup.cs never did). So the lazy part saved is the lock object (with the runtime's own state for a
lock that has been waited on, not measured here), not a kernel event of the event's own.

Tried and not adopted: `Generation` written and tested under a lock of its own, taken inside `Gate` by `Add` only, with
Go's re-read under `Gate` alone. Four runs read -2 to +9 percent against before (mean +4): this box cannot separate it
from the `Gate` form, and it would move the confirmed argument onto a second lock. Not built: the three parts of the
state kept in one atomic word, as Go's state is, which would take the re-read off `Gate` at the price of a write at
every site that changes the state.

**Red first, as run.** At the twin's tip: U1 red in round 1 (still parked 2000 ms after the `Done`), U2 red (7 of 8
waiters returned normally, 1 still parked), U4 red (returned normally), U6 red (16 of 16 twins returned normally), U8
red in both modes (`a waiter panicked: false`; the plain run took 10.8 s through the program's fallback). U3 and U5
green, as section 4 predicted. U7 was not reached at that commit: it follows U6 in the same child, and the child stops
at its first failed row. With the fix U1 prints `hang rounds=100 returned=0 panicked=100` and U6 prints
`panicked=16 handoffs=0`.

**U9, the row G required (COORD 20261128T025814Z): the race lands before the waiter sleeps.** GolibTests
`AWaiterNotYetAsleepPanicsAsGoDoesWhenTheCountIsRaisedBeforeItSleeps`. One plain waiter on a count of 1. The test
thread watches, without the lock, for the waiter's park to be published (the waiter does that under `Gate`, just before
it leaves `Gate` for its spin), takes `Gate` at once, reads the waiter's thread state, and calls `Done()` and `Add(1)`
under that same hold, as U2 drives the race. A thread asleep in `Monitor.Wait` reads `WaitSleepJoin`. A waiter that
reads anything else is registered and not asleep, and it cannot go to sleep while the test holds `Gate`: it leaves
through the spin's exit, takes `Gate` after the `Add`, finds its generation moved and the count at 1, and never calls
`Monitor.Wait`. Every round must end in Go's panic with Go's text, whichever side of the sleep the calls landed on.
The row prints the hits beside the rounds and requires at least one hit on a machine with more than one processor.
20 control rounds land the calls only under a hold in which the waiter reads asleep (see the 2026-11-28 block below).

As run (linux/amd64, 4 processors, Release): `rounds=200 not-asleep=197 asleep=3 panicked=200` three times, then 196
and 4 twice after the restore below. The same row on the cut WITHOUT its spin (a reading, not a gate): `not-asleep=17`
and `not-asleep=34` of 200, `panicked=200` both times. So about 160 to 180 of the 200 hits are rounds the spin kept
awake. Two limits, named in the row: a waiter that has left its spin and is blocked taking the `Gate` the test holds
reads `WaitSleepJoin` too, so "asleep" is an upper bound and "not asleep" a lower one; and from outside, a spin ended
by the generation it read cannot be told from a spin that ran out, since both go straight to the read under `Gate`.
Neuter: `reused` forced false in the plain path reds U9 by name in round 1 ("the waiter panicked (not asleep at the
Done): it returned normally"), with U2 and U4; restored byte-identical.

*2026-11-28, the control rounds after the hosted windows reading.* As first cut, a control round waited until the
waiter's thread read `WaitSleepJoin` and required the read under the hold to say asleep too, 20 of 20. The hosted
windows run at `e6df79ead86` (46135127024) read `control-asleep=19` and failed that assert; the other ten rows passed
and the row's own reading held (`not-asleep=198 asleep=2 panicked=200`). Cause, measured: `SpinWait.SpinOnce` calls
`Thread.Sleep(0)` on some of its turns, and a thread inside `Sleep(0)` reads `WaitSleepJoin`.
A probe thread looping `SpinOnce(sleep1Threshold: -1)` read `WaitSleepJoin` on 5.8 percent of 20.8 million samples,
one looping `Thread.Sleep(0)` on 92 percent, one looping `Thread.Yield()` or `Thread.SpinWait` on none (.NET 10,
linux/amd64). So the first read could catch the waiter in its spin, and the hold then read it running. Red on
linux/amd64 too once the processors are busy: the control at 2,000 rounds under 8 busy loops on 4 processors read
`control-asleep=1895` and `1906` (0 misses of 2,000 twice with no load). With the waiter's spin planted as 35
`Thread.Yield()` calls and no `Sleep(0)`, the same load read 2,000 of 2,000 twice (plant restored byte-identical).
The fix is in the test only: a control round that reads not asleep under its hold lets go without a call and goes
round, and the waiter, left alone, reaches `Monitor.Wait` and stays there. The row prints `control-early-holds`.
Under the same load the fixed control read `control-asleep=2000` twice with `control-early-holds=50` and `48`. The
limit above gains a third member: a waiter inside a `Sleep(0)` of its spin reads `WaitSleepJoin` under the hold as
well, so "asleep" stays an upper bound.

**The three neuters, as run (each restored byte-identical by sha256; 20 of 20 rows green after the restore).**
(1) `Add` from zero back up steps the generation back: U1 red in round 1 and U2 red (0 of 8 ended), both by their
deadlines, as section 4 said. Also red, and not named in section 4: U3 (0 of 8 ended: the second `Done` finds no waiter
listed, so it does not step the generation forward again) and U7 (the plain waiter still parked). U6 green. (2)
`reused` forced false in the plain path: U2 red by name ("waiter 0 panicked: it returned normally"), U4 red by name,
U7 red by name ("the plain waiter panicked: it returned normally"), U6 green, and U1 reads `returned=100 panicked=0`.
(3) The same in the twin's read: U6 red by name ("16 of 16 returned normally"), U2 and every in-process row green.

## 9. 2026-12-27: Go's own fields and Go's own code (issue 66)

COORD's ruling 20261227T084917Z: choice A of R's page of the same day, for the release after 1.26.12.2. G reads this section
before any code of the WaitGroup itself. The bubble record (9.3) does not wait for that read and is on this branch.

### 9.1 What is wrong

The count lives in `WaitGroupState`, an object the first use makes, and the struct holds a reference to it. So a copy of a
used `WaitGroup` counts for the original (`b := a; b.Done()` ends `a.Wait()`), `==` compares references and not counts, and a
print shows an address. Go keeps all of it in the value: `state` (the count, the number of waiters, the bubble flag) and `sema`.

### 9.2 The change

`sync/waitgroup.cs` becomes the converter's own output for Go's `waitgroup.go`, which is kept beside it today as
`waitgroup.cs.auto`. This is what `sync.RWMutex` got in b34e691366. The struct is Go's sixteen bytes; `Add`, `Done`, `Wait` and
`Go` are Go's lines. Waiting goes through `runtime_SemacquireWaitGroup` and `runtime_Semrelease`, both already bodied over golib's
`RuntimeSemaphore`, whose table is keyed by the pointer to the semaphore word.

`WaitGroupState`, `Gate`, `Generation`, the waiter list, `wgAddBubble`, the hand-written spin and the `DeepEqual` case go. What
stays hand-written is `Waitꞏtwin`, in a companion file.

Three things follow without a line of their own:

- The two `Add`-side misuse panics that section 6 names as unreachable become reachable, in Go's window.
- The position limit of section 6 ends: the converter writes this file's position record, so a traceback names Go's lines.
- A copy taken while a goroutine waits behaves as in Go. The copy has the waiter count but another `sema` address, so its
  `Done` releases a permit nobody waits for.

### 9.3 The bubble record (on this branch, with its tests)

Go keeps "which bubble does this WaitGroup belong to" on the heap object, as a special at the pointer's offset. We kept it on
`WaitGroupState`. It is now golib's `SyncTestAssociations`, and `internal/synctest`'s `associate`, `disassociate` and
`isAssociated`, which refused until now, forward to it. Go's code can then call them as written.

- **Key**: the allocation (`ReferentObject`) and the place in it (`PointerOrderToken`, the allocation's number plus the Go
  offset). It is the same for every pointer to one variable. A copy, or the element of a grown slice, is another place.
- **It does not keep its WaitGroup alive.** The table is a `ConditionalWeakTable`, and a record is two numbers. A record that held
  the pointer would leak: `unsafe.Pointer(p)` pins the storage through the pointer's box, so a boxed pointer into a slice's array,
  held by a record of that array, would keep both for the life of the process.
- **It does not die before its variable, and outlives its bubble.** The record holds the bubble's number, as Go's does. A second
  bubble is told "multiple synctest bubbles" also when the first has ended.
- **Never associated**, as in Go, where there is no heap span: nil, a package-level variable, C memory, the zero-size base.

`SyncTestAssociationsTests` has a row for each. Red arm: with a strong table in place of the weak one,
`ARecordDoesNotKeepItsVariableAlive` fails by name ("variable 0 was kept"); restored byte-identical.

### 9.4 The twin

`Waitꞏtwin(this ж<WaitGroup>)` keeps its frozen signature. Its body becomes Go's `Wait` with one line changed: an awaitable
acquire in place of `runtime_SemacquireWaitGroup`. That acquire is new in `RuntimeSemaphore`: it queues a waiter that carries a
`GoParkSlot` where a plain one carries an event, and `Release` readies the goroutine and then wakes whichever it finds. The rules
of `waitParkedAsync` move with it unchanged: the scope ends in the catch and after the await, never in a finally, and a refused
park takes its waiter out of the queue. A woken twin that finds the permit taken queues again, as a plain waiter does.

### 9.5 The cost, before a seat is asked

The table of section 8, old against new on one box in both orders, one and 64 waiters, close and asleep. A plain waiter of
`RuntimeSemaphore` sleeps on a `ManualResetEventSlim` of its own, which spins by default. So the 7 to 9 times of section 8 are not
expected, and the serial re-take of `Gate` that cost 64 sleeping waiters 8 percent has no counterpart. Expected against it: `Add`
that reaches zero releases waiter by waiter through the table, and a parked waiter allocates its queue entry and event. **A loss
of more than a tenth in any shape goes to COORD with the numbers before the seat.**

### 9.6 Rows and gates

- A behavioral row, red on the released converter: a copy after `Add`, a struct copy, `==` of used and unused groups, `%+v`, a copy
  taken while a goroutine waits, and a WaitGroup in a slice that grows.
- The rows of section 4, the twin's and the bubble's stay and must pass; those that read `WaitGroupState` or `wgAddBubble` are
  rewritten against `state` and `sema`, and each rewritten row is shown red once.
- Go's own `sync` and `internal/synctest` suites.
- C3's lifetime programs over the table: a WaitGroup in a slice that grows, in a struct that is copied before its first use, and
  collected while a bubble still names it.
- The twin rows under one and under four processors.
- GolibTests whole, the converter's suite, the check of all goldens, and the library build on the three systems.

### 9.7 Questions for G

1. The awaitable acquire in `RuntimeSemaphore` (9.4), or a second waiter list for twins as today?
2. `Release` is called once per waiter, as in Go. Is a `Release(s, n)` that takes the bucket's lock once worth having if the
   64-waiter shape loses, or is that for the numbers to say first?
3. The fatal of two bubbles was read at `wgAddBubble`, because the process exits on it. With Go's code there is no such method. A
   child process per fatal, or is `SyncTestAssociations`' own answer enough beside one child row for each of the two texts?

### 9.8 2026-12-27: G's read (20261227T094654Z), and what the code does

GO, with two MUSTs and a wider timing gate. As built:

- **MUST 1, a refused twin leaves a permit behind.** 9.4 was wrong to say that a refused park only has to leave the queue: the
  waiter is in `state` by then. `Waitꞏtwin` now asks `GoScheduler.RequireParkable` before the CompareAndSwap, with the same two
  refusals as `ParkPending`, so nothing has to be undone. The row `twin-refused-park-leaves-no-waiter` uses the group again; with
  the question asked after the count it fails: "the next, correct Wait after a refused twin threw ... reused".
- **MUST 2, the name.** The awaitable acquire is `RuntimeSemaphore.AcquireParked`, which the twin generator does not match.
- **Question 1**: one queue. A twin that is handed a permit sets `Resumed`, as a plain waiter does. **Question 2**: `Release` once per
  waiter. **Question 3**: one child process for each of the three fatal calls, and each child records that its first `Add` passed.
- **The rows that held `Gate`** write the interleaving: with K waiters parked, the next writer's word goes into `state` and `sema` is
  released K times. U9's "asleep or not" went with the hand-written spin it was about; in its place a waiter is released as soon as
  it is counted, 2,000 times. `Add`'s first misuse panic has a row (`state` = 1, then `Add(1)`). Its second is a race between two
  of `Add`'s own instructions and has none.
- **Seen red**, each restored byte-identical: the question after the count; neither `Wait` reading the state again; `Add` without the
  bubble half and without the misuse panic.
- **Section 6's position limit** has ended. The struct is sixteen bytes; reflect, `==`, `%+v` and `DeepEqual` read Go's fields.

### 9.9 2026-12-27: the cost, measured, and the two losses

New time divided by old time. The old arm is the library of 9.3's commit; 12 to 21 rounds, the arms alternating. Below one is
faster.

| Shape | Windows | Linux |
|---|---|---|
| 64 waiters, awake | 0.32 | 0.29 |
| 64 waiters, asleep | 0.63 | 0.60 |
| `Done` from 8 goroutines | 0.27 | 0.41 |
| one waiter, awake | 1.07 | 1.04 |
| one waiter, asleep | 1.00 | 1.00 |
| 64 tasks | 1.03 | 1.06 |
| `Add` and `Done`, nobody waits | 1.07 | 1.10 |
| one task, main waits | 0.99, and 1.20 in a second run | 0.98 |
| a fresh group each time | 1.24 and 1.22 | 1.04 |

With the green goroutine model (`GO2CS_MN`), Windows and Linux: 64 waiters 0.26 and 0.25, 64 asleep 0.61 and 0.60, one waiter 1.06
and 1.03. On Windows the same library against itself read 0.885 on that last shape, so its 1.06 decides nothing yet.

**Loss 1, a fresh group: 26 ns** (125 to 151 ns on Windows) and 24 bytes (168 to 192). Each atomic call on `state` makes an object
for the field's address. The same source with the field used in place reads 0.48 of the old time and 112 bytes; that is J465, a
converter change of its own.

**Loss 2, a waiter that sleeps: 288 bytes** (1,066 to 1,354): the semaphore's queue entry, its event and its table entry. `RWMutex`
pays the same for each waiter already.

**Lifetimes, C3's programs** (golib `WaitGroupLifetimeTests`): a waited group inside a slice that grows, in a struct that is copied
after the wait, and unreachable while its bubble still runs. The same three in Go print the same lines. Each was seen red, with a
record that keeps its variable and with a wait that is never durable. The WaitGroup, bubble and semaphore tests (82) also pass with
one and with four processors, in .NET (`DOTNET_PROCESSOR_COUNT`) and in Go's count (`GOMAXPROCS`).

**Go's own suites** on Windows, by the validated sweep: `sync` 48, `internal/synctest` 59, `testing/synctest` 18, all pass.
