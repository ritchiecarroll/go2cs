// NativeStructMarshal.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;
using static go.GoReflect;

namespace go;

/// <summary>
/// Carries a Go struct that has no native image across a raw system call: encoded into a Go-layout
/// native buffer before the call, decoded back into its box after it.
/// </summary>
/// <remarks>
/// <para>
/// A Go struct holding a fixed array (<c>Termios</c>'s <c>Cc [19]uint8</c>) holds a managed
/// <c>array&lt;T&gt;</c> in go2cs, so its box has no pinnable storage and <c>ж&lt;T&gt; → uintptr</c>
/// answers the box's ORDER TOKEN rather than an address (ж.cs, the reference-bearing arm). The kernel
/// refuses the token, which is non-canonical by construction, with EFAULT. That is safe but wrong: it
/// is why go-isatty's <c>ioctl(TCGETS)</c> answered "not a terminal" and fatih/color printed no colors
/// on Linux. The standard library answers the same class with a hand-owned blittable mirror per
/// wrapper (fstat, fstatat, Uname), but a package converted with <c>-recurse</c> (golang.org/x/sys)
/// never gets one.
/// </para>
/// <para>
/// So the linux keystone (internal/runtime/syscall's Syscall6) asks this class whenever an argument
/// carries the token tag. The token is resolved through the provenance registry, and the box's Go
/// type decides:
/// </para>
/// <list type="bullet">
///   <item><description>
///     scalars, fixed arrays of scalars and nested structs of the same: ENCODED at Go's own field
///     offsets (<see cref="GoFieldOffsets"/>, the layout reflect reports) into a zeroed native buffer
///     of Go's size, the call runs on the buffer's address, and the buffer is DECODED back into the
///     box, success or failure, because the kernel may write a partial result. The Go types of
///     golang.org/x/sys ARE the kernel's (ztypes files are generated from its C headers), so Go's
///     layout is the kernel's layout.
///   </description></item>
///   <item><description>
///     a POINTER field (<c>Msghdr</c>'s Name, Iov and Control, <c>Iovec</c>'s Base): carried by the DEEP
///     form, which follows it: a pointee with an address of its own crosses as that address, and any other
///     as a copy that is decoded back (<see cref="CallDeep{TState,TResult}"/> states the rules).
///   </description></item>
///   <item><description>
///     a string, slice, map, channel, func, interface or non-nil unsafe.Pointer anywhere inside:
///     REFUSED BY NAME with a panic. Such a field's value is a managed reference with no native
///     meaning, and no encoding can give it one (an identity problem, not a layout one). So is a pointer
///     field under a call whose kernel side keeps the pointer (<see cref="retainsItsArgument"/>).
///   </description></item>
///   <item><description>
///     anything this class cannot prove (an embedded or wrapper-projected field, an array whose
///     length the type does not carry, a leaf whose managed size is not Go's): left alone, so the
///     kernel answers EFAULT exactly as it did before this class existed.
///   </description></item>
/// </list>
/// <para>
/// A token that does not RESOLVE, because its box was collected before the call or the number is a
/// token plus an offset, is also left alone and reads EFAULT. That is the retired keystone tether's
/// lesson (docs/phase4/DESIGN-syscall-pinning.md §7): a resolve can miss, so a miss must degrade to the
/// old answer, never to a write into memory the call does not own.
/// </para>
/// <para>
/// The collision question, measured (G, 2026-09-26): the keystone saw 16,882,986 arguments across
/// 2,813,823 calls in 109 linux test processes and not one carried the tag, while a token planted in
/// each process was seen 109 times of 109. Only code outside the standard library reaches this path.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static unsafe partial class NativeStructMarshal
{
    /// <summary>The raw call the keystone runs once the arguments are final.</summary>
    public delegate (uintptr r1, uintptr r2, uintptr errno) Syscall6Invoker(uintptr num, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6);

    /// <summary>
    /// Whether any argument carries the managed-pointer-token tag. The keystone's fast path: six bit
    /// tests, and nothing else, for every call that passes none.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static bool AnyToken(uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6)
    {
        return ManagedPointerTokens.IsTaggedToken((nuint)a1) || ManagedPointerTokens.IsTaggedToken((nuint)a2) ||
               ManagedPointerTokens.IsTaggedToken((nuint)a3) || ManagedPointerTokens.IsTaggedToken((nuint)a4) ||
               ManagedPointerTokens.IsTaggedToken((nuint)a5) || ManagedPointerTokens.IsTaggedToken((nuint)a6);
    }

    /// <summary>
    /// Runs <paramref name="invoke"/> with every token argument that resolves to a marshallable box
    /// replaced by the address of a Go-layout native copy, and decodes each copy back afterwards.
    /// </summary>
    public static (uintptr r1, uintptr r2, uintptr errno) Call(uintptr num, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6, Syscall6Invoker invoke)
    {
        Span<nuint> args = [(nuint)a1, (nuint)a2, (nuint)a3, (nuint)a4, (nuint)a5, (nuint)a6];

        try
        {
            object? holds = golib.FieldPlaces.HoldArguments(args);

            (uintptr, uintptr, uintptr) result = carriesPointerFields(args) && !retainsItsArgument((nuint)num)
                ? callDeep(args, keepUnprovable: true, (num, invoke), &invokeSyscall6)
                : marshalCall(args, nilPointersAsZero: false, (num, invoke), &invokeSyscall6);

            GC.KeepAlive(holds);
            return result;
        }
        catch
        {
            // The converted syscall.Syscall enters the system call before this and leaves it after, with no finally.
            GoNativeCall.Refused();
            throw;
        }
    }

    private static (uintptr, uintptr, uintptr) invokeSyscall6((uintptr num, Syscall6Invoker invoke) state, ReadOnlySpan<nuint> a) =>
        state.invoke(state.num, a[0], a[1], a[2], a[3], a[4], a[5]);

    // Whether an argument points to a struct with pointer fields that the deep form can carry (sendmsg's Msghdr,
    // readv's Iovec run, sendmmsg's run of both). Every other call keeps the flat form.
    private static bool carriesPointerFields(ReadOnlySpan<nuint> args)
    {
        foreach (nuint number in args)
        {
            if (ManagedPointerTokens.IsTaggedToken(number) && ManagedPointerTokens.Resolve(number) is { } box &&
                PointeeTypeOfValue(Crossing(box)) is { } type &&
                shapeOf(type, nilPointersAsZero: false).PointerField is not null && HasDeepImage(type))
            {
                return true;
            }
        }

        return false;
    }

    // The deep form frees its copies when the call returns, so a call whose kernel side KEEPS the pointer cannot use
    // it. On Linux that is set_robust_list, whose list head the kernel reads when the thread exits. The other calls that
    // work after they return (io_submit, vmsplice, a zero-copy send) keep the BUFFERS, which cross as their own pinned
    // addresses, and not the structs that name them.
    private static bool retainsItsArgument(nuint number) =>
        number == (RuntimeInformation.ProcessArchitecture is Architecture.X64 ? 273u : 99u);

    /// <summary>
    /// The darwin libc funnel's form (<see cref="GoLibcCall.Call"/>): the same marshal over up to
    /// <see cref="GoLibcCall.MaxArgs"/> arguments, under the NIL-POINTER policy rather than the linux
    /// keystone's panic.
    /// </summary>
    /// <remarks>
    /// Every darwin syscall reaches libc through one funnel (syscall/darwin/syscall_darwin_impl.cs
    /// <c>call</c>), so a pointer to a reference-bearing Go struct -- Stat_t, Statfs_t, Timeval, Rusage,
    /// RawSockaddrAny and their kin -- reached libc as an order token and answered EFAULT (and, before
    /// field views tokenized, as the raw unpinned address of an auto-laid-out struct). COORD ruling
    /// 2026-09-27, option (b): a POINTER or unsafe.Pointer field that is NIL encodes as 0, which is what
    /// libc reads for a nil pointer; a NON-nil one, or any string, slice, map, channel, func or interface
    /// field, leaves the token in place so libc answers EFAULT, exactly as before -- never the linux
    /// panic, which would turn kevent's and sendmsg's errno into a crash. Pointer words are not decoded
    /// back: a nil stays nil. A pointer to an ELEMENT of a slice or array of such records carries the run from
    /// that element to the end of its backing, every element under the same policy, as the windows deep form
    /// does: getfsstat writes bufsize/sizeof(Statfs_t) records through &amp;buf[0], and kevent reads nchanges and
    /// writes nevents Kevent_t through its two lists; one record's copy let libc write past it (darwin's
    /// TestGetfsstat host kill, BOARD 2026-10-26). Two follow-ups are named here, each its own later sizing:
    /// Msghdr/Iovec as hand-own mirrors (their pointers are never nil in use), and Kevent_t.Udata, which
    /// the kernel never dereferences and returns verbatim, so a token there may round-trip the way Go's
    /// opaque pointer does.
    /// </remarks>
    internal static nuint CallLibc(nint fn, ReadOnlySpan<nuint> args, GoLibcErrnoRule rule, nint errnoReader, out nuint errno)
    {
        Span<nuint> copy = stackalloc nuint[args.Length];
        args.CopyTo(copy);
        object? holds = golib.FieldPlaces.HoldArguments(copy);

        (nuint r, nuint e) result = marshalCall(copy, nilPointersAsZero: true, (fn, rule, errnoReader), &invokeLibc);
        GC.KeepAlive(holds);
        errno = result.e;
        return result.r;
    }

    private static (nuint, nuint) invokeLibc((nint fn, GoLibcErrnoRule rule, nint errnoReader) state, ReadOnlySpan<nuint> a)
    {
        nuint r = GoLibcCall.CallUnmarshalled(state.fn, a, state.rule, state.errnoReader, out nuint errno);
        return (r, errno);
    }

    /// <summary>
    /// <see cref="CallLibc"/>'s form for <see cref="GoLibcCall.CallFiveAndDouble"/>: the same marshal and
    /// nil-pointer policy over the five integer arguments, with the double carried beside them untouched.
    /// </summary>
    internal static nuint CallLibcWithDouble(nint fn, ReadOnlySpan<nuint> args, double f1)
    {
        Span<nuint> copy = stackalloc nuint[args.Length];
        args.CopyTo(copy);
        object? holds = golib.FieldPlaces.HoldArguments(copy);

        nuint result = marshalCall(copy, nilPointersAsZero: true, (fn, f1), &invokeWithDouble);
        GC.KeepAlive(holds);
        return result;
    }

    private static nuint invokeWithDouble((nint fn, double f1) state, ReadOnlySpan<nuint> a) =>
        GoLibcCall.CallFiveAndDoubleUnmarshalled(state.fn, a, state.f1);

    /// <summary>Whether any of <paramref name="args"/> carries the managed-pointer-token tag.</summary>
    internal static bool AnyToken(ReadOnlySpan<nuint> args)
    {
        foreach (nuint arg in args)
        {
            if (ManagedPointerTokens.IsTaggedToken(arg))
                return true;
        }

        return false;
    }

    /// <summary>
    /// Runs <paramref name="invoke"/> with every token argument that resolves to a marshallable box
    /// replaced by the address of a Go-layout native copy, and decodes each record the callee changed back afterwards.
    /// </summary>
    private static TResult marshalCall<TState, TResult>(Span<nuint> args, bool nilPointersAsZero, TState state, delegate*<TState, ReadOnlySpan<nuint>, TResult> invoke)
    {
        if (args.Length > MaxArguments)
            throw new ArgumentException($"go2cs: a marshalled call with {args.Length} arguments; the scratch holds {MaxArguments}", nameof(args));

        Span<nuint> original = stackalloc nuint[args.Length];
        args.CopyTo(original);
        Span<nint> buffers = stackalloc nint[args.Length];

        // Per-call scratch on the stack, not the heap: a raw `new T[n]` here would allocate on every
        // marshalled call and is exactly the raw backing form the NoUncountedBackingAllocations guard names.
        ArgumentBoxes boxes = default;
        ArgumentTypes types = default;

        // An ELEMENT pointer's run (see marshalRun): the backing array in `runs`, the run's first index and length.
        ArgumentBoxes runs = default;
        Span<int> runStarts = stackalloc int[args.Length];
        Span<int> runCounts = stackalloc int[args.Length];

        buffers.Clear();

        try
        {
            for (int i = 0; i < args.Length; i++)
            {
                nuint number = args[i];

                if (!ManagedPointerTokens.IsTaggedToken(number))
                    continue;

                // The same token in two arguments is one box and must be one buffer, or the second
                // decode would overwrite the first's result with a stale copy.
                int earlier = sameTokenBefore(original, i);

                if (earlier >= 0)
                {
                    if (buffers[earlier] != 0)
                        args[i] = (nuint)buffers[earlier];

                    continue;
                }

                // A MISS (collected box, token arithmetic) keeps the token, and the kernel's EFAULT.
                if (ManagedPointerTokens.Resolve(number) is not { } named || FirstElement(named) is not { } box || PointeeTypeOfValue(box) is not { } type)
                    continue;

                Shape shape = shapeOf(type, nilPointersAsZero);

                if (shape.PointerField is not null)
                {
                    // Under the nil-pointer policy a reference field with no word image leaves the token.
                    if (nilPointersAsZero)
                        continue;

                    throw panic($"syscall: argument {i + 1} points to a Go {type.Name} whose field " +
                                $"{shape.PointerField} holds a managed reference (a pointer, string, slice, " +
                                "map, channel, func or interface) with no native meaning, so it cannot be " +
                                "handed to the kernel. Hand-own this wrapper against a blittable mirror.");
                }

                if (!shape.Marshallable)
                    continue;

                // A pointer to an ELEMENT of a slice or array of such records gives the callee the run from that
                // element to the end of the backing, as in Go: getfsstat writes bufsize/sizeof records through
                // &buf[0], kevent reads and writes nevents. One record's copy there let libc write past it.
                if (box is IElementRun { RunBacking: { } backing } run && backing.GetType().GetElementType() == type)
                {
                    if (aliasIntoEarlierRun(runs, runStarts, runCounts, buffers, i, backing, (int)run.RunIndex, shape.Size) is { } inRun)
                    {
                        args[i] = inRun;
                        continue;
                    }

                    // Another element of a backing an earlier argument already carries, outside its run: the token
                    // stays (EFAULT), never a second independent copy of the same storage.
                    if (runOf(runs, i, backing) >= 0)
                        continue;

                    int start = (int)run.RunIndex;
                    int count = backing.Length - start;

                    if (count <= 0 || shape.HasPointerWords && !runPointerWordsAreNil(backing, start, count, type))
                        continue;

                    nuint runSize = shape.Size * (nuint)count;
                    nint runBuffer = (nint)NativeMemory.AlignedAlloc(2 * runSize, 16);
                    buffers[i] = runBuffer;
                    NativeMemory.Clear((void*)runBuffer, runSize);

                    for (int k = 0; k < count; k++)
                        encode(backing.GetValue(start + k)!, type, (byte*)runBuffer + (nuint)k * shape.Size);

                    snapshot((byte*)runBuffer, runSize);
                    runs[i] = backing;
                    runStarts[i] = start;
                    runCounts[i] = count;
                    types[i] = type;
                    args[i] = (nuint)runBuffer;
                    continue;
                }

                object value = ReadPointerSlot(box)!;

                // A pointer word crosses only as nil (0); a non-nil one keeps the token, and EFAULT.
                if (shape.HasPointerWords && !pointerWordsAreNil(value, type))
                    continue;

                nint buffer = (nint)NativeMemory.AlignedAlloc(2 * shape.Size, 16);
                buffers[i] = buffer;
                NativeMemory.Clear((void*)buffer, shape.Size);

                encode(value, type, (byte*)buffer);
                snapshot((byte*)buffer, shape.Size);

                boxes[i] = box;
                types[i] = type;
                args[i] = (nuint)buffer;
            }

            TResult result = invoke(state, args);

            for (int i = 0; i < args.Length; i++)
            {
                // A run comes back element by element, success or failure, as one record's copy does. A record the
                // callee left alone is not written back: a run reaches the end of its backing, which is more than the
                // callee was told of, and another goroutine can be writing there while the call blocks (a slice of
                // RawSockaddrAny with an element for each reader).
                if (runs[i] is Array backing)
                {
                    nuint stride = shapeOf(types[i]!, nilPointersAsZero).Size;
                    byte* given = (byte*)buffers[i] + stride * (nuint)runCounts[i];

                    for (int k = 0; k < runCounts[i]; k++)
                    {
                        nuint offset = (nuint)k * stride;

                        if (!changed((byte*)buffers[i] + offset, given + offset, stride))
                            continue;

                        object element = backing.GetValue(runStarts[i] + k)!;
                        decode(element, types[i]!, (byte*)buffers[i] + offset);
                        backing.SetValue(element, runStarts[i] + k);
                    }

                    continue;
                }

                if (boxes[i] is not { } box)
                    continue;

                nuint size = shapeOf(types[i]!, nilPointersAsZero).Size;

                if (!changed((byte*)buffers[i], (byte*)buffers[i] + size, size))
                    continue;

                object value = ReadPointerSlot(box)!;
                decode(value, types[i]!, (byte*)buffers[i]);
                WritePointerSlot(box, value);
            }

            return result;
        }
        finally
        {
            for (int i = 0; i < buffers.Length; i++)
            {
                if (buffers[i] != 0)
                    NativeMemory.AlignedFree((void*)buffers[i]);
            }
        }
    }

    // Keeps the bytes the callee is given in the second half of the allocation at `buffer`, so that the decode can tell
    // what the callee changed.
    private static void snapshot(byte* buffer, nuint size) => Buffer.MemoryCopy(buffer, buffer + size, size, size);

    // The earlier argument whose run is over this backing, or -1.
    private static int runOf(ArgumentBoxes runs, int before, Array backing)
    {
        for (int j = 0; j < before; j++)
        {
            if (ReferenceEquals(runs[j], backing))
                return j;
        }

        return -1;
    }

    // An element inside an earlier argument's run is that run's native element: one copy, so the decode cannot
    // overwrite one argument's result with another's stale copy.
    private static nuint? aliasIntoEarlierRun(ArgumentBoxes runs, ReadOnlySpan<int> starts, ReadOnlySpan<int> counts, ReadOnlySpan<nint> buffers, int before, Array backing, int index, nuint stride)
    {
        int j = runOf(runs, before, backing);

        if (j < 0 || index < starts[j] || index >= starts[j] + counts[j])
            return null;

        return (nuint)buffers[j] + (nuint)(index - starts[j]) * stride;
    }

    // The nil-pointer policy over a run: every element's pointer words must be nil, or none of it crosses.
    private static bool runPointerWordsAreNil(Array backing, int start, int count, Type type)
    {
        for (int k = 0; k < count; k++)
        {
            if (!pointerWordsAreNil(backing.GetValue(start + k)!, type))
                return false;
        }

        return true;
    }

    private static int sameTokenBefore(ReadOnlySpan<nuint> original, int index)
    {
        for (int i = 0; i < index; i++)
        {
            if (original[i] == original[index])
                return i;
        }

        return -1;
    }

    // ---- the shape: can this Go struct be encoded, and if not, why not ----

    /// <summary>
    /// A struct type's verdict: marshallable (with its Go size, and whether it carries pointer words that
    /// cross only as nil), pointer-bearing (naming the field), or neither.
    /// </summary>
    private sealed record Shape(bool Marshallable, nuint Size, string? PointerField, bool HasPointerWords = false);

    private static readonly Shape Unsupported = new(false, 0, null);

    private static readonly ConcurrentDictionary<Type, Shape> s_shapes = new();
    private static readonly ConcurrentDictionary<Type, Shape> s_nilPointerShapes = new();

    private static Shape shapeOf(Type type, bool nilPointersAsZero) => nilPointersAsZero ?
        s_nilPointerShapes.GetOrAdd(type, static t => classify(t, 0, nilPointersAsZero: true)) :
        s_shapes.GetOrAdd(type, static t => classify(t, 0, nilPointersAsZero: false));

    /// <summary>
    /// The native buffer size a token argument of Go struct type <paramref name="type"/> would get, or
    /// null when the type is refused or left alone. Exposed for the guard's test.
    /// </summary>
    internal static nuint? MarshalledSizeOf(Type type, bool nilPointersAsZero = false) =>
        shapeOf(type, nilPointersAsZero) is { Marshallable: true, Size: var size } ? size : null;

    // The widest caller is a darwin system call by number: the number and GoLibcCall.MaxArgs arguments. The linux
    // keystone passes six.
    private const int MaxArguments = GoLibcCall.MaxArgs + 1;

    // A value type cannot contain itself (CS0523), so nesting depth is bounded by the declared types;
    // the cap only turns a misclassification into "unsupported" rather than a stack overflow.
    private const int MaxDepth = 32;

    // nestedArrays admits an array of arrays of leaves ([4][256]uint32) for a VALUE decode (DecodeValue) only. A system
    // call's argument keeps the one-level rule: its encode is not written for nesting, and widening what crosses into
    // the kernel is not this admission's business.
    private static Shape classify(Type type, int depth, bool nilPointersAsZero, bool nestedArrays = false, bool cgoWords = false)
    {
        if (depth > MaxDepth || KindOf(type) != GoReflect.Struct || !TryGoSizeOf(type, null, out nuint size) || GoFieldOffsets(type) is not { } offsets)
            return Unsupported;

        if (DefinedStructField(type) is { } valueField)
            return classify(valueField.FieldType, depth + 1, nilPointersAsZero, nestedArrays, cgoWords);

        GoFieldInfo[] fields = GoFields(type);

        // A LAST field of size zero (x/sys's `[0]uint8` flexible-array tails, InotifyEvent's Name) takes a
        // trailing byte in Go, so that a pointer to it cannot point past the struct: Go's sizeof is then
        // beyond that field's offset (InotifyEvent: offset 16, size 20). A layout that reports the size
        // AT the offset has omitted the byte, and a buffer of that size would let the kernel write past
        // its end, which is heap corruption, not EFAULT. Refused whatever the layout pass does, so this
        // holds before and after GoReflect's own trailing-byte fix.
        if (fields.Length > 0 && lastFieldIsZeroSize(fields[^1]) && size <= (nuint)offsets[^1])
            return Unsupported;

        bool hasPointerWords = false;

        foreach (GoFieldInfo field in fields)
        {
            // Only a plain field is read and written through its one FieldInfo; an embed's box hop is a path this
            // class does not follow.
            if (field.Path.Length != 1 || field.BoxHop[0])
                return Unsupported;

            int kind = KindOf(field.Type);

            if (isReferenceKind(kind))
            {
                // Under the nil-pointer policy a pointer or unsafe.Pointer is one machine word that crosses
                // as 0 when nil (checked per call); every other reference kind still has no image.
                if (nilPointersAsZero && kind is GoReflect.Pointer or GoReflect.UnsafePointer)
                {
                    hasPointerWords = true;
                    continue;
                }

                // Under the cgo word rule (DecodeCgoValue) a pointer or unsafe.Pointer field of a C struct the
                // converter marked is one word, read as the field's accessor reads it. A pointer field of any other
                // struct, nested in a marked one or not, still has no image.
                if (cgoWords && kind is GoReflect.Pointer or GoReflect.UnsafePointer && IsCgoStruct(type))
                {
                    hasPointerWords = true;
                    continue;
                }

                return new Shape(false, 0, field.Name);
            }

            switch (kind)
            {
                case GoReflect.Struct:
                    Shape nested = classify(field.Type, depth + 1, nilPointersAsZero, nestedArrays, cgoWords);

                    if (nested.PointerField is not null)
                        return new Shape(false, 0, field.Name + "." + nested.PointerField);

                    if (!nested.Marshallable)
                        return Unsupported;

                    hasPointerWords |= nested.HasPointerWords;
                    break;
                case GoReflect.Array:
                    int levels = nestedArrays && field.ArrayDims is { Length: > 1 } all ? all.Length : 1;
                    Type? element = arrayLeaf(field.Type, levels);

                    if (element is null || isReferenceKind(KindOf(element)))
                        return element is null ? Unsupported : new Shape(false, 0, field.Name + "[]");

                    if (field.ArrayDims?.Length != levels || Leaf.Of(element) is null || field.IsInlineArray && Leaf.Of(field.Type) is null)
                        return Unsupported;

                    break;
                default:
                    if (Leaf.Of(field.Type) is null)
                        return Unsupported;

                    break;
            }
        }

        return new Shape(true, size, null, hasPointerWords);
    }

    // Whether every pointer word the nil-pointer policy admitted is nil in this value, nested structs
    // included: a Go nil pointer is a C# null or a nil-constructed box (INilPointer).
    private static bool pointerWordsAreNil(object structValue, Type type)
    {
        foreach (GoFieldInfo field in GoFields(type))
        {
            switch (KindOf(field.Type))
            {
                case GoReflect.Pointer:
                case GoReflect.UnsafePointer:
                    if (!IsNilGoValue(field.Read(structValue)))
                        return false;

                    break;
                case GoReflect.Struct:
                    if (!pointerWordsAreNil(field.Read(structValue)!, field.Type))
                        return false;

                    break;
            }
        }

        return true;
    }

    // The element an array type reaches through `levels` array levels ([4][256]uint32 through 2 is uint32), or null when
    // a level is not an array.
    private static Type? arrayLeaf(Type arrayType, int levels)
    {
        Type? element = ElementType(arrayType);

        for (int level = 1; level < levels && element is not null; level++)
            element = KindOf(element) == GoReflect.Array ? ElementType(element) : null;

        return element;
    }

    private static bool lastFieldIsZeroSize(GoFieldInfo field) =>
        TryGoSizeOf(field.Type, KindOf(field.Type) == GoReflect.Array ? field.ArrayDims : null, out nuint size) && size == 0;

    // Per-call scratch for marshalCall(), held on the stack: MaxArguments slots.
    [InlineArray(MaxArguments)]
    private struct ArgumentBoxes
    {
        private object? m_element;
    }

    [InlineArray(MaxArguments)]
    private struct ArgumentTypes
    {
        private Type? m_element;
    }

    private static bool isReferenceKind(int kind) =>
        kind is GoReflect.Pointer or GoReflect.UnsafePointer or GoReflect.String or GoReflect.Slice or GoReflect.Map or GoReflect.Chan or GoReflect.Func or GoReflect.Interface;

    // ---- encode / decode, walking Go's own field order and offsets ----

    // A field's value for an encode. A Go array held inline (go.arrays) is not readable through reflect's door, which
    // refuses it by name; here its boxed copy is one block of bytes (Leaf.Of).
    private static object? readField(GoFieldInfo field, object structValue) =>
        field.IsInlineArray ? field.Path[0].GetValue(structValue) : field.Read(structValue);

    private static void encode(object structValue, Type type, byte* destination)
    {
        if (DefinedStructField(type) is { } valueField)
        {
            encode(valueField.GetValue(structValue)!, valueField.FieldType, destination);
            return;
        }

        GoFieldInfo[] fields = GoFields(type);
        nint[] offsets = GoFieldOffsets(type)!;

        for (int i = 0; i < fields.Length; i++)
        {
            GoFieldInfo field = fields[i];
            byte* at = destination + offsets[i];
            object? value = readField(field, structValue);

            switch (KindOf(field.Type))
            {
                case GoReflect.Struct:
                    encode(value!, field.Type, at);
                    break;
                case GoReflect.Pointer:
                case GoReflect.UnsafePointer:
                    // Nil by the per-call check: the zeroed buffer already holds its 0.
                    break;
                case GoReflect.Array when field.IsInlineArray:
                    Leaf.Of(field.Type)!.Write(value!, at);
                    break;
                case GoReflect.Array:
                    Leaf element = Leaf.Of(ElementType(field.Type)!)!;
                    IArray array = (IArray)value!;

                    for (nint index = 0; index < array.Length; index++)
                        element.Write(array[index]!, at + index * element.Size);

                    break;
                default:
                    Leaf.Of(field.Type)!.Write(value!, at);
                    break;
            }
        }
    }

    private static readonly ConcurrentDictionary<Type, Shape> s_valueShapes = new();

    /// <summary>
    /// The Go struct value of type <paramref name="type"/> whose bytes are at <paramref name="source"/>, decoded at Go's
    /// own field offsets into a fresh managed value: Go's <c>*p</c> read as a value through a native box
    /// (<see cref="ж{T}.GoValue"/>; B2, COORD ruling 2026-11-15).
    /// </summary>
    /// <remarks>
    /// <para>
    /// The admission is the system call's (scalars, arrays of scalars, nested structs of the same, at Go's offsets) with
    /// one widening, arrays of arrays, since a value decode allocates its arrays fresh at the field's dims. A struct
    /// outside it is refused by name: a field holding any other reference (a pointer, string, slice, map, channel, func,
    /// interface or unsafe.Pointer) has no image in memory, which is P5's B2 and not this decode, and a layout this class
    /// cannot prove is not guessed at.
    /// </para>
    /// <para>
    /// Every array is ALLOCATED rather than decoded into the zero value's: a copy shares nothing with the memory it was
    /// read from, and with any earlier copy.
    /// </para>
    /// </remarks>
    /// <summary>
    /// The Go size of an IMAGE of a struct value of <paramref name="type"/>: its fields at Go's own offsets, which
    /// <see cref="EncodeValue"/> writes and <see cref="DecodeValue"/> reads back. Null when either way cannot carry the
    /// type: a field holding a Go pointer or another managed reference with no image in memory, or a layout this class
    /// cannot prove. The cgo struct image door (GoCgoImages) admits only a type both ways carry, at one size.
    /// </summary>
    internal static nuint? ImageSizeOf(Type type)
    {
        Shape encode = shapeOf(type, nilPointersAsZero: false);
        Shape decode = s_valueShapes.GetOrAdd(type, static t => classify(t, 0, nilPointersAsZero: false, nestedArrays: true));

        return encode.Marshallable && decode.Marshallable && encode.Size == decode.Size && encode.PointerField is null ? encode.Size : null;
    }

    /// <summary>
    /// Writes a struct value at Go's own offsets into <paramref name="destination"/>, which holds at least
    /// <see cref="ImageSizeOf"/> bytes, zeroed. Padding is not written.
    /// </summary>
    internal static void EncodeValue(object value, Type type, byte* destination) => encode(value, type, destination);

    internal static object DecodeValue(Type type, byte* source)
    {
        // A C struct the converter marked reads its own pointer words by the accessor's rule (DecodeCgoValue, below), so
        // a box over C memory (NativeBox.ReadGoValue) and the struct window's element decode answer alike. Every other
        // struct keeps the rule that follows.
        if (IsCgoStruct(type))
            return DecodeCgoValue(type, source);

        Shape shape = s_valueShapes.GetOrAdd(type, static t => classify(t, 0, nilPointersAsZero: false, nestedArrays: true));

        if (!shape.Marshallable)
        {
            throw RuntimeErrorPanic.ValueDecodeRefused(type, shape.PointerField is { } field
                ? $"field {field} is a managed reference, and memory holds no image of one"
                : "its fields cannot be decoded at Go's offsets (an embedded field, an array whose length the type does not carry, or a leaf whose managed size is not Go's)");
        }

        object value = ZeroValueOf(type)!;
        decode(value, type, source, fresh: true);
        return value;
    }

    // ---- door B's value decode of a C struct (docs/phase4/DESIGN-array-pointer-doors.md 23.8, items 2 and 5) ----
    //
    // A struct cmd/cgo declared for a C struct with a pointer field carries GoCgoStructAttribute (the converter's
    // cgoStructMarker, on the -cgo route only). Its pointer words have an image in memory: the address they hold. So a
    // value decode of such a struct reads each of its own pointer and unsafe.Pointer fields by the field accessor's rule
    // (CgoPointerWords.DecodeWord): 0 is nil, a word that names Go memory is refused by name, and any other word is C
    // memory. A field read through the element's box (cgoPointerField, LoadWord) and the field of the element read by
    // value then answer alike. Keyed on the marker: an unmarked struct with a pointer field, read by value over foreign
    // bytes, is refused as before (P3's finding 5), and so is a pointer field of an unmarked struct nested in a marked one.

    /// <summary>Whether <paramref name="type"/> is a C struct the converter marked (<see cref="GoCgoStructAttribute"/>).</summary>
    internal static bool IsCgoStruct(Type type) => s_cgoStructs.GetOrAdd(type, static t => t.IsDefined(typeof(GoCgoStructAttribute), inherit: false));

    private static readonly ConcurrentDictionary<Type, bool> s_cgoStructs = new();

    private static readonly ConcurrentDictionary<Type, Shape> s_cgoValueShapes = new();

    private static Shape cgoValueShapeOf(Type type) =>
        s_cgoValueShapes.GetOrAdd(type, static t => classify(t, 0, nilPointersAsZero: false, nestedArrays: true, cgoWords: true));

    /// <summary>
    /// Null when a value of <paramref name="type"/> can be decoded out of memory under the cgo word rule; else the reason
    /// it cannot, for a refusal by name.
    /// </summary>
    internal static string? CgoValueDecodeRefusal(Type type)
    {
        if (!IsCgoStruct(type))
            return "it is not a C struct that holds a pointer word (GoCgoStructAttribute)";

        Shape shape = cgoValueShapeOf(type);

        if (shape.Marshallable)
            return null;

        return shape.PointerField is { } field
            ? $"field {field} is a managed reference with no image in memory"
            : "its fields cannot be decoded at Go's offsets";
    }

    /// <summary>
    /// A fresh value of the C struct <paramref name="type"/> decoded from <paramref name="source"/> at Go's offsets, its
    /// pointer words read by the accessor's rule. A word that names Go memory, and a field with no image, are refused by
    /// name.
    /// </summary>
    internal static object DecodeCgoValue(Type type, byte* source)
    {
        if (CgoValueDecodeRefusal(type) is { } reason)
            throw RuntimeErrorPanic.ValueDecodeRefused(type, reason);

        object value = ZeroValueOf(type)!;
        decode(value, type, source, fresh: true, cgoWords: true);
        return value;
    }

    // Decodes INTO the boxed struct value in place: a scalar through its FieldInfo, an array element
    // through the array's own storage (which the value shares with the box), a nested struct into its
    // own boxed copy that is then set back. FRESH (a value decode) allocates each array at the field's dims and sets it,
    // so the result shares no storage with the value it started from.
    private static void decode(object structValue, Type type, byte* source, bool fresh = false, bool cgoWords = false)
    {
        if (DefinedStructField(type) is { } valueField)
        {
            object defined = valueField.GetValue(structValue)!;
            decode(defined, valueField.FieldType, source, fresh, cgoWords);
            valueField.SetValue(structValue, defined);
            return;
        }

        GoFieldInfo[] fields = GoFields(type);
        nint[] offsets = GoFieldOffsets(type)!;

        for (int i = 0; i < fields.Length; i++)
        {
            GoFieldInfo field = fields[i];
            byte* at = source + offsets[i];
            FieldInfo member = field.Path[0];

            switch (KindOf(field.Type))
            {
                case GoReflect.Struct:
                    object nested = member.GetValue(structValue)!;
                    decode(nested, field.Type, at, fresh, cgoWords);
                    member.SetValue(structValue, nested);
                    break;
                case GoReflect.Pointer:
                case GoReflect.UnsafePointer:
                    // Under the cgo word rule a marked struct's word is read as its accessor reads it (classify admitted
                    // no other). Otherwise a pointer word has no managed image to decode into: the nil the call carried
                    // stays.
                    if (cgoWords && IsCgoStruct(type) && CgoPointerWords.DecodeWord(field.Type, at, GoPointerWords.NamesGoMemory((nuint)source)) is { } word)
                        member.SetValue(structValue, word);

                    break;
                case GoReflect.Array when field.IsAlignmentCarrier:
                    break;
                case GoReflect.Array when field.IsInlineArray:
                    member.SetValue(structValue, Leaf.Of(field.Type)!.Read(at));
                    break;
                case GoReflect.Array:
                    nint[] dims = field.ArrayDims!;
                    Leaf element = Leaf.Of(arrayLeaf(field.Type, dims.Length)!)!;
                    IArray array = (IArray)(fresh ? MakeSizedArray(field.Type, dims, 0) : member.GetValue(structValue)!);

                    decodeArray(array, dims, 0, element, at);

                    if (fresh)
                        member.SetValue(structValue, array);

                    break;
                default:
                    member.SetValue(structValue, Leaf.Of(field.Type)!.Read(at));
                    break;
            }
        }
    }

    // One array level at a time: the innermost level reads leaves, each outer level hands its elements (arrays sharing the
    // outer's storage) their slice of the bytes. Go's array of arrays is dense, so a level's stride is the product of the
    // dims below it times the leaf's size.
    private static void decodeArray(IArray array, nint[] dims, int level, Leaf element, byte* source)
    {
        if (level == dims.Length - 1)
        {
            for (nint index = 0; index < array.Length; index++)
                array[index] = element.Read(source + index * element.Size);

            return;
        }

        nint stride = element.Size;

        for (int inner = level + 1; inner < dims.Length; inner++)
            stride *= dims[inner];

        for (nint index = 0; index < array.Length; index++)
        {
            // An element of a defined array type makes its storage at its first use, which is this one, in the boxed copy: it goes
            // back, or the element read stays zero.
            IArray inner = (IArray)array[index]!;
            decodeArray(inner, dims, level + 1, element, source + index * stride);
            array[index] = inner;
        }
    }

    // ---- a leaf: one unmanaged value whose managed size IS its Go size, copied as raw bytes ----

    internal sealed class Leaf
    {
        public required nint Size { get; init; }
        public required Action<object, nint> WriteRaw { get; init; }
        public required Func<nint, object> ReadRaw { get; init; }

        public void Write(object value, byte* destination) => WriteRaw(value, (nint)destination);

        public object Read(byte* source) => ReadRaw((nint)source);

        private static readonly ConcurrentDictionary<Type, Leaf?> s_leaves = new();

        // A scalar kind (a named Go type over a scalar included) whose managed type holds no reference
        // and occupies exactly Go's size, or a Go array of such scalars held inline (go.arrays), whose elements lie
        // in it as Go's do; anything else has no raw image to copy.
        //
        // Nothing here is closed over the leaf type. A Native AOT image has no code for a generic instantiation that
        // nothing made statically, and the copiers used to be MakeGenericMethod over each scalar leaf type: a converted
        // TLS program exited 2 in syscall.WSAIoctl, IsReferenceOrContainsReferences<ushort> "missing native code"
        // (1.26.10.2 seat #18). The raw copy moves the same bytes Unsafe.WriteUnaligned/ReadUnaligned<T> did, since the
        // type holds no reference and its managed size is Go's.
        public static Leaf? Of(Type type) => s_leaves.GetOrAdd(type, static t =>
        {
            bool inline = InlineArrayLength(t) > 0 && KindOf(ElementType(t)!) is >= GoReflect.Bool and <= GoReflect.Complex128;

            if (!inline && KindOf(t) is < GoReflect.Bool or > GoReflect.Complex128 || !t.IsValueType || ContainsReferences(t))
                return null;

            nint goSize = GoSizeOf(t);

            if (goSize <= 0 || ClrSizeOf(t) != goSize)
                return null;

            uint size = (uint)goSize;

            return new Leaf
            {
                Size = goSize,
                WriteRaw = (value, destination) => Unsafe.CopyBlockUnaligned(ref *(byte*)destination, ref RawData(Unboxable(value, t)), size),
                ReadRaw = source =>
                {
                    object box = ZeroBox(t);
                    Unsafe.CopyBlockUnaligned(ref RawData(box), ref *(byte*)source, size);
                    return box;
                }
            };
        });

        // A boxed zero of the leaf type, to copy the native bytes into.
        [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2067",
            Justification = "A leaf is a Go scalar value type, and GetUninitializedObject boxes its zero without running " +
                            "a constructor, so the constructors the annotation asks to keep are never called.")]
        private static object ZeroBox(Type t) => RuntimeHelpers.GetUninitializedObject(t);

        // The first byte of a boxed value type's data, the way CoreLib's RuntimeHelpers.GetRawData reaches it: a box is
        // its type pointer followed by the value.
        private sealed class RawBox
        {
            public byte Data;
        }

        private static ref byte RawData(object box) => ref Unsafe.As<RawBox>(box).Data;

        // The check `(T)value` made as an unbox: the box is a T, or an enum and a primitive over the same underlying type.
        private static object Unboxable(object value, Type t)
        {
            Type actual = value.GetType();

            if (actual == t || (actual.IsEnum || t.IsEnum) && underlying(actual) == underlying(t))
                return value;

            throw new InvalidCastException($"Unable to cast object of type '{actual}' to type '{t}'.");

            static Type underlying(Type type) => type.IsEnum ? Enum.GetUnderlyingType(type) : type;
        }
    }

    private static readonly ConcurrentDictionary<Type, bool> s_containsReferences = new();

    /// <summary>
    /// <see cref="RuntimeHelpers.IsReferenceOrContainsReferences{T}"/>'s answer for a runtime <see cref="Type"/>, from its
    /// fields: a reference type, or a value type with a reference anywhere in its instance fields. A pointer or function
    /// pointer field is not a reference; a byref field (a ref struct's) is.
    /// </summary>
    internal static bool ContainsReferences(Type type) => s_containsReferences.GetOrAdd(type, static t => containsReferences(t));

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static bool containsReferences(Type type)
    {
        if (type.IsPointer || type.IsFunctionPointer || type.IsPrimitive || type.IsEnum)
            return false;

        if (!type.IsValueType)
            return true;

        foreach (FieldInfo field in type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic))
        {
            if (field.FieldType.IsByRef || containsReferences(field.FieldType))
                return true;
        }

        return false;
    }

    /// <summary>
    /// <see cref="Unsafe.SizeOf{T}"/>'s answer for a runtime <see cref="Type"/>: the managed size of a value of it (a
    /// reference type's is a reference's).
    /// </summary>
    internal static int ClrSizeOf(Type type) =>
        type.IsValueType ? RuntimeHelpers.SizeOf(type.TypeHandle) : IntPtr.Size;
}
