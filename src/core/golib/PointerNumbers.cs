// PointerNumbers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

/// <summary>
/// The conversion of a number to a pointer, <c>(*T)(unsafe.Pointer(p))</c>, for every T: <see cref="ж{T}.FromNumber(uintptr, object?, bool)"/>
/// passes what only T knows as a <see cref="Pointee"/>. Every result is a <c>*T</c>.
/// </summary>
internal static class PointerNumbers
{
    // What the direct conversion answers, `(*T)(unsafe.Pointer(&x))`, where x's own storage reads as a T: the pointer it is, or a view.
    internal static object? ViewOfRoot(object source, Pointee pointee) =>
        ReinterpretAliasing.UltimateRoot(source) is IReinterpretSource root && ReinterpretAliasing.HoldsForRoot(root, pointee.Type, pointee.Size, pointee.HoldsReferences)
            ? pointee.IsPointer(root) ? root : pointee.NewView(root)
            : null;

    // DOOR C'S NATIVE ARM (docs/phase4/DESIGN-array-pointer-doors.md 20, D5). unsafe.Pointer.ToArray<E> passes the N of
    // `(*[N]E)(p)` and the opener that builds the window; every other caller passes none, and this is the method above.
    // Every arm runs in its own order and answers as it does without a length: the same-type alias (1), the zero base,
    // the order token (2a, through the interior-alias step), the reinterpret, and token arithmetic (3), which still
    // refuses. The opener replaces only what stood at arm 5: the refusal of an array view over a number no Go value
    // owns (resolved null), and the fall-through to a NativeBox<array<E>> over a PINNED real address of another pointee
    // (arm 2b), a box whose Value reads element bytes as an array header. A tagged number never reaches it: a token
    // names no user memory and is not an address to open a window over. The opener cuts a window only over C memory or
    // over Go storage a box holds still for all N elements, anchored on that box, and answers null otherwise; the
    // conversion then runs on exactly as it does without a length. An address inside a Go value that nothing holds
    // still (a field of a struct that holds a reference, which cannot be pinned) is no window: the collector may move
    // the value, and a window over its old address would read and write whatever is there now.
    internal static object FromNumber(nuint number, object? carried, nint arrayLength, Func<nuint, nint, object?, object?, object?>? arrayOpener, bool bare, Pointee pointee)
    {
        // Moved out of the array it was made from, into the field, the row or the element beside it; or to an array around it, of
        // which no address says where its elements are.
        bool outside = false;

        if (carried is NativeBox<byte> moved && (pointee.IsArray || moved.IsOutside(number, pointee.Used)))
        {
            if (Beside(moved, number, pointee) is { } beside)
                return beside;

            outside = moved.IsOutside(number, 1);
        }

        // A pointer to MANAGED storage has no address to have been converted from: what a
        // reflect projection handed out was an order token (see ManagedPointerTokens). Recover
        // the box that token named, so the result aliases the very storage the reflect Value
        // did — instead of a native box over a number that is not an address.
        // ONE resolve, its result classified rather than re-queried: the Q44 §10.5 census needs to
        // distinguish "resolved to another pointee type" from "did not resolve", and calling Resolve
        // twice could answer differently across a collection.
        // Another object that lies where such a pointer was moved to, which no variable is known around, is not what is beside the
        // array in Go. It was read and written in silence.
        object? resolved = outside ? null : ManagedPointerTokens.Resolve(number);

        // A NUMBER NO POINTER ANSWERS: one that carries nothing, in user memory, that resolved to nothing. Every arm below that
        // is not the fall-through asks for a resolved box, an order token (its tag is a bit no user address has) or an array
        // pointee, so this is the fall-through, reached at once. It is memory no Go value owns, or a number the program computed
        // inside Go memory, whose box then keeps what holds that memory still.
        if (resolved is null && carried is null && number != 0 && !ManagedPointerTokens.NamesNoUserMemory(number))
        {
            // The table a program reads by such numbers, one after another.
            if (bare && arrayOpener is null && !pointee.IsGoArray && !pointee.IsWord && !Q44RegistryCensus.Enabled && PinnedRuns.NamedAt(number) is { } named)
                return pointee.NewNative(number, null, named, aliasesAnOrderToken: false); // names its storage by the number, and answers no extent

            carried = PinnedRuns.SourceOf(number, out NativeExtent? past);

            // At the end of an array: the pointer that unsafe.Add moves there from the array, which is not read or written.
            if (past is not null)
                return FromNumber(number, NativeBox<byte>.AtTheEndOf(past, carried!), arrayLength, arrayOpener, bare, pointee);

            if (arrayOpener is null && !pointee.IsGoArray && !pointee.IsWord && !Q44RegistryCensus.Enabled && carried is not NativeBox<byte>)
            {
                if (carried is null)
                    return pointee.NewNative(number, null);

                if (bare && carried is IHeldStorage { NamedByNumber: false } run)
                    run.NamedByNumber = true;

                if (bare)
                    PinnedRuns.Named(number, carried);

                return pointee.NewNative(number, NativeDerivation.Kept(carried));
            }
        }

        // A NUMBER THE PROGRAM COMPUTED INSIDE GO MEMORY, `uintptr(unsafe.Pointer(&s[0])) + 16`: as if the pointer carried the
        // box that holds that memory still, which unsafe.Add's result does (PinnedRuns.cs).
        if (bare && carried is IHeldStorage computed)
            computed.NamedByNumber = true;

        // The program's own number (`bare`), not one golib took from a Go pointer: see IHeldStorage.NamedByNumber.
        if (bare && resolved is IHeldStorage storage)
            storage.NamedByNumber = true;

        if (pointee.IsPointer(resolved))
        {
            if (Q44RegistryCensus.Enabled)
                Q44RegistryCensus.Arm1();

            return resolved!;
        }

        // ONE NUMBER, TWO GO OBJECTS (G2). A container and its field 0 or element 0 share the number, and the box
        // registered there last may be the inner value's: `(*S)(p)` after a reflect-minted `&s.A` resolves the field
        // box. A live registrant that the number still names and whose pointee type IS T is the alias, as above.
        if (resolved is not null &&
            ManagedPointerTokens.ResolveWhere(number, resolved, pointee.Accepts, acceptByTypeAlone: true) is { } shared)
        {
            if (Q44RegistryCensus.Enabled)
                Q44RegistryCensus.Arm1();

            if (bare)
                ((IHeldStorage)shared).NamedByNumber = true;

            return shared;
        }

        // A pointer of another type to memory that is no Go object's, or to a buffer held still, which %p or reflect's Pointer registered:
        // the memory is read as a T, as it is where nothing was registered. A T laid over that pointer, or over the variable it reads
        // as a pointer, would be stored into there alone, and its fields would have numbers of their own.
        if (resolved is not null && PointerWordView.VariableOf(resolved) is IGoReflectBox { NativeAddress: var at and not 0 } memory && at == number)
            (carried, resolved) = (carried ?? memory, null);

        // The number of what a T begins with, a field or an array's first element: the pointer to the T (PointerExtensions.HolderOf).
        if (resolved is not null && PointerExtensions.HolderByNumber(number, resolved, pointee) is { } holder)
            return holder;

        // The zerobase's address, read back as a pointer to a zero-size type: a zerobase pointer of
        // that type, exactly what converting one to a number and back is in Go. The box answers the
        // zerobase's identity (GoZeroBase), and a zero-size value has nothing to read or write.
        if (GoZeroBase.Is(resolved) && pointee.NewZeroSize() is { } empty)
            return empty;

        // ARM 2 (§10.3): the token named a LIVE box whose pointee type is not T. COUNTED FIRST and
        // unconditionally, so the census still reports every arrival at this arm -- including the 2a
        // subset the line below now diverts. An instrument that stops counting the cases a fix
        // handles cannot show the fix working.
        if (Q44RegistryCensus.Enabled && resolved is not null)
            Q44RegistryCensus.Arm2(pointee.Type, resolved,
                                   ManagedPointerTokens.CurrentToken(resolved) == number);

        // ARM 2a, CLASSIFIED HERE AND ANSWERED AT THE DEREFERENCE (2026-09-20). The number IS a live
        // box's own ORDER TOKEN and that box's pointee type is not T: a REFERENCE-BEARING pointee
        // registered an order token rather than an address (the forward operator's
        // PointerStorage.None arm below), so NO MEMORY ANSWERS TO THIS NUMBER.
        //
        // ⚠ A REFUSAL STOOD HERE FOR ONE MEASUREMENT AND WAS WITHDRAWN, with the measurement kept so
        // nobody rebuilds it. Refusing the CONVERSION took SEVEN GolibTests red against an empty base
        // -- PointerTokenConversionTests' "loud form" row, four ReinterpretSourceRetentionTests, and
        // one each in RuntimeHashFamilyTests and SliceHeaderReinterpretTests -- because the native box
        // OVER THE TOKEN is load-bearing and deliberate: its address IS the token, which is how
        // PointerExtensions.Reinterpret's unpinnable class (ж.PointerExtensions.cs:185) and the
        // boundary wrappers recover the source. The design had already ruled on exactly this, in as
        // many words at RuntimeHashFamilyTests.cs:182 -- "a dereference is the row-level fault the
        // design chose, never a number". So the conversion is ADMITTED, the fact travels IN THE BOX,
        // and the fault lands where the charter puts it.
        //
        // WHAT THE FLAG BUYS is the failure MODE, which is the whole of the fix: the dereference was
        // an UNCATCHABLE AccessViolation on an unmapped page and is now a caught panic that names
        // itself. Go's own `setField` -- `*(*V)(unsafe.Add(unsafe.Pointer(&in), offset))` at
        // reflect/all_test.go:1409, called at OFFSET 0 over `struct{_, a, _ func()}`
        // (all_test.go:1510) -- is that write, and it ended reflect's test host at TestIsZero with 195
        // tests started and no verdict for any of them.
        //
        // The arithmetic refusal below cannot cover this BY CONSTRUCTION: IsTokenArithmetic requires
        // `allocationBase != number`, and at offset 0 the number IS the base.
        //
        // SCOPED BY IsOrderTokenAt, which tests three facts rather than "resolved to another pointee
        // type": the offset-0 sites over PINNED storage (arm 2b, a REAL address through the
        // provenance route) and the native-backed kinds are NOT flagged and dereference exactly as
        // they do today. A flag drawn one step wider would refuse real reads, and nothing else in the
        // tree would notice -- the rows would still report and the packages would still pass.
        //
        // The model question -- a Go-layout byte offset into CLR-auto-laid-out storage -- is NOT
        // answered here, exactly as the arithmetic twin does not answer it. It stays open, and says
        // so out loud instead of corrupting memory.
        bool aliasesAnOrderToken = resolved is INilPointer tokenBox &&
                                   tokenBox.IsOrderTokenAt(number);

        // THE INTERIOR-ALIAS STEP (seat (c), M4; GoReflect.InteriorAlias.cs), at offset 0. Taken ONLY
        // where the flag above is set -- a box that today would refuse its first dereference -- so no
        // conversion that works today reaches it. It answers a real alias only where the base's Go
        // layout puts a T-typed node exactly at this offset (`*(*V)(unsafe.Pointer(&s))` over a
        // struct whose first field IS a V); any other shape keeps the flagged carrier unchanged.
        if (aliasesAnOrderToken && Interior(resolved!, 0, pointee, fromArm3: false) is { } prefix)
            return prefix;

        // THE INTERFACE-WORDS STEP (C45-INTERIOR-REACH, wall W6; ж.InterfaceWordsBox.cs), at offset 0. go-toml's
        // MakeTypeID reads a reflect.Type variable as [2]unsafe.Pointer; an interface box's token has no memory
        // behind it, so the words are materialized from the live interface, read only. Taken only where the flag
        // above is set and the box's pointee is an interface type; every other carrier is unchanged.
        // Asked through the non-generic door, so that no conversion to another pointee builds the box (AOT size).
        if (aliasesAnOrderToken && InterfaceWordsViews.TryMint(pointee.Type, resolved!) is { } words && pointee.IsPointer(words))
            return words;

        // THE REINTERPRET STEP, at offset 0: the view the DIRECT conversion builds. Go's
        // `(*int)(unsafe.Pointer(&r.op))` over `op opcode` is Reinterpret<opcode, nint>, an alias of the
        // field's storage; `(*int)(unsafe.Pointer(v.UnsafeAddr()))`, the same pointer through reflect's
        // number, arrived here and fell through to a native box over the token, whose first dereference
        // panics (gojq's code tests; BOARD 2026-11-07). Taken only where the number IS the resolved box's
        // own order token -- reflect hands out that token for a reference-free pointee too, which the flag
        // above does not cover -- and only where the same rule that decides the direct form holds
        // (ReinterpretAliasing.HoldsForRoot, over the same root). A pinned real address (arm 2b) is not
        // the box's token and keeps its native box; a pair the direct form refuses keeps today's carrier.
        // A REAL ADDRESS is excluded first, keyed on the NUMBER: every managed order token carries the tag and
        // no real address does, so a native box AND a view whose token is a native address (a field of an
        // element over native storage, whose own NativeAddress reads 0) keep the native-address route below.
        // The NativeAddress clause stays beside it, the box-kind half of the same exclusion.
        if (ManagedPointerTokens.IsTaggedToken(number) &&
            resolved is IGoReflectBox { NativeAddress: 0 } && ManagedPointerTokens.CurrentToken(resolved) == number &&
            ViewOfRoot(resolved, pointee) is { } direct)
        {
            return direct;
        }

        // THE VARIABLE AROUND IT. The number is a variable's and its first field's, an array's and its first element's, and only
        // the inner one was registered: `(*T)(unsafe.Add(unsafe.Pointer(&t.b), -8))` after `uintptr(unsafe.Pointer(&t.a))`. The
        // pointer that was moved knows the variable, and so does the table of the variables that numbers were made in.
        if (resolved is not null && ManagedPointerTokens.IsTaggedToken(number) && (Carried(carried, number, pointee) ?? ElementSibling(number, pointee)) is { } around)
            return around;

        // THE REFUSAL. A number inside a LIVE token's own 4 GiB block, that is not that token, is
        // a token somebody did arithmetic on — `unsafe.Add(unsafe.Pointer(&v), offset)` over storage
        // that has no address. Answering a native box over it is not "best effort": the write that
        // follows lands on an unmapped page and takes the process down UNCATCHABLY, which is how
        // reflect's TestIsZero went from 388 verdicts to 167 — not more broken, just no longer alive
        // to report. Refusing by name restores the failure MODE the tree had before the token arm
        // existed (a caught panic the arm recovers from) without pretending the underlying model
        // question is answered: a Go-layout byte offset into CLR-auto-laid-out storage still has no
        // meaning, and now says so out loud instead of corrupting memory.
        bool heldField = false;

        if (ManagedPointerTokens.IsTokenArithmetic(number))
        {
            if (Q44RegistryCensus.Enabled)
                Q44RegistryCensus.Arm3();

            // The same interior-alias step, at the offset the arithmetic added. Before it this line
            // refused unconditionally; it still refuses, by the same name, for every offset that does
            // not land exactly on a T-typed node of the base's Go layout.
            // The walk starts at every live Go object the base number names: the one registered there last may be
            // the container's field 0 or element 0, from which no walk reaches the container's other fields (G2).
            if (ManagedPointerTokens.ResolveArithmeticBase(number, out nuint offset) is { } arithmeticBase &&
                InteriorOfAny(number - offset, arithmeticBase, offset, pointee) is { } interior)
            {
                return interior;
            }

            // THE ELEMENT-STRIDE STEP (C45-INTERIOR-REACH (a); ж.ElementStorage.cs). The walk above goes DOWN one
            // Go object and never across to a sibling, so `base + k*stride` from an element token of a
            // reference-bearing element type refused here. The token's allocation id maps back to the
            // element storage it was minted over, and the element the stride names answers it.
            if (ElementSibling(number, pointee) is { } sibling)
                return sibling;

            if (Carried(carried, number, pointee) is { } own)
                return own;

            heldField = ViewHeldField(ref number, ref carried, ref resolved);

            // Nobody did arithmetic where the number is that of a live pointer to a field or an element, `(*byte)(unsafe.Pointer(&t.m))`
            // over a struct m that holds a string. Such a pointer has a place but no bytes to read, as one to t has (arm 2a).
            if (!heldField && (carried ?? resolved) is INilPointer { IsNilPointer: false } place && place.PointerOrderToken == number)
                return pointee.NewNative(number, place, aliasesAnOrderToken: true);

            if (!heldField)
                throw RuntimeErrorPanic.UnsafePointerArithmeticWithoutAddress();
        }

        // A number the table no longer answers, though the pointer keeps the object it names.
        if (resolved is null && Carried(carried, number, pointee) is { } kept)
            return kept;


        // The same element-stride step for a number that resolved to nothing and is not arithmetic on a LIVE box:
        // a stride that lands on element 0 (the allocation base itself) or on an element no box was minted for.
        // A number no element storage names keeps the arms below, unchanged.
        if (resolved is null && ManagedPointerTokens.IsTaggedToken(number) &&
            ElementSibling(number, pointee) is { } strided)
        {
            return strided;
        }

        // The bytes of a number field of a value that holds references, by its number: `(*byte)(unsafe.Pointer(p + 4))`, p the
        // uintptr of &t.n. The number is the field's place and no address (NumberIsItsPlace), so the field is held still and
        // the view is cut over its own bytes, from its address on.
        if (!heldField && !aliasesAnOrderToken)
            ViewHeldField(ref number, ref carried, ref resolved);

        // ⚠ CLASSIFIED FROM THE RESOLVE ALREADY PERFORMED, never a second call. This line read
        // `ManagedPointerTokens.Resolve(...) is null` until 2026-09-08, and that made the census
        // NOT OBSERVATION-ONLY: `Resolve` EVICTS — a dead weak entry is TryRemove'd and the count
        // reassigned — so enabling the census mutated the registry at moments the uninstrumented
        // program never would. i9 measured the consequence: the banked `os` row flipped PASS -> FAIL
        // with the env gate as the ONLY variable, twice, in both directions. Reaching this line
        // already means `resolved` was not a `ж<T>` and the arithmetic refusal did not fire, so
        // `resolved is null` IS arm 4 — the same verdict, from a value already in hand, with the
        // census performing exactly the calls the census-off path performs.
        if (Q44RegistryCensus.Enabled && resolved is null)
            Q44RegistryCensus.Arm4();

        // ARM 5 — THE SAFETY FLOOR, and it is the one arm here that refuses a SHAPE rather than a
        // number (q100; docs/phase4/DESIGN-native-array-view.md §4, whose §4 amendment block says
        // why this is PROVENANCE-tested and not type-tested).
        //
        // `array<E>` is a MANAGED struct whose first field is an `E[]` reference, and a native box
        // materializes its value with `Unsafe.AsRef<T>((void*)addr)` — so composing the two
        // REINTERPRETS whatever bytes live at that address AS A MANAGED REFERENCE and dereferences
        // it. Measured in GolibTests against golib directly: zeroed memory reads `Length = 0`, a
        // SILENT WRONG ANSWER, and memory filled with 0xAB reads `Length = -1414812757` — the data
        // bytes themselves. It fabricated a managed reference out of content and returned a number
        // instead of faulting, by luck. That is a type-safety hole, not a wrong result.
        //
        // ⚠ THE DISCRIMINATOR IS THE ADDRESS'S PROVENANCE, NEVER A TEST ON T, and that is why this
        // arm sits HERE rather than at the `array<E>` end. A floor keyed on T alone was ratified and
        // then WITHDRAWN AS SPECIFIED on lane R's measured disproof — 6 of 609 behavioral tests red,
        // because pinned-managed round-trips, pointer-shaped T and container shapes over pinned
        // storage are all Go-legal and all arrive at this same operator; Go's own
        // `*(*[2]uintptr)(p)` over pinned managed storage is one of them. What separates them is
        // whether the address carries a PROVENANCE RECORD, and FIRING at this line means it carries
        // none. That record is what docs/phase4/DESIGN-pointer-provenance.md (RATIFIED, landed)
        // supplies, and this floor was not implementable before it existed.
        //
        // ⚠ REACHING this line does NOT mean that, and the distinction is load-bearing rather than
        // pedantic. THREE things above divert control: arm 1 RETURNS the recovered box, and the two
        // refusals — arm 2a's order-token refusal and the token-arithmetic one — THROW. The census
        // calls themselves are `if (Q44RegistryCensus.Enabled && …)` COUNTERS: they divert nothing,
        // and on the production path, with the census off, they do not execute at all.
        //
        // ⚠ THIS PARAGRAPH SAID "arms 2 and 4 divert nothing" AND IT IS NOW HALF FALSE — corrected
        // here rather than left to read as the design (2026-09-20, the arm 2a refusal). Arm 2 is no
        // longer only a counter: its 2a SUBSET (the number IS a live box's order token, a
        // reference-bearing pointee with no address) now throws before this line, because the write
        // that followed the native box was the uncatchable fault that ended reflect's test host.
        // What still arrives HERE with `resolved` NON-null is arm 2b — an address resolving to a
        // LIVE box of another pointee type through the PINNED-provenance route, a real address — and
        // what lets it through is the `resolved is null` conjunct in the condition below.
        //
        // ⚠ WHICH IS WHY THE CONDITION IS NOT SIMPLIFIED TO `if (pointee.IsGoArray)`. That conjunct
        // looks redundant only to a reader who believes reaching implies firing — and the edit it
        // invites IS the type-tested floor that was ratified and then WITHDRAWN AS SPECIFIED at
        // 6 of 609 behavioral tests red. NativeArrayViewFloorTests arm 3 is the regression test that
        // would catch it, a unit-level proxy for that tier rather than a measurement of it. This
        // paragraph replaces a sentence that asserted the opposite (C2's second-lane read; the
        // comment was the one place a maintainer would look before making exactly that edit).
        //
        // It CURES NOTHING, and is not meant to: by the design's §1.5 liveness audit no live path on
        // the roster reaches these sites, so nothing that works today starts failing. What it buys is
        // that the NEXT arrival — and Phase 4 manufactures arrivals — announces itself HERE instead
        // of as a plausible panic several layers away. The netpoll recv cost a full misattribution,
        // through a design, a ratification and four documents, for exactly that reason.
        //
        // ⚠ TWO BOUNDS, stated rather than left to be found.
        //
        // ONE — the WEAK-ENTRY bound: a pinned address's provenance record is a weak entry that dies
        // with its box. A program that stashes a uintptr, drops every reference to the box and
        // converts back later would reach this arm and be refused — but that program is one Go
        // itself declares invalid, a uintptr not keeping its referent alive.
        //
        // TWO — the NO-PROVENANCE bound, which is the one the condition actually draws: this refuses
        // the no-provenance class, NOT "fabricated array views" in general. An address that resolves
        // to a LIVE box of a different pointee type, at an `array<U>` pointee, still falls through to
        // `NativeBox` UNREFUSED. That is by design and consistent with "It CURES NOTHING" above;
        // NativeArrayViewFloorTests arm 3 exercises that shape but asserts `IsNotNull` only, so the
        // bound is a stated property and not an accident of the arms. Widening to cover it would be
        // a different cut with its own measurement, not a tightening of this one.
        //
        // ⚠ THAT BOUND NARROWED ON 2026-09-20 and the sentence above is kept rather than rewritten,
        // because it still describes what THIS condition draws. What changed is upstream: the arm 2a
        // refusal now takes the ORDER-TOKEN half of "resolves to a LIVE box of a different pointee
        // type" before it can arrive. The half that still arrives — and that the sentence above is
        // now about — is arm 2b, the PINNED-provenance half, which is exactly the shape
        // NativeArrayViewFloorTests arm 3 drives: a fixed array pins its DATA address, so the number
        // is the pinned address and never the box's order token.
        //
        // `array.cs`'s AliasPointer needs no change of its own: its documented raw-metal fallback is
        // `return (ж<array<T>>)(uintptr)element!`, which funnels through this operator.
        //
        // NOT THE NUMBER 0 (2026-11-14). `(*[N]T)(unsafe.Pointer(nil))` is a nil pointer in Go and touches no
        // memory, but 0 has no provenance record either, so this line refused it through both doors until the
        // conjunct below (NativeArrayViewFloorTests.ANilPointerAtAnArrayPointeeIsANilPointer, red before it).
        // The fall-through answers a null native box, as it does for every other pointee.
        if (arrayOpener is not null && number != 0 && !aliasesAnOrderToken && !ManagedPointerTokens.NamesNoUserMemory(number))
        {
            // The opener answers null where no window may be cut: Go storage nothing holds still at this address,
            // or fewer bytes of it than the window needs. The conversion then answers what To answers, below.
            if (arrayOpener(number, arrayLength, resolved, carried) is { } window)
            {
                if (KeptArrayDoorCensus.Enabled)
                    KeptArrayDoorCensus.NativeArm(resolved is null, number, pointee.Type);

                return window;
            }
        }

        if (resolved is null && number != 0 && pointee.IsGoArray)
            throw RuntimeErrorPanic.NativeArrayViewWithoutElementStorage(pointee.Type);

        // A **T made from the address of a variable that holds a pointer's number, or a *func() from one that holds a func's word
        // (PointerWordViews.cs). The address route below refuses every read of it.
        if (pointee.IsWord && resolved is not null && WordAt(number, resolved, pointee) is { } held)
            return held;

        // Or of any other place in memory without references, an element of a [3]uintptr, eight bytes of a buffer, or C's memory: what
        // such a word can hold of a pointer or a func is its number.
        if (pointee.IsWord && !aliasesAnOrderToken && number != 0 && !ManagedPointerTokens.NamesNoUserMemory(number) &&
            PointerWordView.OverMemory(number, NativeDerivation.KeptResolved(resolved, false) ?? NativeDerivation.Kept(carried), pointee.Type) is { } word)
        {
            return pointee.NewWordView(word);
        }

        // The fall-through, carrying arm 2a's verdict IN THE BOX. `aliasesAnOrderToken` is false for
        // every other arrival, so an ordinary native pointer's dereference gains a branch on a
        // readonly field and NOTHING ELSE -- no registry lookup, no resolve, no work the census-off
        // path did not already do. The knowledge was computed once, at the one place that had the
        // resolved box in hand; making the accessor re-derive it would put a token lookup on every
        // native read in the corpus.
        //
        // What the pointer CARRIED is kept here and only here, and only where the resolve kept nothing: a number that
        // missed the registry (an interior address of Go memory: only a box's own address is registered) used to
        // mint a box with no source and no pin under a pointer still in use.
        if (pointee.IsStruct && (carried ?? resolved) is IGoReflectBox inside && AroundAt(inside, number, pointee) is { } whole)
            return whole;

        if (resolved is null && carried is NativeBox<byte> mover && mover.Onward(number, pointee) is { } onward)
            return onward;

        return pointee.NewNative(number, NativeDerivation.KeptResolved(resolved, aliasesAnOrderToken) ?? NativeDerivation.Kept(carried), aliasesAnOrderToken: aliasesAnOrderToken);
    }

    // Puts the address of the field that the number names in its place, and in `carried` the pointer that holds the field there.
    private static bool ViewHeldField(ref nuint number, ref object? carried, ref object? resolved)
    {
        if (FieldPlaces.HoldAt(number, out nuint at) is not { } hold)
            return false;

        number = at;
        carried = new NativeBox<byte>(at, retainedSource: hold);
        resolved = null;
        return true;
    }

    // The element-stride step's one call shape: the element the number's stride names, then the interior walk for
    // any remainder inside that element (a field of the k-th element), or null where no element storage names it.
    private static object? ElementSibling(nuint number, Pointee pointee)
    {
        if (ElementStorages.Element(number, out nuint remainder) is not { } element)
            return null;

        if (remainder == 0 && pointee.IsPointer(element))
            return element;

        return Interior(element, remainder, pointee, fromArm3: true);
    }

    // The interior-alias step's one call shape, shared by both refusal arms: walk, record the path
    // shape when the census is on, and answer the alias box or null (today's refusal stands).
    /// <summary>
    /// The field at Go offset <paramref name="offset"/> of the Go object an ORDER TOKEN names, as a box of
    /// the pointee: the object's own field there, where one of this type sits at that offset (the interior
    /// walk the token-arithmetic arm of FromNumber takes), else null. A token names no memory, so this is the only answer a
    /// field of a view over it has (FieldRefBox.NativeFieldAt): `(*withIP)(unsafe.Pointer(&w)).b` over a `withPT` w, whose
    /// reference field has no address, reads w.b, as Go does (COORD 005734Z NIT 3a, the A-reviewer's RD7).
    /// </summary>
    internal static object? TokenField(nuint token, nuint offset, Pointee pointee) =>
        ManagedPointerTokens.ResolveWhere(token, box => Interior(box, offset, pointee, fromArm3: false));

    // The same for a number at offset 0. A method of its own: a lambda over `pointee` inside FromNumber makes an object at each call of it.
    private static object? WordAt(nuint number, object resolved, Pointee pointee) =>
        ManagedPointerTokens.ResolveWhere(number, resolved, box => Interior(box, 0, pointee, fromArm3: false));

    // The same for a token that arithmetic was done on, from the object that answered it last.
    private static object? InteriorOfAny(nuint token, object latest, nuint offset, Pointee pointee) =>
        ManagedPointerTokens.ResolveWhere(token, latest, box => Interior(box, offset, pointee, fromArm3: true));

    private static object? Carried(object? carried, nuint number, Pointee pointee) =>
        ManagedPointerTokens.CarriedAt(carried, number, out nuint offset) is not { } root ? null :
        offset == 0 && pointee.IsPointer(root) ? root : Interior(root, offset, pointee, fromArm3: true);

    // `(*Mid)(unsafe.Add(unsafe.Pointer(&o.Rows), 48))` is &o.Tail[1] where Tail lies after Rows. Rows has storage of its own, and
    // the address is past its end, but the pointer to the field knows the variable that the field is in: the pointer is the one
    // that the same move from &o answers. An element knows its array alone, so a move from &o.Rows[0] finds nothing here.
    private static object? Beside(NativeBox<byte> moved, nuint address, Pointee pointee)
    {
        if (!DerivedPlaces.TryNumber(moved, address, out INilPointer source, out nuint number))
            return null;

        return Carried(source, number, pointee) ?? (ManagedPointerTokens.IsTaggedToken(number) ? ElementSibling(number, pointee) : null);
    }

    /// <summary>
    /// The pointer to what begins with what <paramref name="pointer"/> names, and is at the same address: to the struct of a first
    /// field, to the array of a first element. Null where the pointer knows none.
    /// </summary>
    internal static object? StartsIn(object pointer) => pointer switch
    {
        IInsideAnother { Outer: var outer } => outer,
        IFirstFieldView { FirstFieldParent: { } parent } => parent,
        IHeldElement { MadeThrough: { } array } => IsFirstOf(pointer, array) ? array : null,
        _ => null
    };

    private static bool IsFirstOf(object element, object array) =>
        array is IArrayPointer pointer && pointer.TryElements(out _, out Array storage, out nint low, out _) &&
        element is IReinterpretSource source && source.TryGetElementArray(out Array? backing, out nint index) && index == low && ReferenceEquals(backing, storage);

    /// <summary>The pointer that places an array's elements where the array is in a struct or in another array, or null.</summary>
    internal static object? InVariable(object array) =>
        array is IArrayPointer pointer && pointer.TryElements(out _, out _, out _, out object? variable) ? variable : null;

    /// <summary>
    /// The struct around an array, by a pointer to an element: `(*T)(unsafe.Pointer(&amp;t.a[0]))` is &amp;t where a is t's first field.
    /// Null for a T that is no struct, or none that starts there, and where the array's variable is not known.
    /// </summary>
    internal static object? Around(object pointer, Pointee pointee) =>
        pointee.IsStruct && KnowsVariable(pointer, pointee) ? Carried(pointer, ((INilPointer)pointer).PointerOrderToken, pointee) : null;

    // The same, by the pointer or by one that was moved from it.
    private static object? AroundAt(IGoReflectBox pointer, nuint address, Pointee pointee) =>
        pointer is NativeBox<byte> moved && NativeDerivation.SourceOf(moved) is { } source ? KnowsVariable(source, pointee) ? Beside(moved, address, pointee) : null :
        pointer.NativeArgumentAddress() == address ? Around(pointer, pointee) : null;

    private static bool KnowsVariable(object pointer, Pointee pointee) => NativeDerivation.OutermostSource(pointer) is IHeldElement element && element.KnowsVariable(pointee.BeginsWithArray);

    private static object? Interior(object baseBox, nuint offset, Pointee pointee, bool fromArm3)
    {
        object? alias = GoReflect.ResolveInteriorAlias(baseBox, offset, pointee.Type, out string shape, out object? scalarTerminal);

        // THE SIZE-EQUAL PUN (C45-INTERIOR-REACH (b); GoReflect.InteriorAlias.cs header, owner ruling 2026-12-10). The
        // walk refused a scalar node at offset 0 as a type mismatch: answer it through the reinterpret view the DIRECT
        // conversion builds, only where neither side holds a reference, the sizes are equal, and the direct form's rule
        // holds over the same root. `type MyInt int64` read through *int64 is the case; int32 asked as int64 (size) and
        // a pointer slot asked as int64 (references) keep the refusal.
        //
        // SIDES THAT HOLD REFERENCES (2026-12-22, protobuf): the same, where the direct form's rule holds (`type Blob []byte`
        // read through *[]byte, []Enum through *[]int32), and a pointer variable read as a pointer of another type, whose
        // storage is a holder (PointerWordViews.cs).
        if (alias is null && scalarTerminal is not null &&
            PointerWordView.RootFor(scalarTerminal, pointee.Type, pointee.Size, pointee.HoldsReferences) is { } root)
        {
            alias = pointee.NewWordView(root);
            shape += " (size-equal pun)";
        }

        // THE SLICE-HEADER VIEW (2026-12-13, json-iterator's reflect2). The walk refused a slice node as a type mismatch: a
        // slice field of a struct, or the slice the base box itself holds, read as a pointer to a header struct, as
        // `(*sliceHeader)(ptr).Data == nil` in reflect2's UnsafeIsNil. The node's box answers through the same header box
        // the direct conversion builds; a node that is not a slice, and a pointee no compilation registered as a slice header
        // (SliceHeaderViewRegistrations, which go2cs-gen calls), keep the refusal. Not generic, so the header box is compiled
        // only for the registered header types under Native AOT.
        if (alias is null && scalarTerminal is not null && SliceHeaderViews.TryMint(pointee.Type, scalarTerminal) is { } header && pointee.IsPointer(header))
        {
            alias = header;
            shape += " (slice header view)";
        }

        if (Q44RegistryCensus.Enabled)
            Q44RegistryCensus.Interior(baseBox, pointee.Type, fromArm3, shape, alias is not null);

        return pointee.IsPointer(alias) ? alias : null;
    }
}

/// <summary>A pointer made from the pointer to what begins at its address.</summary>
internal interface IInsideAnother
{
    object Outer { get; }
}
