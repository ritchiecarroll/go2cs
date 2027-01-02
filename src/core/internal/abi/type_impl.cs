// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - TypeOf, TypeFor and the Type accessors: INSPIRED BY src/internal/abi/type.go, Go 1.26.11, funcs TypeOf, TypeFor;
//   methods Type.InterfaceType, Type.StructType, Type.ArrayType, Type.FuncType, FuncType.InSlice, FuncType.OutSlice,
//   Type.Elem, Type.ChanDir, Type.MapType, Type.Key, Type.Len, Type.Size. The same answers, read from a descriptor
//   synthesized from the value's managed type; Go's doc comments are kept where the contract is Go's.
// - synthType, synthesizeDescriptor and the other synthesize*, descriptorDimsKey and the chan-direction helpers:
//   original go2cs code. The descriptor synthesis the accessors stand on.
using go;
using GoSigDims = go.golib.GoSigDims;

// Hand-finished conversion (the reflection bridge — Phase 4).
//
// Go's abi.TypeOf reads an interface's type-word via unsafe.Pointer to reach a Go runtime type
// descriptor that has no managed equivalent: an `any` here is a single System.Object reference, not
// a two-word eface over a descriptor, so reinterpreting the reference reads garbage and NREs (the
// first operational hit is fmt.Print/Sprint → doPrint → reflect.TypeOf(arg).Kind()). Instead,
// synthesize an abi.Type descriptor whose Kind_ is classified from the value's managed System.Type
// (golib GoReflect.KindOf), and record the System.Type on the descriptor box so the hand-owned
// reflect Type/Value methods can recover Go type info from it. The converter skips the auto form of
// TypeOf via the manualConversionFuncs registry (go2cs/manualTypeOperations.go); this module marker
// also makes go2cs skip re-converting this file wholesale, and the overlay restores it over auto
// output on every reconversion. See docs/phase4/DESIGN-reflection-bridge.md.

[module: GoManualConversion]

namespace go.@internal;

using static abi_package;

partial class abi_package {

// The managed System.Type this synthetic abi.Type stands for — carried directly on the descriptor so
// the reflect Type methods (String/Name/Elem/Field) can recover Go type info from it (the reflect
// rtype wraps an abi.Type by value, so the field rides along the copy). Null for a non-synthesized Type.
// arrayDims is NON-IDENTITY cargo (increment 2): the Go array length(s) when the descriptor stands for
// an array type AND a source knew them (a live value, a declaring struct's zero-instance field
// initializers, a pointee behind an addressable Value) — reflect.Type interning stays keyed on the
// System.Type alone, so identity is deliberately length-blind (the recorded §5 limitation) while
// Len()/Size()/New/Zero consume real lengths wherever one is knowable. Null = unknown ([0]T is [0]).
// funcParamDims is the same NON-IDENTITY cargo one level out: a FUNC descriptor's per-parameter
// array dims, one entry per Go parameter and null where that parameter is not a fixed-size array.
// It exists because the parameter position is the one place no other dims source reaches — a
// `[32]byte` parameter has no value to measure and no field initializer to read, and the emitted
// delegate type is a bare Func<array<byte>, bool> that func([32]byte) bool and func([64]byte) bool
// share — so the converter stamps [GoArrayDims] on the parameter and GoReflect.FuncParamDims reads
// it back off the delegate INSTANCE here. RESULT dims ride funcSig below instead: a multi-result Go
// func returns a ValueTuple, which has no per-element attribute position, so the results are stated
// once for the method as a whole (GoReflect.FuncSigDims).
// chanDir is the same NON-IDENTITY cargo for the one part of a CHANNEL type the managed emission
// cannot hold: its direction. `chan T`, `chan<- T` and `<-chan T` are three distinct Go types over
// one golib channel<T>, so the direction reaches the descriptor from whichever source knew it — a
// live value (the converter seeds it at the make site), the value behind a pointer (`new(chan<- T)`),
// or a struct field's initializer-borne zero. Unstamped is the honest "nothing narrowed this",
// answered as BothDir, which is what ChanDir() reported for every channel before the cargo existed.
// keyDims is the same cargo one accessor over. The carried arrayDims describe what Elem() hands
// down — an array's tail, a pointer's pointee, a MAP's element — which leaves Key(), a map type's
// second accessor, with no slot at all: `map[[2]string][2]*float64` could carry the element's 2 and
// never the key's. So the key's dims ride here, stamped by the converter at the one position that
// reads them (a struct FIELD, whose map is nil at a decode target and reveals nothing), and handed
// down by Key() exactly as arrayDims are by Elem().
partial struct Type {
    [GoReflectCompanion] public System.Type? sysType;
    [GoReflectCompanion] public nint[]? arrayDims;
    [GoReflectCompanion] public nint[]?[]? funcParamDims;
    [GoReflectCompanion] public GoChanDir[]? chanDirChain;
    [GoReflectCompanion] public nint[]? keyDims;
    // sizeUnknown: the Go size could not be derived, so Size_ is NOT a size. C# spells every [N]T as one array<T>,
    // so a descriptor built from the type alone (abi.TypeFor[[2]string]()) has no length. Size(), Len() and
    // ArrayType() refuse by name on it rather than answer the plausible zero (see UnknownGoSize).
    [GoReflectCompanion] public bool sizeUnknown;
    // funcInChanDirs / funcOutChanDirs: a FUNC descriptor's per-parameter and per-result channel
    // DIRECTION, the direction twin of funcParamDims. `func(<-chan int)` and `func(chan int)` are
    // DISTINCT Go types over one managed delegate, so the direction joins the interning key and rides
    // down to In(i)/Out(i). Read from the [GoSigChanDir] go2cs-gen generates beside the method's
    // declaring type (GoReflect.FuncChanDirs / MethodChanDirs); null where nothing is carried.
    [GoReflectCompanion] public GoChanDir[]? funcInChanDirs;
    [GoReflectCompanion] public GoChanDir[]? funcOutChanDirs;
    // funcSig: the part of a FUNC descriptor's signature funcParamDims cannot hold -- the signature of each func-typed
    // position (GoSigDims), and the dims of a nested func type's results. `func(f func([2]uintptr, M) [2]uintptr)`
    // carries f's signature here, so In(0) hands down a func descriptor whose own In(0) and Out(0) know their length;
    // without it reflect_test's genValue asked reflect.Zero for a [?]uintptr and the refusal named it. The same
    // non-identity cargo as funcParamDims, keyed only by what it adds (GoSigDims.KeyTail), so a descriptor without it
    // keys exactly as before.
    [GoReflectCompanion] public GoSigDims? funcSig;
    // exact: the descriptor lacks nothing, where one of the same C# type that generic code made can (golib's GoReflect.SharedTypes.cs).
    // It is that of a declared func, which records the direction of each channel, and of a type that reflect built over the defined
    // interface type of a struct's field. Exactly makes it, and synthType never does.
    [GoReflectCompanion] public bool exact;
}

private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<ж<Type>, ж<Type>> s_exactDescriptors = new();

// Exactly is the descriptor that says of itself that it lacks nothing, one per descriptor. Only a type that can lack something has one.
public static ж<Type> Exactly(ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.exact || Ꮡt.Value.sysType is not { } st || !GoReflect.IsSharedType(st)) {
        return Ꮡt;
    }
    return s_exactDescriptors.GetValue(Ꮡt, static plain => {
        Type exact = plain.Value;
        exact.exact = true;
        return new StandardBox<Type>(exact);
    });
}

// synthType builds a managed-backed abi.Type from a System.Type: Kind_ classified from it (GoReflect),
// the System.Type carried on the descriptor, Go size/alignment stamped when knowable (binary's sizeof
// reads Size_ for the scalar kinds), and array dims carried as cargo when the caller knew them. The
// single builder behind both TypeOf (from a value) and reflect's Type.Elem/Field (from a type).
public static ж<Type> synthType(System.Type? st) {
    return synthType(st, null, null);
}

public static ж<Type> synthType(System.Type? st, nint[]? arrayDims) {
    return synthType(st, arrayDims, null);
}

// Descriptors are immutable once synthesized — intern them per (managed type, dims) so the
// per-TypeOf cost (kind classification + size stamping's field walk) is paid once, not per
// call (fmt classifies every argument; binary sizes in loops). The func param dims join the key
// for the same reason the array dims are in it: func([32]byte) bool and func([64]byte) bool are
// DISTINCT Go types over ONE managed delegate type, so interning them together would let the
// first to arrive answer In(0).Len() for both.
private static readonly System.Collections.Concurrent.ConcurrentDictionary<(System.Type, string), ж<Type>> s_descriptors = new();

public static ж<Type> synthType(System.Type? st, nint[]? arrayDims, nint[]?[]? funcParamDims) {
    return synthType(st, arrayDims, funcParamDims, GoChanDir.Unstamped);
}

public static ж<Type> synthType(System.Type? st, nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir chanDir) {
    return synthType(st, arrayDims, funcParamDims, chanDir, null);
}

// The SCALAR form is every pre-2b caller's entry and stays exactly as wide as it was: one stamped
// direction describes one channel. It lifts to the one-element chain, which normalization then
// renders to the identical key the scalar era produced — that equality is the whole backward-
// compatibility claim, and it is measured by the guard rows rather than asserted here.
public static ж<Type> synthType(System.Type? st, nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir chanDir, nint[]? keyDims) {
    return synthType(st, arrayDims, funcParamDims, chanDir == GoChanDir.Unstamped ? null : new[] { chanDir }, keyDims);
}

// normalizeChanDirChain is the ONE authority for a direction chain's canonical spelling, and it
// GENERALIZES the Both → Unstamped fold rather than replacing it. The rule, in three clauses:
//
//   - TRAILING "nothing narrowed" entries are trimmed. Both and Unstamped are the same claim (a
//     channel nothing narrowed IS bidirectional), so a chain ending in either says nothing its
//     absence would not say. This is the clause that keeps `chan<- chan T` — [Send, Both] — keyed
//     exactly as the scalar era's [Send], so no existing descriptor re-interns.
//   - INTERIOR entries are KEPT even when Both, because there they are load-bearing: `chan (<-chan
//     T)` is [Both, Recv], and dropping the head would spell `<-chan chan T`, a different Go type.
//     A chain is positional; only its tail is free.
//   - An ALL-Both chain normalizes to ABSENT, which is the scalar fold verbatim: it is what makes
//     reflect.ChanOf(BothDir, T) and a value-derived `chan T` land on ONE descriptor.
//
// That last clause is not hypothetical. ChanOf(BothDir, T) and MakeChan both stamped Both while
// every value-derived bidirectional channel read Unstamped, so checkSameType(ChanOf(BothDir, T1),
// (chan T1)(nil)) failed on descriptor identity before any direction semantics were in play
// (TestChanOf's first assertion). Normalizing at the stamp SITES instead would re-open the split
// with every new site — the token-class lesson: one authority, and this is it.
private static GoChanDir[]? normalizeChanDirChain(GoChanDir[]? chain) {
    if (chain is null) {
        return null;
    }
    int end = chain.Length;
    while (end > 0 && (chain[end - 1] == GoChanDir.Both || chain[end - 1] == GoChanDir.Unstamped)) {
        end--;
    }
    return end == 0 ? null : end == chain.Length ? chain : chain[..end];
}

public static ж<Type> synthType(System.Type? st, nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims) {
    return synthType(st, arrayDims, funcParamDims, chanDirChain, keyDims, null, null);
}

// The FUNC direction cargo joins last: every earlier overload forwards with none, so no descriptor
// the corpus already interned changes its key (descriptorDimsKey appends nothing for null).
public static ж<Type> synthType(System.Type? st, nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims,
    GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs) {
    return synthType(st, arrayDims, funcParamDims, chanDirChain, keyDims, funcInChanDirs, funcOutChanDirs, null);
}

// The func SIGNATURE cargo joins last, on the same terms: every earlier overload forwards with none, and none keys as
// nothing (an empty GoSigDims.KeyTail appends nothing), so no descriptor already interned changes its key.
public static ж<Type> synthType(System.Type? st, nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims,
    GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs, GoSigDims? funcSig) {
    if (st is null) {
        return default!;
    }
    // Cargo past a NAMED element is dropped first, before any stamp is compared, and from every chain the key holds:
    // `[]quad` (type quad [4]int) arrives as [4] from a value or a builder and as nothing from TypeFor or a typed nil,
    // and both are one Go type. quad answers its own length from its own marker when Elem() builds it, so the cut is
    // the one spelling every route reaches (GoReflect.OwnArrayDims).
    arrayDims = GoReflect.OwnArrayDims(st, arrayDims);
    // A defined map's KEY lengths and a defined func's lengths are type-level too (R-NADIM-ELEM): the wrapper's
    // [GoMapKeyDims], read when no cargo arrived, and the delegate's own Invoke, so a nil or TypeFor route and a value
    // route intern to one descriptor. A func's are what the declaration and the value's method state together, since
    // either can state less: a generic function's method has no length for its type parameter.
    // Key lengths past a named element that states them itself are dropped, as the array lengths are above
    // (GoReflect.OwnKeyDims): `*Sums` (type Sums []map[[2]int]string) arrives with [2] from PointerTo and without from a nil.
    keyDims = GoReflect.OwnKeyDims(st, keyDims);
    keyDims ??= GoReflect.TypeStampedKeyDims(st);
    (nint[]?[]? declaredParamDims, GoSigDims? declaredSig) = GoReflect.DelegateTypeDims(st);
    funcParamDims = GoSigDims.UnionDims(funcParamDims, declaredParamDims);
    funcSig = GoSigDims.Union(declaredSig, funcSig);
    if (keyDims is not null && GoReflect.DescribedKeyType(st) is { } keyType) {
        keyDims = GoReflect.ElementArrayDims(keyType, keyDims);
    }
    funcParamDims = ownFuncParamDims(st, funcParamDims);
    // A DEFINED type's cargo is TYPE-level (increment E3 follow-ups 7e-b / 7g): the converter stamps the
    // direction of `type R <-chan T` and the pointee's dims of `type P *[N]T` on the wrapper itself, beside
    // the [GoType] marker that cannot spell either, and every route -- a value, a slot, Elem() -- takes it
    // AHEAD of the key, so a nil and a live value of one named type intern to ONE descriptor (TestConvert's
    // matrix held MyBytesArrayPtr0 twice). The STAMP DECIDES: a defined type's direction and its pointee's
    // length are fixed by its declaration, so cargo a caller measured must agree with it, and cargo that
    // disagrees is refused by name rather than averaged (COORD's condition at 27c307e3d).
    if (GoReflect.OwnArrayDims(st, GoReflect.TypeStampedDims(st)) is { } stampedDims) {
        if (arrayDims is not null && !arrayDims.AsSpan().SequenceEqual(stampedDims)) {
            throw panic("reflect: descriptor cargo for " + GoReflect.GoTypeName(st) + " disagrees with its stamp: dims [" +
                        string.Join(",", arrayDims) + "] vs stamped [" + string.Join(",", stampedDims) + "]");
        }
        arrayDims = stampedDims;
    }
    // A DEFINED array type's declared chain (`type A [4]int`, `type M [2][3]int`), read off the leading
    // [N][M]... of its [GoType] marker (GoReflect.DefinedArrayDims). It decides every position it declares,
    // as the stamp above decides the whole chain, and ONLY those: a deeper carried chain reaches into a
    // NAMED array element, which answers its own length from its own marker when Elem() builds it. So a
    // carried tail past the declaration is dropped rather than compared, and one Go type interns to one
    // descriptor.
    else if (GoReflect.DefinedArrayDims(st) is { } declaredDims) {
        int compared = arrayDims is null ? 0 : Math.Min(arrayDims.Length, declaredDims.Length);
        if (!arrayDims.AsSpan(0, compared).SequenceEqual(declaredDims.AsSpan(0, compared))) {
            throw panic("reflect: descriptor cargo for " + GoReflect.GoTypeName(st) + " disagrees with its declared length: dims [" +
                        string.Join(",", arrayDims) + "] vs declared [" + string.Join(",", declaredDims) + "]");
        }
        arrayDims = declaredDims;
    }
    // A direction past a named channel is dropped in the same way (GoReflect.OwnChanDirs): `*R` (type R <-chan int).
    chanDirChain = GoReflect.OwnChanDirs(st, chanDirChain);
    if (GoReflect.TypeStampedChanDirChain(st) is { } stampedChain) {
        GoChanDir[]? carried = normalizeChanDirChain(chanDirChain);
        if (carried is not null && !carried.AsSpan().SequenceEqual(normalizeChanDirChain(stampedChain)!)) {
            throw panic("reflect: descriptor cargo for " + GoReflect.GoTypeName(st) + " disagrees with its stamp: direction chain [" +
                        string.Join(",", carried) + "] vs stamped [" + string.Join(",", stampedChain) + "]");
        }
        chanDirChain = stampedChain;
    }
    chanDirChain = normalizeChanDirChain(chanDirChain);
    funcInChanDirs = normalizeFuncChanDirs(funcInChanDirs);
    funcOutChanDirs = normalizeFuncChanDirs(funcOutChanDirs);
    // A signature that adds nothing to the key adds nothing at all (its parameter dims are funcParamDims), and only a func
    // type has one.
    if (funcSig is { KeyTail.Length: 0 } || funcSig is not null && GoReflect.KindOf(st) != GoReflect.Func) {
        funcSig = null;
    }
    string dimsKey = descriptorDimsKey(arrayDims, funcParamDims, chanDirChain, keyDims, funcInChanDirs, funcOutChanDirs, funcSig);
    // The factory is STATIC and the captured state travels as GetOrAdd's TArg. A lambda that closes
    // over locals cannot be cached by Roslyn, so the display class and its delegate were constructed
    // on EVERY call -- and because GetOrAdd's factory argument is built BEFORE the lookup, a cache
    // HIT paid for them too. synthType runs once per makeTypedValue, i.e. once per reflect.Value.Index,
    // i.e. per element per side of a DeepEqual walk, so the interning was working while the approach
    // to it allocated. Measured: TypeOf(preboxed int) 208.00 -> 0.00 B/op (a pure cache hit is now
    // free), and the golib object count did not move on ANY row -- a compiler-emitted closure is
    // outside golib's allocation counter and inside the CLR's, which is the meter AllocsPerRun reads.
    // This is the idiom the other ~28 GetOrAdd sites in reflect/golib/internal-abi already use.
    return s_descriptors.GetOrAdd((st, dimsKey),
        static (_, a) => descriptorOfStatedDirections(a.st, a.arrayDims, a.funcParamDims, a.chanDirChain, a.keyDims, a.funcInChanDirs, a.funcOutChanDirs, a.funcSig) ??
            synthesizeDescriptor(a.st, a.arrayDims, a.funcParamDims, a.chanDirChain, a.keyDims, a.funcInChanDirs, a.funcOutChanDirs, a.funcSig),
        (st, arrayDims, funcParamDims, chanDirChain, keyDims, funcInChanDirs, funcOutChanDirs, funcSig));
}

// descriptorOfStatedDirections gives a channel's direction one spelling, whichever way it arrives: in the managed type, as the element of
// slice<RecvChanᴅ<nint>> is RecvChanᴅ<nint>, or beside it (GoReflect.ChanDirections.cs). It answers the descriptor of the second, and null for
// what is spelled so. The table keeps the answer for the first spelling as well, so only its first use asks.
private static ж<Type>? descriptorOfStatedDirections(System.Type st, nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims,
    GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs, GoSigDims? funcSig) {
    System.Type plain = st;
    (GoChanDir[]? ins, GoChanDir[]? outs) = (funcInChanDirs, funcOutChanDirs);
    GoReflect.SplitChanDirections(ref plain, ref chanDirChain, ref ins, ref outs);
    if (plain == st && normalizeFuncChanDirs(ins).AsSpan().SequenceEqual(funcInChanDirs) && normalizeFuncChanDirs(outs).AsSpan().SequenceEqual(funcOutChanDirs)) {
        return null;
    }
    return synthType(plain, arrayDims, funcParamDims, chanDirChain, keyDims, ins, outs, funcSig);
}

// ownFuncParamDims cuts each parameter's dims past its first named element, as synthType cuts its own, and answers
// null when no position keeps any: `func([]quad)` from FuncOf carries nothing, and from a value it carried [[4]].
private static nint[]?[]? ownFuncParamDims(System.Type st, nint[]?[]? paramDims) {
    if (paramDims is null || !GoReflect.TryDescribedFuncShape(st, out System.Type[]? ins, out _, out _)) {
        return paramDims;
    }
    nint[]?[]? cut = null;
    bool any = false;
    for (int i = 0; i < paramDims.Length; i++) {
        nint[]? dims = i < ins.Length ? GoReflect.ElementArrayDims(ins[i], paramDims[i]) : paramDims[i];
        if (!ReferenceEquals(dims, paramDims[i])) {
            cut ??= (nint[]?[])paramDims.Clone();
            cut[i] = dims;
        }
        any |= dims is not null;
    }
    return any ? cut ?? paramDims : null;
}

// A func's direction vector is ABSENT unless some position is stamped Recv or Send: Both and
// Unstamped are the same claim (nothing narrowed it), so a vector carrying neither says nothing its
// absence would not say, and must key identically to it.
private static GoChanDir[]? normalizeFuncChanDirs(GoChanDir[]? dirs) {
    if (dirs is null) {
        return null;
    }
    foreach (GoChanDir dir in dirs) {
        if (dir == GoChanDir.Recv || dir == GoChanDir.Send) {
            return dirs;
        }
    }
    return null;
}

// funcChanDirAt is the direction of a func descriptor's i'th parameter or result, Unstamped when none.
public static GoChanDir funcChanDirAt(GoChanDir[]? dirs, int i) {
    return dirs is not null && i >= 0 && i < dirs.Length ? dirs[i] : GoChanDir.Unstamped;
}

// descriptorDimsKey renders the descriptor's dims cargo as the interning key's second component —
// shared with reflect's canonType so a Type wrapper and the descriptor it wraps are interned under
// the same knowledge classes.
public static string descriptorDimsKey(nint[]? arrayDims, nint[]?[]? funcParamDims) {
    return descriptorDimsKey(arrayDims, funcParamDims, GoChanDir.Unstamped);
}

// The channel DIRECTION joins the key for exactly the reason the array and func-param dims are in
// it: `chan<- int` and `chan int` are DISTINCT Go types over ONE managed channel<int>, so interning
// them together would let whichever arrived first answer ChanDir() and String() for both.
public static string descriptorDimsKey(nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir chanDir) {
    return descriptorDimsKey(arrayDims, funcParamDims, chanDir, null);
}

// The map KEY's dims join the key for the third time and the third reason, all the same reason:
// `map[[2]string]V` and `map[[3]string]V` are DISTINCT Go types over ONE managed map<array<@string>,
// V>, so interning them together would let whichever arrived first answer Key().Len() for both.
public static string descriptorDimsKey(nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir chanDir, nint[]? keyDims) {
    return descriptorDimsKey(arrayDims, funcParamDims,
        chanDir == GoChanDir.Unstamped ? null : new[] { chanDir }, keyDims);
}

// The chain renders "@" followed by its entries comma-joined, which makes a ONE-element chain
// spell exactly what the scalar spelled — "@2" for Send — so every descriptor the corpus already
// interned keys to the same string and nothing re-interns. A nested chain extends rightward
// ("@3,2" is `chan (<-chan T)`), and normalization guarantees the last entry is never a bare Both,
// so no two spellings of one Go type can reach this function.
public static string descriptorDimsKey(nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims) {
    return descriptorDimsKey(arrayDims, funcParamDims, chanDirChain, keyDims, null, null);
}

// A func's direction vectors render "^" + the parameters' directions, "/" + the results', AFTER
// everything the 4-argument form renders, and only when one is present -- so every key that form
// produced is unchanged and nothing already interned re-interns.
public static string descriptorDimsKey(nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims,
    GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs) {
    return descriptorDimsKey(arrayDims, funcParamDims, chanDirChain, keyDims, funcInChanDirs, funcOutChanDirs, null);
}

// A func's SIGNATURE cargo renders "~" + its key tail, after everything the 6-argument form renders and only when the
// tail is not empty -- so every key that form produced is unchanged and nothing already interned re-interns.
public static string descriptorDimsKey(nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims,
    GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs, GoSigDims? funcSig) {
    string key = descriptorDimsKeyWithDirs(arrayDims, funcParamDims, chanDirChain, keyDims, funcInChanDirs, funcOutChanDirs);
    string tail = GoSigDims.KeyTailOf(funcSig);
    return tail.Length == 0 ? key : key + "~" + tail;
}

private static string descriptorDimsKeyWithDirs(nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims,
    GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs) {
    string key = descriptorDimsKeyCore(arrayDims, funcParamDims, chanDirChain, keyDims);
    funcInChanDirs = normalizeFuncChanDirs(funcInChanDirs);
    funcOutChanDirs = normalizeFuncChanDirs(funcOutChanDirs);
    if (funcInChanDirs is null && funcOutChanDirs is null) {
        return key;
    }
    return key + "^" + renderChanDirs(funcInChanDirs) + "/" + renderChanDirs(funcOutChanDirs);
}

private static string renderChanDirs(GoChanDir[]? dirs) {
    return dirs is null ? "" : string.Join(',', System.Array.ConvertAll(dirs, static d => ((byte)d).ToString()));
}

private static string descriptorDimsKeyCore(nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims) {
    // Normalized HERE as well as in synthType, and the distinction matters: the RULE has one
    // definition (normalizeChanDirChain) and is applied at both entry points, which is not the
    // per-site normalization the token-class lesson forbids. synthType must normalize what it
    // STORES, because Elem() and ChanDir() read the stored chain; this function is PUBLIC and is
    // called directly by reflect's canonType, so a caller holding a raw chain would otherwise
    // render a key that splits one Go type across two descriptors. Idempotent, and free for the
    // null chain every non-channel descriptor carries.
    chanDirChain = normalizeChanDirChain(chanDirChain);
    string key = arrayDims is null ? "" : string.Join(',', arrayDims);
    if (chanDirChain is { Length: > 0 }) {
        key += "@" + string.Join(',', System.Array.ConvertAll(chanDirChain, static d => ((byte)d).ToString()));
    }
    if (keyDims is not null) {
        key += "#" + string.Join(',', keyDims);
    }
    if (funcParamDims is null) {
        return key;
    }
    var builder = new System.Text.StringBuilder(key);
    foreach (nint[]? paramDims in funcParamDims) {
        builder.Append('|');
        if (paramDims is not null) {
            builder.Append(string.Join(',', paramDims));
        }
    }
    return builder.ToString();
}

// The single builder — synthType is its only caller, and it always has every cargo slot in hand.
// (The shorter private forwarders this replaced went dead when keyDims joined the chain.)
private static ж<Type> synthesizeDescriptor(System.Type st, nint[]? arrayDims, nint[]?[]? funcParamDims, GoChanDir[]? chanDirChain, nint[]? keyDims,
    GoChanDir[]? funcInChanDirs, GoChanDir[]? funcOutChanDirs, GoSigDims? funcSig) {
    ref var t = ref heap<Type>(out var Ꮡt);
    t.Kind_ = (Kind)((uint8)GoReflect.KindOf(st));
    // TFlagNamed — the descriptor bit that says "this is a DEFINED type", carried because three
    // separate readers consult it and a synthesized descriptor answered NO to all of them:
    // abi.Type.HasName(), internal/reflectlite's rtype.Name() (which gates on it and therefore
    // answered "" for EVERY type), and — the reason this had to land before Go's assignability
    // rule could — reflect/reflectlite's directlyAssignable, whose FIRST gate is
    // `T.HasName() && V.HasName()`. Go's rule admits two types with identical underlying types
    // only when at least one side is UNDEFINED; with the bit never set, that gate passed for
    // every pair and would have called two DISTINCT named types over one underlying type
    // assignable, which Go rejects.
    //
    // GoReflect.HasGoName is the managed reconstruction of the bit (it mirrors GoTypeName arm for
    // arm, so a type reports a name exactly when it has one), and it is the SAME gate reflect's
    // own hand-owned rtype.Name() already stood on — so the descriptor bit and the name a Type
    // reports cannot disagree. Populating it honors the r39d rule rather than bending it: this is
    // a field whose read CAN be honored, and leaving it zero was the untruth.
    //
    // The rest of TFlag stays zero, deliberately. TFlagUncommon would promise a uncommonType
    // sub-record behind the descriptor (there is none); TFlagExtraStar promises a name blob whose
    // first byte is a '*' to strip; TFlagRegularMemory/TFlagUnrolledBitmap describe a GC bitmap
    // layout the managed heap does not have. Each is a read this bridge cannot honor.
    //
    // That is also why the FIVE Uncommon() arms in type.cs (`Reinterpret<Type, structTypeUncommon>`
    // and `Reinterpret<Type, Uncommon_u…>`, one per kind) are left converted and never hand-owned: each
    // is a prefix downcast no synthesized descriptor can honor, and each sits behind Uncommon()'s
    // `TFlag & TFlagUncommon == 0` early return, which this bit being zero makes unconditional. They are
    // unreachable, not fixed; a census of prefix downcasts will list them (H7 row 57, 2026-10-15).
    if (GoReflect.HasGoName(st)) {
        t.TFlag |= (TFlag)TFlagNamed;
    }
    t.sysType = st;
    t.arrayDims = arrayDims;
    t.funcParamDims = funcParamDims;
    t.chanDirChain = chanDirChain;
    t.keyDims = keyDims;
    t.funcInChanDirs = funcInChanDirs;
    t.funcOutChanDirs = funcOutChanDirs;
    t.funcSig = funcSig;
    // Derivability is the question, not the sign: a Go size of 2^63 and up came back -1 from
    // the signed form and left Size_ UNSTAMPED on a type whose size was known exactly.
    if (GoReflect.TryGoSizeOf(st, arrayDims, out nuint size)) {
        t.Size_ = (uintptr)size;
        nint align = GoReflect.GoAlignOf(st);
        t.Align_ = (uint8)align;
        t.FieldAlign_ = (uint8)align;
    } else {
        // The Size_ FIELD of an unknown-size descriptor holds ^uintptr(0), never 0. Size() refuses by name, but
        // the converted runtime and internal/runtime read the field directly, and 0 is a SIZE a direct reader
        // would act on, as unique's zero-size arm did. No Go type has this size: it is past the address space,
        // where gc rejects a type, and Go's own overflow and allocation guards (math.MulUintptr, maxAlloc) reject
        // it loudly. No production path builds one today: the census found 0 production instantiations
        // with an unnamed array type argument.
        t.sizeUnknown = true;
        t.Size_ = ~(uintptr)0;
    }
    // PtrBytes is the pointer-bearing PREFIX of the type, and it is what Pointers() reports. Leaving
    // it unstamped made every synthesized descriptor answer "I hold no pointers", which is a claim
    // and not an absence: reflect's addTypeBits builds a frame's pointer bitmap from each parameter's
    // Kind() but returns immediately unless Pointers() is true, so funcLayout's stack bitmap came out
    // empty, and the frame type's own PtrBytes — which funcLayout derives FROM that bitmap — was then
    // zero, emptying the GC bitmap as well. Stamped only when KNOWN: GoPtrBytesOf reports -1 for the
    // same unknowable-array case GoSizeOf does, and a guess here would be worse than the honest zero,
    // because three sites read the VALUE and not merely its nil-ness (reflect/type.cs's ptrs
    // divisions and typeptrdata's field walk).
    nint ptrBytes = GoReflect.GoPtrBytesOf(st, arrayDims);
    if (ptrBytes >= 0) {
        t.PtrBytes = (uintptr)(nuint)ptrBytes;
    }
    // KindDirectIface — the descriptor bit that says "an interface holding this type stores the
    // value ITSELF in the data word", which is Go's isDirectIface rule: pointer-shaped types
    // (pointer, chan, map, func, unsafe.Pointer) and the one-element array / one-field struct that
    // reduces to one. synthType never stamped it, so every synthesized descriptor answered
    // IfaceIndir() == true unconditionally.
    //
    // MEASURED LATENT, not shipped-wrong (reflect, 2026-09-01): stamping it moves the reflect row
    // count by ZERO — no row fixed, none broken — and the reason is structural rather than lucky.
    // The widest reader, abi.cs:174's addRcvr, tests `IfaceIndir() || Pointers()`, and every type
    // this bit turns on is pointer-shaped, so PtrBytes != 0 already made that disjunction true;
    // the remaining readers (packEface, copyVal, Select, storeRcvr) are not reached with a
    // correctly-classified direct-iface type on this suite. The zero is a real measurement and not
    // a change that failed to compile: the positive control — stamping UNCONDITIONALLY — breaks
    // exactly one row (TestFuncLayout/uintptr.func(uintptr)), which is the misclassification of a
    // non-pointer-shaped type reaching funcLayout. So the readers are live; the honest
    // classification simply agrees with what they already concluded.
    //
    // GO 1.26 MOVED THE BIT (H6, 2026-10-15). It was bit 5 of the KIND byte (`KindDirectIface`), which
    // Kind() masked off with KindMask; Go 1.26 deletes KindMask, makes Kind() return Kind_ unmasked, and
    // reads directness from the TYPE FLAGS (`IsDirectIface`: `t.TFlag&TFlagDirectIface != 0`). Stamped
    // into Kind_ as before, every direct-iface descriptor would report its kind plus 32 (a pointer is not
    // Pointer, a map not Map) and read as indirect besides. `KindDirectIface` survives upstream only as
    // a breadcrumb for dlv; nothing may set it.
    if (GoReflect.GoIsDirectIface(st, arrayDims)) {
        t.TFlag |= TFlagDirectIface;
    }
    // Carry Go comparability on the descriptor: reflect.Type.Comparable and internal/reflectlite's
    // Comparable both report `Equal != nil`, and errors.Is gates its equality match on the latter — so a
    // comparable Go type (e.g. the *errorString behind a sentinel like csv.ErrFieldCount) must have a
    // non-nil Equal or errors.Is(err, sentinel) silently returns false. A synthetic descriptor carries no
    // addressable value memory, so this is a comparability signal, not a real bit-compare; the delegate
    // compares its pointer arguments as a safe, non-throwing fallback should any path invoke it directly.
    if (GoReflect.IsComparable(st)) {
        t.Equal = static (p, q) => AreEqual(p, q);
    }
    return Ꮡt;
}

private static readonly System.Collections.Concurrent.ConcurrentDictionary<(System.Type type, nint length), ж<Type>> s_oneDimDescriptors = new();

// golib's InterfaceHeaderBox reads an interface's Type word as an unsafe.Pointer to this descriptor, the one reflect hands
// out, so `(*eface)(unsafe.Pointer(&x)).rtype` is reflect.TypeOf(x)'s *rtype as in Go. golib is below this package, so the
// descriptor and the CLR type behind it are registered here, and golib runs this class's initialization on first use.
private static readonly bool s_interfaceHeadersRegistered = global::go.golib.InterfaceHeaders.Register(
    static value => TypeOf(value),
    static descriptor => (descriptor as ж<Type>)?.Value.sysType,
    static descriptor => descriptor is ж<Type> { Value: { sysType: { } st } t } && (t.TFlag & TFlagDirectIface) != 0
        ? GoReflect.ZeroValueOf(st, t.arrayDims, t.chanDirChain is [var dir, ..] ? dir : GoChanDir.Unstamped) : null);

// The words Go's compiler lays a descriptor out in, for a program that reads one through a struct of its own that repeats
// runtime's `_type` and `maptype` (golib's DescriptorViews). Three words that this package's own descriptors do not carry are made here: the
// hash of the type, which equal types share, and a map's hash function and a type's equal, which read the values at the
// pointers they are given. Where a map in generic code does not know the length of its array key, the sizes that depend on it are
// ^uintptr(0), as Size_ is (synthesizeDescriptor). A struct's fields, an interface's methods and a func's parameters are not laid out.
private static readonly bool s_descriptorWordsRegistered = registerDescriptorWords();

private static bool registerDescriptorWords() {
    global::go.golib.DescriptorViews.Register(static box => box is ж<Type> { IsNilPointer: false } Ꮡt && Ꮡt.Value.sysType is not null ? descriptorWords(Ꮡt) : null);
    return true;
}

private static global::go.golib.DescriptorWords descriptorWords(ж<Type> Ꮡt) {
    ref readonly var t = ref Ꮡt.Value;
    System.Type st = t.sysType!;
    uint32 hash = 2166136261;
    foreach (byte b in System.Text.Encoding.UTF8.GetBytes(GoReflect.GoTypeName(st))) {
        hash = (hash ^ b) * 16777619;
    }
    Func<unsafe_package.Pointer, unsafe_package.Pointer, bool>? equal = t.Equal is null ? null : (p, q) => global::go.golib.DescriptorViews.EqualAt(st, p, q);
    global::go.golib.DescriptorWords words = new global::go.golib.DescriptorWords()
        .Number(0, 8, (uint64)t.Size_).Number(8, 8, (uint64)t.PtrBytes).Number(16, 4, hash)
        .Number(20, 1, (uint8)t.TFlag).Number(21, 1, t.Align_).Number(22, 1, t.FieldAlign_).Number(23, 1, (uint8)t.Kind_)
        .Word(24, equal).Word(32, null).Number(40, 4, 0).Number(44, 4, 0);
    nint kind = GoReflect.KindOf(st);
    if (kind == GoReflect.Pointer || kind == GoReflect.Slice) {
        words.Word(48, Ꮡt.Elem());
    } else if (kind == GoReflect.Chan) {
        words.Word(48, Ꮡt.Elem()).Number(56, 8, (uint64)(nint)Ꮡt.ChanDir());
    } else if (kind == GoReflect.Array && !t.sizeUnknown) {
        ref readonly var array = ref Ꮡt.ArrayType().Value;
        words.Word(48, array.Elem).Word(56, array.Slice).Number(64, 8, (uint64)array.Len);
    } else if (kind == GoReflect.Map) {
        ref readonly var map = ref Ꮡt.MapType().Value;
        System.Type? key = map.Key == nil ? null : map.Key.Value.sysType;
        if (key is null) {
            return words;
        }
        Func<unsafe_package.Pointer, uintptr, uintptr> hasher = (p, seed) => (uintptr)global::go.golib.DescriptorViews.HashAt(key, p, (nuint)seed);
        words.Word(48, map.Key).Word(56, map.Elem).Word(64, map.Group).Word(72, hasher);
        nuint groupSize = (nuint)map.GroupSize;
        if (!slotLayout(map.Key, map.Elem, out nuint slotSize, out nuint elemOff, out _, out _)) {
            groupSize = slotSize = elemOff = ~(nuint)0;
        }
        (bool needKeyUpdate, bool hashMightPanic) = keyTraits(key);
        uint32 flags = (needKeyUpdate ? (uint32)MapNeedKeyUpdate : 0) | (hashMightPanic ? (uint32)MapHashMightPanic : 0) |
            (map.Key.Value.Size_ > (uintptr)(nuint)MapMaxKeyBytes ? (uint32)MapIndirectKey : 0) | (map.Elem.Value.Size_ > (uintptr)(nuint)MapMaxElemBytes ? (uint32)MapIndirectElem : 0);
        words.Number(80, 8, groupSize).Number(88, 8, slotSize).Number(96, 8, elemOff).Number(104, 4, flags);
    }
    return words;
}

// The compiler's needkeyupdate and hashMightPanic (cmd/compile/internal/reflectdata/reflect.go).
private static (bool needKeyUpdate, bool hashMightPanic) keyTraits(System.Type key) {
    nint kind = GoReflect.KindOf(key);
    if (kind == GoReflect.Interface) {
        return (true, true);
    }
    if (kind == GoReflect.Array) {
        return keyTraits(GoReflect.ElementType(key)!);
    }
    (bool needKeyUpdate, bool hashMightPanic) traits = (kind is >= GoReflect.Float32 and <= GoReflect.Complex128 || kind == GoReflect.String, false);
    if (kind == GoReflect.Struct) {
        foreach (GoReflect.GoFieldInfo field in GoReflect.GoFields(key)) {
            (bool needKeyUpdate, bool hashMightPanic) = keyTraits(field.GoType);
            traits = (traits.needKeyUpdate || needKeyUpdate, traits.hashMightPanic || hashMightPanic);
        }
    }
    return traits;
}

// TypeOf returns the abi.Type of some value. The descriptor stands for the value's GO dynamic
// type: an interface-carrier wrapper (IжAdapter / IInterfaceAdapter chain) unwraps to the *T box
// / original value it stands for (GoReflect.GoDynamicTypeOf, R10), so adapter-held and raw-box
// values of one Go type share one canonical descriptor. A live array value reveals its real
// dims, carried on the descriptor as non-identity cargo (increment 2) — and a live FUNC value
// reveals its parameters' dims the same way, off the [GoArrayDims] the converter stamped, which is
// the only route by which a `[32]byte` PARAMETER's length reaches reflect at all.
public static ж<Type> TypeOf(any a) {
    if (a == default!) {
        return default!;
    }
    System.Type dyn = GoReflect.GoDynamicTypeOf(a);
    if (a is go.golib.NamedTypeValue named) {
        a = named.Value; // its lengths and directions are read off the value
    }
    nint kind = GoReflect.KindOf(dyn);
    // A slice, array, channel or pointer whose element chain reaches a map with an unnamed array key carries that
    // key's lengths in its key slot, as the struct field of the type does off its record (P1-FIELD-ELEM-MAPKEY-DIMS):
    // read off the value (GoReflect.ElemChainKeyDims), and kept out of the one-dimension interning below, which
    // keys on the element dims alone.
    bool chainKey = kind is GoReflect.Slice or GoReflect.Array or GoReflect.Chan or GoReflect.Pointer && GoReflect.ElemChainReachesArrayKeyedMap(dyn);
    // A one-dimension array (its element carries no dims of its own: neither an array nor a pointer to
    // one) is the common case, and its descriptor depends on its type and length alone, so it is
    // interned on that pair: a hit measures nothing. The general route below allocates the dims array
    // and renders the intern key for every call, 64 B for a [6]byte (reflect's TestDeepEqualAllocs,
    // twice a DeepEqual). A [4]*[4]int is NOT one-dimension: its pointer hands [4] down, and interning
    // it on [4] alone printed it as [4]*[]int.
    if (kind == GoReflect.Array && !chainKey && a is IArray array && a is not ISlice && !GoReflect.ElementCarriesArrayDims(GoReflect.DescribedElementType(dyn))) {
        return s_oneDimDescriptors.GetOrAdd((dyn, array.Length), static key => synthType(key.type, [key.length], null, null, null, null, null));
    }
    // A POINTER carries its POINTEE's dims unshifted, which is the rule Elem() already applies when
    // it hands the cargo down — so `*[3]int` must be measured here or `Elem()` describes a
    // dimension-less array and reflect.New allocates a zero-length one. See PointeeArrayDims.
    nint[]? dims = kind == GoReflect.Array ? GoReflect.ArrayDimsOfValue(a)
                 : kind == GoReflect.Pointer ? GoReflect.PointeeArrayDims(a)
                 : kind == GoReflect.Slice ? GoReflect.SliceElemArrayDims(a)
                 : kind == GoReflect.Map ? GoReflect.MapElemArrayDims(a)
                 : null;
    // A slice's descriptor carries nothing but its element's dims, so one dimension interns on the same
    // pair ([][6]byte rendered the key on every TypeOf).
    if (kind == GoReflect.Slice && !chainKey && dims is [nint elemLength]) {
        return s_oneDimDescriptors.GetOrAdd((dyn, elemLength), static key => synthType(key.type, [key.length], null, null, null, null, null));
    }
    // A POINTER carries the key dims of the map it reaches, as it carries its pointee's array dims: Elem()
    // hands them down to the map descriptor. The element-chain walk reads a live chain (a pointer to a map, or
    // through a slice, array or channel to one); a typed nil minted with its key lengths (NilBoxOfKeyDims) has no
    // map to ask, so a pointer the walk leaves unanswered reads the carrier (PointeeMapKeyDims). On a live pointer
    // to a map both read the same map's record.
    nint[]? keyDims = kind == GoReflect.Map ? GoReflect.MapKeyArrayDims(a)
                    : chainKey ? GoReflect.ElemChainKeyDims(a) ?? (kind == GoReflect.Pointer ? GoReflect.PointeeMapKeyDims(a) : null)
                    : null;
    nint[]?[]? paramDims = kind == GoReflect.Func ? GoReflect.FuncParamDims(a) : null;
    // A CHANNEL value carries the direction of the type it was made with, and a POINTER carries its
    // pointee's unshifted — the same two positions the array dims occupy, for the same reason.
    // Increment D: the VALUE route reads the unified cargo off the channel (or the channel behind a
    // pointer): the direction CHAIN rather than the scalar head, and the element's array dims, which
    // a channel has no present element to measure and so can only carry.
    ChanCargo? chanCargo = kind == GoReflect.Chan ? GoReflect.ChanCargoOfValue(a)
                         : kind == GoReflect.Pointer ? GoReflect.PointeeChanCargo(a)
                         : null;
    dims ??= chanCargo?.ElemDims;
    // A FUNC value's per-position channel directions, read off its target method's [GoSigChanDir].
    (GoChanDir[]? inDirs, GoChanDir[]? outDirs) = kind == GoReflect.Func ? GoReflect.FuncChanDirs(a) : (null, null);
    // A FUNC value's func-typed parameters' signatures, read off its target method's [GoParamSigDims] or [GoSigDims].
    GoSigDims? funcSig = kind == GoReflect.Func ? GoReflect.FuncSigDims(a) : null;
    ж<Type> descriptor = synthType(dyn, dims, paramDims, chanCargo?.DirChain, keyDims, inDirs, outDirs, funcSig);
    return kind == GoReflect.Func && GoReflect.SaysItsChanDirs(a) ? Exactly(descriptor) : descriptor;
}

// ==== the descriptor SPECIALIZATIONS: StructType() / ArrayType() ====
//
// Go's `(*structType)(unsafe.Pointer(t))` is the prefix-downcast idiom: the linker really did
// allocate a structType and hand out a pointer to its embedded Type header, so casting back
// reaches the sub-record. There is nothing behind a ж<abi.Type> to downcast to — the box holds an
// abi.Type and only an abi.Type — and golib's Reinterpret correctly REFUSES to alias managed
// storage for a reference-bearing pair (it would fabricate object references), so the auto form
// fell back to the raw-address route and read the specialization's fields out of whatever memory
// follows the value slot. Measured: `Fields` came back with Length 8830452760576 over a fabricated
// StructField[] reference — an IndexOutOfRangeException on the FIRST iteration of
// unique.buildStructCloneSeq, and internal/reflectlite's NumField/Len read the same garbage.
//
// The specializations are therefore SYNTHESIZED from the descriptor's carried System.Type, exactly
// as the descriptor itself is, over the same golib layout machinery (GoReflect.GoFields /
// GoSizeOf / GoAlignOf) that stamps Size_/Align_ — so a field's Offset and the descriptor's Size_
// can never disagree. What is NOT knowable is not invented: a descriptor with no System.Type, or a
// struct holding a field whose Go size cannot be computed, answers Go's nil rather than a
// plausible-looking record (the r39d rule — a descriptor field whose read cannot be honored must
// not be populated to look truthful), and every Go caller already tests that nil.
//
// StructField.Name and StructType.PkgPath stay the ZERO ΔName on purpose. A ΔName is a pointer
// into the linker's name blob, and every reader of one (Name/IsExported/IsEmbedded/ReadVarint)
// walks it with `addChecked` raw-address arithmetic — the same route that produced the garbage
// above. Go's own ΔName.Name() answers "" for a nil Bytes, so the zero value is a state the
// format DEFINES, not a fabrication; a synthesized encoding would instead hand every reader an
// address whose arithmetic has never been exercised. reflect's own hand-owned rtype.Field is
// where a named field descriptor already comes from (over GoReflect.GoFields), and no converted
// caller of abi.StructType reads a field name: unique reads Typ and Offset, internal/reflectlite
// reads len(Fields).

internal static readonly System.Collections.Concurrent.ConcurrentDictionary<ж<Type>, ж<StructType>> s_structTypes = new();
internal static readonly System.Collections.Concurrent.ConcurrentDictionary<ж<Type>, ж<ArrayType>> s_arrayTypes = new();
internal static readonly System.Collections.Concurrent.ConcurrentDictionary<ж<Type>, ж<MapType>> s_mapTypes = new();

// TypeFor returns the abi.Type for a type parameter.
//
// Go 1.26 spells it `(*PtrType)(unsafe.Pointer(TypeOf((*T)(nil)))).Elem` (type.go:193): a prefix
// downcast from the pointer descriptor's Type header to the PtrType record around it, then that
// record's Elem field. A synthesized descriptor has no PtrType around it, so the converted
// `Reinterpret<Type, PtrType>().Value.Elem` panicked on EVERY reflect.TypeFor[T]() ("dereference of a
// managed pointer with no address"), H7 row 57. Elem() is this family's hand-owned answer for a
// pointer descriptor, so the body is Go's own minus the cast. `(ж<T>)nil` is golib's canonical TYPED
// nil (ж<T>.NilBox), not a C# null, so TypeOf sees a *T and answers its descriptor.
public static ж<Type> TypeFor<T>() {
    return TypeOf((ж<T>)nil).Elem();
}

// TypeFor with an ARRAY-DIMS companion: the length of an unnamed array type argument, which a type
// alone cannot carry here. C# spells every Go [N]E as the one array<E>, so TypeFor<array<E>>() has no
// length and refuses Size(), Len() and ArrayType() by name. The converter supplies a dims phantom
// (`ᴀ2`, `ᴀ2_3`) only for an unnamed array type argument, and golib's ᴀnone otherwise, which answers
// exactly what TypeFor<T>() answers. With dims the answer is the interned descriptor a live [N]E value
// of the same type answers (synthType interns on the dims values, never on the phantom type, so two
// assemblies' equal phantoms reach one box). Dims for a T that is not an array panic by name rather
// than intern a descriptor for a type that does not exist. See arrayDimsCompanion.go in the converter
// and docs/phase4/DESIGN-array-type-argument-length.md.
public static ж<Type> TypeFor<T, Tᴀ>() where Tᴀ : IGoArrayDims {
    if (Tᴀ.Dims.Length == 0) {
        return TypeFor<T>();
    }
    if (!typeof(T).IsGenericType || typeof(T).GetGenericTypeDefinition() != typeof(array<>)) {
        throw panic($"abi.TypeFor: array dims [{string.Join(",", Tᴀ.Dims)}] for {typeof(T)}, which is not an array");
    }
    return synthType(typeof(T), Tᴀ.Dims);
}

internal static readonly System.Collections.Concurrent.ConcurrentDictionary<ж<Type>, ж<InterfaceType>> s_interfaceTypes = new();

} partial class abiᴛType {

// InterfaceType returns t cast to a *InterfaceType, or nil if its tag does not match.
//
// The same prefix downcast as TypeFor's (`(*InterfaceType)(unsafe.Pointer(t))`), reached for EVERY
// interface descriptor: internal/reflectlite's rtype.NumMethod reads `len(tt.Methods)` through it, and
// the converted Reinterpret panicked at that read. Synthesized like StructType: the record's Type is
// the descriptor itself, and Methods holds one entry per method of the interface, counted over the
// SAME golib method-set machinery reflect's hand-owned rtype.NumMethod reads (GoReflect.GoMethodCount),
// so the two layers cannot disagree about an interface's size. Each entry's Name and Typ stay zero:
// they are offsets into a module's name and type sections, which a managed descriptor does not have,
// exactly as StructType leaves each field's Name zero. No converted caller reads them.
public static ж<InterfaceType> InterfaceType(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Interface || Ꮡt.Value.sysType is null) {
        return default!;
    }
    return s_interfaceTypes.GetOrAdd(Ꮡt, static box => new StandardBox<InterfaceType>(new InterfaceType(
        Type: box.Value,
        PkgPath: default!,
        Methods: new slice<Imethod>(new Imethod[(int)GoReflect.GoMethodCount(box.Value.sysType!)])
    )));
}

// StructType returns t cast to a *StructType, or nil if its tag does not match.
public static ж<StructType> StructType(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Struct || Ꮡt.Value.sysType is null) {
        return default!;
    }
    return s_structTypes.GetOrAdd(Ꮡt, static box => synthesizeStructType(box));
}

} partial class abi_package {

internal static ж<StructType> synthesizeStructType(ж<Type> Ꮡt) {
    System.Type st = Ꮡt.Value.sysType!;
    GoReflect.GoFieldInfo[] infos = GoReflect.GoFields(st);
    nint[]? offsets = GoReflect.GoFieldOffsets(st);

    // A struct holding a field whose Go size is unknowable has no truthful layout at all — one
    // unknown size makes every later offset a guess. Answer Go's nil rather than a plausible record.
    if (offsets is null) {
        return default!;
    }
    StructField[] fields = new StructField[infos.Length];

    for (int i = 0; i < infos.Length; i++) {
        GoReflect.GoFieldInfo info = infos[i];
        nint fieldKind = GoReflect.KindOf(info.Type);
        // An ARRAY field's dims are its own; a POINTER's and a MAP's are what their Elem() hands
        // down, carried on the same slot and stamped by the converter because no zero instance can
        // measure a nil pointee or an absent map entry.
        nint[]? dims = fieldKind == GoReflect.Array || fieldKind == GoReflect.Pointer || fieldKind == GoReflect.Map ? info.ArrayDims : null;
        // A map's KEY dims are its own; a pointer's, a slice's, an array's and a channel's are the key of the first map
        // their element chain reaches, which Elem() hands down until that map consumes them (the converter stamps them
        // because no zero instance holds such a map to measure).
        nint[]? fieldKeyDims = fieldKind == GoReflect.Map || fieldKind == GoReflect.Pointer || fieldKind == GoReflect.Slice ||
            fieldKind == GoReflect.Array || fieldKind == GoReflect.Chan ? info.KeyDims : null;
        // Increment D: a channel field's cargo carries its chain and its element dims; the scalar
        // direction is that chain's head and stays for every reader that asks for it.
        GoChanDir[]? fieldChain = fieldKind == GoReflect.Chan ? info.ChanCargo?.DirChain : null;
        if (fieldKind == GoReflect.Chan && dims is null) {
            dims = info.ChanCargo?.ElemDims;
        }
        // The DESCRIPTOR CARRIER, when the converter stamped one: this field's Go type is a
        // DEFINED type over a named interface, which the emission erased to a `using` alias, so
        // info.Type is the bare `object`/target interface and carries no Go name. Substituting the
        // carrier changes only what the DESCRIPTOR reports — the field's storage, offset and Kind
        // are untouched (a carrier is an interface, exactly as the erased type is), and the offsets
        // this loop pairs with come from GoFieldOffsets over the real managed type either way.
        System.Type fieldDescriptorType = info.DescriptorSelf ?? info.GoType;
        fields[i] = new StructField(
            Name: default!,
            Typ: synthType(fieldDescriptorType, dims, null, fieldChain, fieldKeyDims),
            Offset: (uintptr)(nuint)offsets[i]
        );
    }

    return new StandardBox<StructType>(new StructType(
        Type: Ꮡt.Value,
        PkgPath: default!,
        Fields: new slice<StructField>(fields)
    ));
}

} partial class abiᴛType {

// ArrayType returns t cast to a *ArrayType, or nil if its tag does not match.
//
// An array descriptor whose length is unknown refuses by name. Its nil would read as "not an array", Go's own
// tag-mismatch answer, for a descriptor whose tag IS Array.
public static ж<ArrayType> ArrayType(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Array || Ꮡt.Value.sysType is null) {
        return default!;
    }
    ж<ArrayType> arrayType = s_arrayTypes.GetOrAdd(Ꮡt, static box => synthesizeArrayType(box));
    if (arrayType == nil) {
        throw global::go.golib.RuntimeErrorPanic.UnknownGoSize("the length", Ꮡt.Value.sysType, Ꮡt.Value.arrayDims);
    }
    return arrayType;
}

// Size returns the size of data with type t.
//
// Hand-owned for one arm: a descriptor whose Go size could not be derived (sizeUnknown) refuses by name. Its
// unstamped Size_ is 0, and 0 is a SIZE. unique.Make reads it as the zero-size type and returns the shared zerobase
// handle for every value, so two different [2]string pairs compared equal. Every other descriptor answers Size_.
[GoRecv] public static uintptr Size(this ref Type t) {
    if (t.sizeUnknown) {
        throw global::go.golib.RuntimeErrorPanic.UnknownGoSize("the size", t.sysType, t.arrayDims);
    }
    return t.Size_;
}

} partial class abi_package {

// ==== the FUNC specialization — the same operation, and the same answer ==========================
//
// FuncType is the third member of the prefix-downcast family StructType and ArrayType above already
// answer, and it failed the same way: the auto body tag-checks correctly (`Kind() != Func → nil`,
// Go's own "or nil if its tag does not match") and then reaches
// `Reinterpret<Type, ΔFuncType>`, which golib rightly refuses — ΔFuncType is larger than Type and
// carries managed references, so aliasing the header's storage as the wider record would fabricate
// references. The refusal is correct; what it PRODUCES is a nil one frame up, where reflect's
// funcLayout renames it `funcLayout of non-func type` for a type that is perfectly good.
//
// Measured consumer: reflect's TestFuncLayout, whose export_test reaches funcLayout through exactly
// that downcast. 10 comparison rows on this host.
//
// InSlice/OutSlice had to come with it, and they are the reason fixing the accessor alone is not
// enough. Go stores a func's parameter and result descriptors in the memory IMMEDIATELY AFTER the
// FuncType record — the auto bodies walk there by pointer arithmetic (`unsafe.Sizeof(*t)`, plus 16
// when TFlagUncommon is set) and build a span of `*Type` over it. That layout is the linker's, and
// the managed model has no equivalent; worse, the span's element type is `ж<Type>`, a MANAGED
// reference, so reading it over a fabricated address is the same class of type-safety break the
// descriptor downcast itself was refused for.
//
// Both are synthesized instead, from the descriptor's carried System.Type over GoReflect.TryFuncShape
// — the SAME projection reflect's own hand-owned rtype.NumIn/In/NumOut/Out use one layer up
// (value_impl.cs), so the descriptor layer and the reflect layer cannot disagree about a func's
// shape. That is the property the Elem/Key hand-owns above were written for, applied to funcs.
internal static readonly System.Collections.Concurrent.ConcurrentDictionary<ж<Type>, ж<FuncType>> s_funcTypes = new();

} partial class abiᴛType {

// FuncType returns t cast to a *FuncType, or nil if its tag does not match.
public static ж<FuncType> FuncType(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Func || Ꮡt.Value.sysType is null) {
        return default!;
    }
    return s_funcTypes.GetOrAdd(Ꮡt, static box => synthesizeFuncType(box));
}

} partial class abi_package {

internal static ж<FuncType> synthesizeFuncType(ж<Type> Ꮡt) {
    if (!GoReflect.TryDescribedFuncShape(Ꮡt.Value.sysType!, out System.Type[]? ins, out System.Type[]? outs, out bool isVariadic)) {
        return default!;
    }

    // Go packs the variadic flag into OutCount's top bit (abi/type.go: "top bit is set if last input
    // parameter is ..."), and NumOut masks it back off. Carrying the bit rather than a separate
    // field is what lets IsVariadic/NumOut stay the auto conversions they already are.
    uint16 outCount = (uint16)outs.Length;

    if (isVariadic) {
        outCount |= 1 << 15;
    }
    return new StandardBox<FuncType>(new FuncType(
        Type: Ꮡt.Value,
        InCount: (uint16)ins.Length,
        OutCount: outCount
    ));
}

// The parameter descriptors, derived rather than walked. Per-parameter array dims come from the
// descriptor's own funcParamDims cargo, which exists for exactly this: an array parameter's LENGTH
// is not recoverable from `array<T>` alone.
internal static slice<ж<Type>> synthesizeFuncSide(ж<FuncType> Ꮡt, bool wantIns) {
    if (Ꮡt == nil) {
        return default!;
    }
    System.Type? st = Ꮡt.Value.Type.sysType;

    if (st is null || !GoReflect.TryDescribedFuncShape(st, out System.Type[]? ins, out System.Type[]? outs, out _)) {
        return default!;
    }
    System.Type[] side = wantIns ? ins : outs;

    if (side.Length == 0) {
        return default!;
    }
    nint[]?[]? dims = Ꮡt.Value.Type.funcParamDims;
    GoSigDims? sig = Ꮡt.Value.Type.funcSig;
    var descriptors = new ж<Type>[side.Length];

    for (int i = 0; i < side.Length; i++) {
        // funcParamDims indexes the INPUTS. A result's dims ride the signature cargo, which carries them for a NESTED
        // func type (a func-typed parameter's own results); a declared func's own results are not carried yet.
        nint[]? paramDims = wantIns ? (dims is not null && i < dims.Length ? dims[i] : null) : GoSigDims.OutDimsOf(sig, i);
        GoChanDir dir = funcChanDirAt(wantIns ? Ꮡt.Value.Type.funcInChanDirs : Ꮡt.Value.Type.funcOutChanDirs, i);
        descriptors[i] = funcPositionType(side[i], paramDims, dir, wantIns ? GoSigDims.InSigOf(sig, i) : GoSigDims.OutSigOf(sig, i));
    }
    return new slice<ж<Type>>(descriptors);
}

// The descriptor of one func position: an array's dims, a channel's direction, or -- for a func-typed position whose
// signature the cargo carries -- that func type's own parameter dims and signature, handed down whole.
public static ж<Type> funcPositionType(System.Type st, nint[]? dims, GoChanDir dir, GoSigDims? nested) {
    return nested is null ? synthType(st, dims, null, dir) : synthType(st, null, nested.Ins, null, null, null, null, nested);
}

} partial class abiᴛFuncType {

public static slice<ж<Type>> InSlice(this ж<FuncType> Ꮡt) {
    return synthesizeFuncSide(Ꮡt, wantIns: true);
}

public static slice<ж<Type>> OutSlice(this ж<FuncType> Ꮡt) {
    return synthesizeFuncSide(Ꮡt, wantIns: false);
}

} partial class abiᴛType {

// ==== the descriptor ACCESSORS that reach an element or a key: Elem() / Key() ====
//
// The SAME prefix-downcast idiom as the specializations above, one level in: Go's Elem() casts the
// Type header to the SliceType/ArrayType/ChanType/MapType/PtrType the linker really allocated
// behind it and reads that record's Elem field, and Key() does it for a MapType. So both inherited
// exactly the defect documented above — Reinterpret rightly refuses to alias managed storage for a
// reference-bearing pair — and answered nil for every slice, array, chan, map and pointer
// descriptor in the corpus.
//
// Nil is NOT a state Go's callers test for here, which is what made it fatal rather than merely
// wrong: reflect's haveIdenticalType recurses straight into nameFor(t), which reads the
// descriptor's carried System.Type and nil-dereferences. That is the whole of
// ConvertibleTo/AssignableTo for any operand that is not a scalar — measured as database/sql's
// TestConversions and TestUserDefinedBytes, and it gates every such recursion corpus-wide.
//
// Synthesized from the carried System.Type over the SAME golib element/key resolution that
// reflect's own hand-owned rtype.Elem / rtype.Key use one layer up, so the descriptor layer and
// the reflect layer cannot disagree about what an element type is. Nothing that is not knowable is
// invented (the r39d rule): a descriptor with no System.Type, or a managed type with no element,
// answers Go's nil — which is exactly what Go's own Elem() answers for a kind that has none.
public static ж<Type> Elem(this ж<Type> Ꮡt) {
    if (Ꮡt == nil) {
        return default!;
    }
    var kind = Ꮡt.Value.Kind();
    // Go's own switch: the five kinds that carry an element type, and nil for everything else.
    if (kind != Array && kind != Chan && kind != Map && kind != Pointer && kind != Slice) {
        return default!;
    }
    System.Type? elem = GoReflect.DescribedElementType(Ꮡt.Value.sysType);
    if (elem is null) {
        return default!;
    }
    // An ARRAY descriptor's dims read [outer]…[inner], so its element takes the TAIL; a POINTER's
    // and a MAP's dims are the pointee's / the element's already and pass through UNSHIFTED, neither
    // having a length of its own. The same rule rtype.Elem applies to the same cargo one layer up.
    nint[]? dims = Ꮡt.Value.arrayDims;
    // Every ELEMENT-CARGO kind hands its dims down UNSHIFTED (pointer, map, slice, channel: none has a
    // length of its own); only an ARRAY consumes its head. This is the predicate reflect's own Elem()
    // already applies; this site named pointer and map alone, so a slice's or a channel's element
    // dims were shifted off here and lost, invisible until D put dims on a channel.
    nint[]? elemDims = GoReflect.KindCarriesElementCargo((int)kind) ? dims : dims is { Length: > 1 } ? dims[1..] : null;
    // A POINTER's channel-direction cargo is its POINTEE's, so it descends here and nowhere else —
    // this is the hop `new(chan<- string)` takes to reach `Elem().String()`. A CHANNEL's own
    // direction describes the channel, never its element, so it stops. The map KEY dims descend the
    // same one hop, for the same reason: `*map[[2]string]V` holds its pointee's whole type.
    GoChanDir[]? chain = Ꮡt.Value.chanDirChain;
    GoChanDir[]? elemChanDirChain = kind == Pointer ? chain
                                  : kind == Chan && chain is { Length: > 1 } ? chain[1..]
                                  : null;
    // The key dims descend every hop that is not a map's own: a pointer, and a slice, array or channel, whose
    // key cargo can only be the key of the map its element chain reaches (a defined `type SM []map[[2]int]bool`
    // is stamped [2], reflect.SliceOf carries its element's). A MAP consumes them as its own key's.
    nint[]? elemKeyDims = kind == Pointer || kind == Slice || kind == Array || kind == Chan ? Ꮡt.Value.keyDims : null;
    ж<Type> part = synthType(elem, elemDims, null, elemChanDirChain, elemKeyDims);
    return Ꮡt.Value.exact ? Exactly(part) : part;
}

// ChanDir returns the direction of t if t is a channel type, otherwise InvalidDir.
//
// The FOURTH accessor of the same downcast family — `(*chanType)(unsafe.Pointer(t))` reaching the
// record's Dir field — and the one that had no synthesis for longest, because the direction is not
// merely unpopulated: it is not IN the managed type at all. A Go channel type emits as golib's
// `channel<T>` whatever its direction, so `<-chan int`, `chan<- int` and `chan int` are ONE managed
// type and no descriptor built from the TYPE alone can tell them apart.
//
// So the direction is carried as descriptor CARGO the way an array's length is (2026-08-20), from
// whichever source knew it: a live channel VALUE, whose direction the converter seeds at the make
// site; the value behind a POINTER, which is the `new(chan<- string)` position; and a struct
// FIELD's initializer-borne zero. Each is a position no other reaches, exactly as with the dims —
// and the reason a NIL channel must be able to carry a direction at all is that two of the three
// have nothing but a zero value to read.
//
// Unstamped cargo still answers BothDir, and that is not a fallback but the same honest answer this
// accessor gave before the cargo existed: a channel nothing narrowed IS bidirectional.
//
// AMENDED 2026-09-01 — the narrowing exclusion below stood on "no measured consumer asks", and
// that premise DIED: reflect's own suite measured four (TestAll #12, TestTypes #20-22, TestChanOf,
// TestChanOfDir), so the coordinator ruled the narrowing CARRIED and the construction-shaped
// positions (a directional var's zero, a nil cast) joined the converter's stamp set — see
// chanDirectionCargo.go for the amended site list. What the exclusion still covers is only the
// LIVE-COPY narrowing (`var s chan<- int = ch`), which remains a plain struct copy with no
// construction to hook and no measured consumer yet. The original sentence is kept beneath so the
// next reader sees why the rule stood and how it fell rather than meeting a hole:
//   (pre-amendment) What is deliberately NOT carried is a NARROWING conversion — `var s chan<- int
//   = ch` still describes the bidirectional type, because the narrowing has no emission position
//   to stamp and no measured consumer asks (the r39d rule, and the same boundary the func-param
//   dims draw at results).
//
// The read this replaced was the worst kind of wrong: NON-DETERMINISTIC, reinterpreting the
// descriptor onto the linker's chanType record and reading `.Dir` out of the memory after the value
// slot, so reflect.MakeChan's `ChanDir() != BothDir` guard and haveIdenticalUnderlyingType's chan
// arm each answered differently run to run.
public static ChanDir ChanDir(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Chan) {
        return InvalidDir;
    }
    GoChanDir[]? chain = Ꮡt.Value.chanDirChain;
    GoChanDir carried = chain is { Length: > 0 } ? chain[0] : GoChanDir.Unstamped;
    return carried == GoChanDir.Unstamped ? BothDir : (ChanDir)(nint)(byte)carried;
}

// Key returns the key type for t if t is a map, otherwise nil.
//
// The key's own array dims ride the descriptor's keyDims cargo, which is what makes
// `map[[2]string]V`'s key a `[2]string` rather than a dimension-less one: `map<array<@string>, V>`
// is ONE managed type for every key length, so the datum reaches here from the converter's stamp on
// the declaring FIELD — the position a decode target reads, where the map itself is still nil and a
// live entry could reveal nothing. Unstamped answers Go's dimension-less array, unchanged.
// MapType returns t cast to a *MapType, or nil if its tag does not match. (Go 1.26 retired the swissmap
// experiment and its `mapType` alias for SwissMapType: the record is now `MapType`, whose C# name is
// `ΔMapType` beside this method, with the same fields.) HAND-OWNED because the auto body is
// `Ꮡt.Reinterpret<Type, ΔMapType>()` -- Go's `(*MapType)(unsafe.Pointer(t))` taken literally -- and a SYNTHESIZED descriptor has no native
// storage to reinterpret. Measured (internal/sync's TestHashTrieMapTruncHash, 2026-09-20): the
// reinterpret fell through golib's aliasing gate -- which requires `SizeOf<TDst> <= SizeOf<T>`, and
// a MapType is WIDER than the Type it embeds -- and the address fallback minted a NativeBox over an
// ORDER TOKEN, so the first field read panicked in ж.NativeBox.get_Value with "dereference of a
// managed pointer with no address (*SwissMapType ...)", the 1.24 spelling. That refusal is CORRECT: materializing a
// reference-bearing struct out of token bytes would fabricate managed references. So the fix belongs
// here, at the producer -- a synthetic descriptor answers its kind view through a real PROJECTION,
// never through a reinterpretation. Same shape, cache discipline and nil rule as StructType and
// ArrayType above; the projection is interned per descriptor box so a caller that takes MapType
// twice gets ONE identity, which is what Go's pointer cast gives and what equality on it expects.
//
// The gate also excludes a descriptor with no managed type behind it: `sysType is null` leaves
// nothing to read a key or element type from, and a projection over unknowns would be the plausible
// record this file refuses everywhere else.
//
// ⚠ WHAT THE PROJECTION HONORS, AND WHAT IT DOES NOT. Key and Elem are REAL -- they come from the
// same hand-owned accessors reflect already reads, so a caller walking the map's types gets Go's
// answer. HASHER IS A FUNCTION OF THE SEED ALONE, which is the honest maximum here and not a
// shortcut: Go's Hasher means "the key's bytes are AT this address", and the one caller of an
// installed hook in this corpus (unique's map has a hash of its own, canonmap_impl.cs) invokes it with a NIL pointer and discards the key
// (internal/sync/hashtriemap.cs:234, over noAddress at :554) because a managed address names no
// value. That file's own taxonomy classes an address-IGNORING hook as the honorable kind (:132) and
// states at :136-139 that every honorable hook here is a function of the seed alone -- so honoring
// one and forcing total collision are the same act, which is precisely the contract
// TestHashTrieMapBadHash already proves the map satisfies (34/34 with `return 0`). What :134 refuses
// is a hook that DEREFERENCES the address; this is not one.
//
// Group and GroupSize are Go's layout, DERIVED and not invented: the compiler lays a slot group out as
// struct { ctrl uint64; slots [8]struct { key; elem } } (cmd/compile reflectdata/map_swiss.go, and
// reflect.groupAndSlotOf, which builds the same struct through StructOf), a key or elem wider than
// 128 bytes is held by pointer, and a struct that ends in a zero-size field grows a pad byte. That
// is a pure function of the key and elem descriptors' stamped size, alignment and pointer prefix, so
// synthesizeGroup computes it from them and answers no group at all where either size is not
// stamped (an array whose dimensions the descriptor does not carry): an unknown layout is nil, not
// a guess. runtime's TestGroupSizeZero reads it, and reflect's twin passes on the same numbers.
// SlotSize, ElemOff and Flags stay ZERO, deliberately and for the same reason the descriptor's own
// TFlag bits do: they describe where a slot's fields sit in the swiss-table memory, and no
// consumer here reads that memory, so a value would only be read as a real offset. The four
// predicates that sit on Flags (NeedKeyUpdate, HashMightPanic, IndirectKey, IndirectElem)
// therefore answer false, the same honest zero -- including IndirectKey/IndirectElem, which the
// group's layout above already applied to its slot size.
public static ж<MapType> MapType(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Map || Ꮡt.Value.sysType is null) {
        return default!;
    }
    return s_mapTypes.GetOrAdd(Ꮡt, static box => synthesizeMapType(box));
}

} partial class abi_package {

// The raw spelling of the same downcast -- `(*abi.MapType)(unsafe.Pointer(abi.TypeOf(m)))` (`*SwissMapType` at 1.24), which
// internal/runtime/maps' newTestMapType writes -- reaches golib's Reinterpret, not MapType. Register
// the projection there so both spellings answer the ONE cached box (Go's pointer identity), and a
// descriptor of any other kind answers nil and keeps the reinterpret it had.
[System.Runtime.CompilerServices.ModuleInitializer]
internal static void registerMapTypeProjection() {
    PrefixProjection<Type, MapType>.Project = static box => box.MapType();

    // The same, where the cast starts at the address of the descriptor's first field, `&t.Size_`.
    PrefixProjection<MapType>.OfContainer = static container => container is ж<Type> box ? box.MapType() : null;
}

internal static ж<MapType> synthesizeMapType(ж<Type> Ꮡt) {
    var key = Ꮡt.Key();
    var elem = Ꮡt.Elem();
    var group = synthesizeGroup(key, elem);
    return new StandardBox<MapType>(new MapType(
        Type: Ꮡt.Value,
        Key: key,
        Elem: elem,
        Group: group,
        Hasher: static (_, seed) => seed,
        GroupSize: group == nil ? 0 : group.Value.Size_,
        SlotSize: 0,
        ElemOff: 0,
        Flags: 0
    ));
}

// synthesizeGroup derives the slot group's descriptor (see MapType for the rule and for what it does
// not answer). A field's size, alignment and pointer prefix come off its stamped descriptor, and a
// field wider than its swiss limit is replaced by a pointer exactly as the compiler does.
private static ж<Type> synthesizeGroup(ж<Type> Ꮡkey, ж<Type> Ꮡelem) {
    if (!slotLayout(Ꮡkey, Ꮡelem, out nuint slotSize, out _, out nuint slotAlign, out nuint slotPtrBytes)) {
        return default!;
    }
    // group = struct { ctrl uint64; slots [MapGroupSlots]slot }
    nuint slots = (nuint)MapGroupSlots;
    nuint slotsSize = slots * slotSize;
    nuint groupAlign = slotAlign > 8 ? slotAlign : 8;
    ref var t = ref heap<Type>(out var Ꮡt);
    t.Kind_ = Struct;
    t.Size_ = (uintptr)structSize(8 + slotsSize, slotsSize == 0, groupAlign);
    t.PtrBytes = slotPtrBytes > 0 ? (uintptr)(8 + (slots - 1) * slotSize + slotPtrBytes) : 0;
    t.Align_ = (uint8)groupAlign;
    t.FieldAlign_ = (uint8)groupAlign;
    return Ꮡt;
}

// slotLayout lays out slot = struct { key; elem }, false where a size is not stamped.
private static bool slotLayout(ж<Type> Ꮡkey, ж<Type> Ꮡelem, out nuint slotSize, out nuint elemOff, out nuint slotAlign, out nuint slotPtrBytes) {
    slotSize = elemOff = slotAlign = slotPtrBytes = 0;
    if (!groupField(Ꮡkey, (nuint)MapMaxKeyBytes, out nuint keySize, out nuint keyAlign, out nuint keyPtrBytes) ||
        !groupField(Ꮡelem, (nuint)MapMaxElemBytes, out nuint elemSize, out nuint elemAlign, out nuint elemPtrBytes)) {
        return false;
    }
    elemOff = alignUp(keySize, elemAlign);
    slotAlign = keyAlign > elemAlign ? keyAlign : elemAlign;
    slotSize = structSize(elemOff + elemSize, elemSize == 0, slotAlign);
    slotPtrBytes = elemPtrBytes > 0 ? elemOff + elemPtrBytes : keyPtrBytes;
    return true;
}

// groupField reads one key or elem's layout, false where its size is not stamped (a descriptor with no
// derivable Go size leaves Size_ zero, which cannot be told from a real zero-size type without asking).
private static bool groupField(ж<Type> Ꮡf, nuint maxBytes, out nuint size, out nuint align, out nuint ptrBytes) {
    size = align = ptrBytes = 0;
    if (Ꮡf == nil || Ꮡf.Value.sysType is null || !GoReflect.TryGoSizeOf(Ꮡf.Value.sysType, Ꮡf.Value.arrayDims, out size)) {
        return false;
    }
    if (size > maxBytes) {
        // Held by pointer: one word, all of it a pointer.
        size = align = ptrBytes = 8;
        return true;
    }
    align = Ꮡf.Value.Align_ == 0 ? (nuint)1 : (nuint)Ꮡf.Value.Align_;
    ptrBytes = (nuint)Ꮡf.Value.PtrBytes;
    return true;
}

private static nuint alignUp(nuint n, nuint align) => (n + align - 1) / align * align;

// structSize is Go's struct size rule: a struct with a nonzero size that ends in a zero-size field
// grows one pad byte (so a pointer to that field stays inside the object), then rounds up to its alignment.
private static nuint structSize(nuint end, bool endsInZeroSizeField, nuint align) {
    if (end > 0 && endsInZeroSizeField) {
        end++;
    }
    return alignUp(end, align);
}

} partial class abiᴛType {

public static ж<Type> Key(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Map) {
        return default!;
    }
    System.Type? key = GoReflect.DescribedKeyType(Ꮡt.Value.sysType);
    return key is null ? default! : Ꮡt.Value.exact ? Exactly(synthType(key, Ꮡt.Value.keyDims)) : synthType(key, Ꮡt.Value.keyDims);
}

// Len returns the length of t if t is an array type, otherwise 0 — the descriptor's carried dims,
// which is exactly what reflect's own rtype.Len reads one layer up.
//
// The third accessor of the same recursion, and the one whose downcast failed WORST: Elem()/Key()
// answered a clean nil, but Len() read a uintptr out of the memory following the descriptor's value
// slot, so two array descriptors read two DIFFERENT pieces of garbage and haveIdenticalUnderlyingType
// reported [3]byte and [3]byte as different types. A length the descriptor does not know is still
// answered as Go's 0 — array dims are non-identity cargo (the recorded §5 limitation), so two
// dimension-less array descriptors compare equal rather than randomly unequal.
//
// An array descriptor that carries no length REFUSES by name instead (UnknownGoSize). Its 0 read as a real empty
// array, which is a plausible answer and a wrong one for every [N]T a type argument named.
public static nint Len(this ж<Type> Ꮡt) {
    if (Ꮡt == nil || Ꮡt.Value.Kind() != Array) {
        return 0;
    }
    if (Ꮡt.Value.arrayDims is { Length: > 0 } dims) {
        return dims[0];
    }
    if (Ꮡt.Value.sysType is { } st && GoReflect.DefinedArrayDims(st) is { Length: > 0 } declared) {
        return declared[0];
    }
    throw global::go.golib.RuntimeErrorPanic.UnknownGoSize("the length", Ꮡt.Value.sysType, null);
}

} partial class abi_package {

internal static ж<ArrayType> synthesizeArrayType(ж<Type> Ꮡt) {
    System.Type at = Ꮡt.Value.sysType!;
    System.Type? elem = GoReflect.DescribedElementType(at);
    nint[]? dims = Ꮡt.Value.arrayDims;

    // array<T> carries its element type but not its LENGTH — a descriptor built without dims
    // cannot answer Len, and guessing 0 would read as a real empty array.
    if (elem is null || dims is not { Length: > 0 }) {
        return default!;
    }
    nint[]? elemDims = dims.Length > 1 ? dims[1..] : null;

    return new StandardBox<ArrayType>(new ArrayType(
        Type: Ꮡt.Value,
        Elem: synthType(elem, elemDims),
        // AOT-CONSTRUCT: type-only -- P5's linux-x64 Native AOT probe (2026-12-09) passed ArrayType.Slice over a value-type struct nothing else instantiates
        Slice: synthType(typeof(slice<>).MakeGenericType(elem)),
        Len: (uintptr)(nuint)dims[0]
    ));
}

// Whether this descriptor stands for a STACK FRAME LAYOUT rather than for a Go type — the
// System.Type-less kind the descriptor contract admits as first-class
// (DESIGN-descriptor-contract.md §3, amended 2026-08-31).
//
// reflect.funcLayout MINTS such a descriptor: Go's own source sets Align_, Size_ and PtrBytes and
// nothing else, deliberately, because "the returned type exists only for GC". A frame is not a Go
// type, so there is no System.Type for the box to carry and no synthType path that could stamp one
// — the descriptor is outside the "carries a System.Type plus side cargo" premise, not an edge of it.
//
// The test is on the KIND, never on the absence of a System.Type. That distinction is the whole
// point: a descriptor that BYPASSED synthType still names a real Go type and so still reports a
// real Kind, and must keep tripping canonType's assert; only a descriptor naming NO Go kind at all
// is admitted here. Go's Kind_ is left zero by the mint and Kind() returns it (unmasked since Go 1.26), so Invalid
// is exactly "this descriptor names no Go kind". It also fails CLOSED: were a future Go release to
// start stamping a kind on the frame type, this predicate would stop recognizing it and the assert
// would fire — a loud stop, not a silent admission.
//
// Deliberately NOT a new field on Type. ReinterpretAliasesStorage keys its alias decision on
// Unsafe.SizeOf<T>(), so widening abi.Type would move that gate for every pair involving it —
// a corpus-wide blast radius for a marker, when Go's own encoding already carries the fact.
// The kind is the SOLE discriminator here on purpose: adding "and it has no System.Type" would
// make this a conjunction containing the absence test, and a reader could then reasonably carry
// the absence half forward as the operative one. Callers establish the absence; this answers only
// "does this descriptor name a Go kind at all".
//
// A plain static FUNCTION, not an extension method: Go has no such method, and an extension method
// on ж<Type> is read as one — it sat in *abi.Type's run-time method set, and was promoted from
// there into every type that embeds abi.Type across a package (reflect's and runtime's rtype).
public static bool IsFrameLayoutDescriptor(ж<Type> Ꮡt) {
    return Ꮡt != nil && Ꮡt.Value.Kind() == Invalid;
}

} // end abi_package
