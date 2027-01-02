// PointerWordViews.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

// A POINTER VARIABLE READ AS A POINTER OF ANOTHER TYPE: protobuf's `(**int32)(p)` over a field `e *Enum`, `type Enum int32`,
// `*(**T)(unsafe.Pointer(&up)) = &x` over a variable `up unsafe.Pointer`, and `*(*[]pointer)(p)` over a field `msgs []*Msg`,
// `type pointer struct{ p unsafe.Pointer }`.
//
// Go reads and writes the same word. Here the variable holds an object, the box of a *Enum, and a *int32 is an object of
// another class over the same storage. So the pointer (**int32)(p) is a reinterpret view whose storage is one of the two
// holders below: a load answers what the variable holds now, as the other type, and a store is written back to the variable
// when the store says so (HeaderStore, which the converter emits for a whole store through such a pointer).
//
// The variable may also hold the pointer's NUMBER, `*(**T)(unsafe.Pointer(&u))` with `u := uintptr(unsafe.Pointer(p))`: wazero
// keeps its functions in tables of numbers and reads them back so. The word then names what `(*T)(unsafe.Pointer(u))` does. A
// func's number is its word (GoFuncCookie), `*(*func())(unsafe.Pointer(&u))`: C code translated to Go keeps its tables of
// functions so. The same holds for a word in memory without references, C memory included, and where the type read is a struct
// of that one pointer or func.
//
// A store that does not say so, through a `ref` the holder never sees again, cannot be written back. It is refused by name at
// the next access, as an interface header's is (InterfaceHeaderBox).
internal abstract class PointerWordView(object variable) : INilPointer, IInteriorPointer, IAllocationIdentity, IReinterpretView, IReinterpretSource
{
    private static readonly ConcurrentDictionary<(Type Held, Type Read), bool> s_pairs = new();
    private static readonly ConcurrentDictionary<(Type Held, Type Read), bool> s_slicePairs = new();

    /// <summary>
    /// What a pointer to <paramref name="read"/> over the variable <paramref name="node"/> is a view of: the variable itself,
    /// where its storage is read as it is (the direct cast's own rule, for one size), one of the two holders, or null.
    /// </summary>
    // Not generic, so the number conversion's code for each pointee carries only the box it mints (AOT size).
    internal static IReinterpretSource? RootFor(object node, Type read, int size, bool readsReferences)
    {
        if (ReinterpretAliasing.UltimateRoot(node) is not IReinterpretSource root || root.PointeeSize != size && !typeof(ISlice).IsAssignableFrom(read))
            return null;

        if (root.PointeeSize == size && root.PointeeContainsReferences == readsReferences && ReinterpretAliasing.HoldsForRoot(root, read, size, readsReferences))
            return root;

        if (!readsReferences || node is not IUntypedSlotAccess)
            return null;

        Type held = root.PointeeType;

        // And so does a number, as the box of its class or the func it names, or as a struct around either.
        if (IsNumber(held) && WordOf(read) is { } word)
            return new NumberView(root, word, read);

        // An unsafe.Pointer variable holds a pointer to anything.
        if (InterfaceHeaders.IsUnsafePointer(held) && (IsBox(read) ? read : BoxOf(read)) is { } pointer)
            return new PointerView(root, held, pointer);

        if (IsBox(held) && IsBox(read))
            return s_pairs.GetOrAdd((held, read), static key => ReinterpretAliasing.SameStorage(PointeeOf(key.Held), PointeeOf(key.Read))) ? new PointerView(root, held, read) : null;

        return s_slicePairs.GetOrAdd((held, read), static key => PointerSliceView.Reads(key.Held, key.Read)) ? new PointerSliceView(root, held, read) : null;
    }

    /// <summary>
    /// The word at <paramref name="address"/> read as a <paramref name="read"/>: in Go memory that <paramref name="memory"/> holds
    /// still, or, with a null <paramref name="memory"/>, in C's.
    /// </summary>
    internal static IReinterpretSource? OverMemory(nuint address, object? memory, Type read) =>
        WordOf(read) is { } word ? new NumberView(new NativeBox<uintptr>(address, retainedSource: memory), word, read) : null;

    /// <summary>
    /// A pointer to the words themselves, for a <paramref name="pointer"/> that reads a number as a pointer: the memory a slice
    /// from it runs on over. Null for any other pointer, and for a number that no slice, array or buffer holds.
    /// </summary>
    internal static ж<T>? WordsOf<T>(ж<T> pointer)
    {
        for (object node = pointer; node is IReinterpretView { ReinterpretRoot: { } next }; node = next)
        {
            if (next is NumberView view)
                return view.Words<T>();
        }

        return null;
    }

    /// <summary>
    /// What a cgo door asks of <paramref name="pointer"/>: where it reads a number in memory as a pointer, as the **C.char does that
    /// C.malloc's result is converted to, the pointer to the words themselves, the memory C is handed. Any other pointer is itself.
    /// </summary>
    internal static ж<T>? ForC<T>(ж<T>? pointer)
    {
        StoreUnsaid();

        // No other T is a word read as a pointer.
        if (!IsOneReference<T>() || pointer is null or NativeBox<T> || !IsOver(pointer, out PointerWordView? view))
            return pointer;

        return (view as NumberView)?.Words<T>() ?? pointer;
    }

    /// <summary>
    /// What every call to C or to the kernel does first, and every view of a word of C's memory: a store into such a word that nothing
    /// announced, as `*(*unsafe.Pointer)(unsafe.Pointer(pp)) = p` is, reaches the word before C reads it, and before the next store.
    /// </summary>
    internal static void StoreUnsaid()
    {
        if (s_anyOpen)
            StoreOpen();
    }

    // The latest views over a word of C's whose slot this goroutine was given, each of which may be stored into at any time after.
    private sealed class OpenViews
    {
        public readonly NumberView?[] Views = new NumberView?[16];
        public int Next;
    }

    [ThreadStatic]
    private static OpenViews? t_open;

    private static volatile bool s_anyOpen;

    // A goroutine that ends has stored what it stored. One that parks takes its views to the thread it goes on in.
    private static readonly bool s_openReset = GoroutineThreadState.Register(static () =>
    {
        foreach (NumberView? view in t_open?.Views ?? [])
            view?.StoreMine(atTheEnd: true);

        t_open = null;
    });

    private static readonly bool s_openMounted = GoroutineThreadState.RegisterMounted(static (ref object? saved) => (saved, t_open) = (t_open, (OpenViews?)saved));

    private static void Open(NumberView view)
    {
        OpenViews open = t_open ??= new OpenViews();
        s_anyOpen = true;

        foreach (NumberView? held in open.Views)
        {
            if (ReferenceEquals(held, view))
                return;
        }

        ref NumberView? place = ref open.Views[open.Next++ & open.Views.Length - 1];
        place?.StoreMine();
        place = view;
    }

    private static void StoreOpen()
    {
        if (t_open is not { } open)
            return;

        foreach (NumberView? view in open.Views)
            view?.StoreMine();
    }

    /// <summary>The variable <paramref name="pointer"/> reads as a pointer, a word in C's memory among them; any other pointer is itself.</summary>
    internal static object VariableOf(object pointer) => IsOver(pointer, out PointerWordView? view) ? view.Variable : pointer;

    private static bool IsOver(object pointer, [NotNullWhen(true)] out PointerWordView? view)
    {
        view = (pointer as IReinterpretView)?.ReinterpretRoot as PointerWordView;

        return view is not null;
    }

    /// <summary>
    /// The variable that <paramref name="pointer"/> reads as a pointer, read as a <typeparamref name="T"/>: `(**T)(unsafe.Pointer(n))` and
    /// `&n.next`, n a *struct{ next *T } over a word, are the pointer that the same conversion of the word's own address gives. Null
    /// for any other pointer, and where the variable cannot be read so.
    /// </summary>
    internal static ж<T>? ReadAs<T>(object pointer) =>
        IsOver(pointer, out PointerWordView? view) && RootFor(view.Variable, typeof(T), IntPtr.Size, readsReferences: true) is { } storage ? PointerTo<T>(storage) : null;

    /// <summary>The address of the word in memory that is no .NET object's which <paramref name="pointer"/> reads as a pointer, or 0.</summary>
    internal static nuint MemoryOf(object pointer) => IsOver(pointer, out PointerWordView? view) ? view.NativeWord : 0;

    /// <summary>
    /// Whether a <typeparamref name="T"/> can be one reference, and nothing else. The compiler decides it, in Native AOT too, so that what
    /// stands behind the question is compiled for no other T.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool IsOneReference<T>() => RuntimeHelpers.IsReferenceOrContainsReferences<T>() && Unsafe.SizeOf<T>() == IntPtr.Size;

    // Whether a variable of this type can hold the number of a pointer: an integer of one word.
    private static bool IsNumber(Type type) =>
        type.IsValueType && GoReflect.KindOf(type) is GoReflect.Uintptr or GoReflect.Uint64 or GoReflect.Uint or GoReflect.Int64 or GoReflect.Int;

    // The box class of a Go pointer type *T, or of a type defined over one; null for any other type, and for **unsafe.Pointer,
    // whose stores the converter does not announce (isPointerWordPointee).
    internal static Type? BoxOf(Type read) =>
        (IsBox(read) ? read : read.IsValueType && GoReflect.KindOf(read) == GoReflect.Pointer ? ReinterpretAliasing.SoleField(read) : null) is { } box &&
        IsBox(box) && !InterfaceHeaders.IsUnsafePointer(PointeeOf(box)) ? box : null;

    // The class of the one reference a Go type is, where a number can name it: the box class of a pointer type, a func's delegate
    // type, or either in a struct of that one field (the converter announces no store into a deeper one, isOneWordView). Null for
    // any other type.
    internal static Type? WordOf(Type read)
    {
        if (read.IsValueType && GoReflect.KindOf(read) == GoReflect.Struct)
            return ReinterpretAliasing.FieldTypes(read) is [var field] && GoReflect.KindOf(field) != GoReflect.Struct ? WordOf(field) : null;

        return typeof(Delegate).IsAssignableFrom(read) ? read : BoxOf(read);
    }

    private static bool IsBox(Type type) => type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>);

    private protected static Type PointeeOf(Type box) => box.GetGenericArguments()[0];

    private protected readonly object Variable = variable;

    private protected object? Held
    {
        get => ((IUntypedSlotAccess)Variable).TryLoadThrough(out object? held) ? held : throw RuntimeErrorPanic.NilPointerDereference();
        set
        {
            if (!((IUntypedSlotAccess)Variable).TryStoreThrough(value))
                throw Refusal("the value stored is not one the variable can hold");
        }
    }

    /// <summary>The first byte of the value a load reads and a store writes.</summary>
    public abstract ref byte RawSlot { get; }

    /// <summary>Tells the view that <see cref="RawSlot"/> is about to be stored, whole, and what is there need not be read.</summary>
    internal virtual void BeforeStore() { }

    /// <summary>Writes what was stored in <see cref="RawSlot"/> back to the variable.</summary>
    internal abstract void Commit();

    /// <summary>Appends <paramref name="words"/> to the variable's slice.</summary>
    internal virtual void Append(ReadOnlySpan<object?> words) => throw Refusal("it is not a slice");

    /// <summary>atomic.SwapPointer over the variable's own slot: the pointer it held, as this view reads it.</summary>
    internal virtual object? Exchange(object? value) => throw Refusal("it is not a pointer");

    /// <summary>atomic.CompareAndSwapPointer over the variable's own slot.</summary>
    internal virtual bool CompareAndSwap(object? old, object? value) => throw Refusal("it is not a pointer");

    private protected abstract Type Read { get; }

    private protected PanicException Refusal(string why) =>
        new((@string)$"go2cs: a *{GoReflect.GoTypeName(((IReinterpretSource)Variable).PointeeType)} read as a *{GoReflect.GoTypeName(Read)}: {why}");

    private protected PanicException Uncommitted() =>
        Refusal("a value was stored through it in a way that cannot reach the variable; store it whole, *p = v");

    // The pointer is the variable's own, read as another type.

    object IReinterpretView.ReinterpretRoot => Variable;

    public bool IsNilPointer => false;

    public nuint PointerOrderToken => ((INilPointer)Variable).PointerOrderToken;

    public object ReferentObject => ((INilPointer)Variable).ReferentObject;

    public ulong AllocationId => ((IAllocationIdentity)Variable).AllocationId;

    public nuint StableAddress() => ((INilPointer)Variable).StableAddress();

    internal IGoReflectBox VariableBox => (IGoReflectBox)Variable;

    /// <summary>The address of the word in memory that no .NET object is, or 0.</summary>
    internal nuint NativeWord => Variable is NativeBox<uintptr> { NativeAddress: var address } ? address : 0;

    /// <summary>The pointer to <paramref name="storage"/> as a <typeparamref name="T"/>, storage what <see cref="RootFor"/> or <see cref="OverMemory"/> answered.</summary>
    internal static ж<T> PointerTo<T>(IReinterpretSource storage)
    {
        if (storage is ж<T> itself)
            return itself;

        return Fits<T>() && storage is PointerWordView view ? new PointerWordBox<T>(view) : (ж<T>)((IReinterpretSource)ж<T>.NilBox).ViewOver(storage);
    }

    /// <summary>
    /// Whether a <typeparamref name="T"/> can be what a view answers: one reference, or a slice. The compiler decides it, in Native
    /// AOT too, so that a program holds no <see cref="PointerWordBox{T}"/> of any other pointee.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool Fits<T>() =>
        RuntimeHelpers.IsReferenceOrContainsReferences<T>() && (Unsafe.SizeOf<T>() == IntPtr.Size || typeof(T).IsValueType && (object?)default(T) is ISlice);

    Type IReinterpretSource.PointeeType => Read;

    int IReinterpretSource.PointeeSize => RuntimeHelpers.SizeOf(Read.TypeHandle);

    bool IReinterpretSource.PointeeContainsReferences => true;

    bool IReinterpretSource.TryGetElementArray([NotNullWhen(true)] out Array? backing, out nint index)
    {
        (backing, index) = (null, 0);
        return false;
    }

    object IReinterpretSource.ViewOver(object root) => throw Refusal("it has no pointee of its own");

    public override bool Equals(object? obj) => obj is PointerWordView other && Variable.Equals(other.Variable);

    public override int GetHashCode() => Variable.GetHashCode();

    // `(*T)(unsafe.Pointer(p))` for a box p and a pointee type known at run time: p's own storage, read as a T.
    private protected static object? ViewOf(object? pointer, Type pointee)
    {
        if (pointer is null or INilPointer { IsNilPointer: true })
            return null;

        object root = ReinterpretAliasing.UltimateRoot(pointer);

        if (root is IReinterpretSource { PointeeType: var held } && held == pointee)
            return root;

        return ((IReinterpretSource)GoTypeOps.Of(pointee).NilBox()).ViewOver(root);
    }

    /// <summary>
    /// A variable of type *A read as one of type *B, A and B of one storage, or a variable of type unsafe.Pointer read as a *B.
    /// </summary>
    private sealed class PointerView(object variable, Type held, Type read) : PointerWordView(variable)
    {
        private object? m_value;   // what a load answers and a store writes
        private object? m_given;   // m_value as this view made it
        private object? m_from;    // the variable's pointer m_given was made from

        private readonly bool m_holdsWord = InterfaceHeaders.IsUnsafePointer(held);

        private protected override Type Read => read;

        // The variable's pointer as this view reads it, and a pointer of this view's as the variable holds it.
        private object? AsRead(object? pointer) => !m_holdsWord
            ? ViewOf(pointer, PointeeOf(read))
            : PointerWords.IsNil(pointer) ? null : PointerWords.To(pointer, read) ?? throw Refusal("the variable holds a pointer that cannot be read as one");

        private object? AsHeld(object? pointer) => m_holdsWord ? PointerWords.Of(pointer) : ViewOf(pointer, PointeeOf(held));

        public override ref byte RawSlot
        {
            get
            {
                // Two goroutines may load through one pointer.
                lock (this)
                {
                    if (!ReferenceEquals(m_value, m_given))
                        throw Uncommitted();

                    object? now = Held;

                    if (!ReferenceEquals(now, m_from))
                        (m_from, m_given) = (now, m_value = AsRead(now));

                    return ref Unsafe.As<object?, byte>(ref m_value);
                }
            }
        }

        internal override void Commit()
        {
            // A store that is refused leaves nothing here: the next access reads the variable.
            object? value = m_value;
            m_value = m_given;

            object? stored = AsHeld(value);
            Held = stored;
            (m_from, m_given, m_value) = (stored, value, value);
        }

        // The variable's own slot, for the atomic operations: a *A's box or an unsafe.Pointer, which is what AsHeld answers.
        private ref object? Slot => ref Unsafe.As<byte, object?>(ref ((IReinterpretSource)Variable).RawSlot);

        internal override object? Exchange(object? value) =>
            AsRead(System.Threading.Interlocked.Exchange(ref Slot, AsHeld(value)));

        internal override bool CompareAndSwap(object? old, object? value)
        {
            object? stored = AsHeld(value);

            while (true)
            {
                object? now = System.Threading.Volatile.Read(ref Slot);
                object? seen = AsRead(now);

                if (PointerWords.IsNil(old) ? seen is not null : !old!.Equals(seen))
                    return false;

                if (ReferenceEquals(System.Threading.Interlocked.CompareExchange(ref Slot, stored, now), now))
                    return true;
            }
        }
    }

    /// <summary>An integer variable that holds the number of a pointer or the word of a func, read as that pointer or func.</summary>
    private sealed class NumberView(object variable, Type word, Type read) : PointerWordView(variable)
    {
        private object? m_value;   // what a load answers and a store writes
        private object? m_given;   // m_value as this view made it
        private nuint m_from;      // the number m_given was made from

        private protected override Type Read => read;

        private ref nuint Number => ref Unsafe.As<byte, nuint>(ref ((IReinterpretSource)Variable).RawSlot);

        // The number's address, read as a T: in native memory as it is, in an array pinned for the life of the answer. The array is
        // asked for without its element type, as a generic member of IReinterpretSource would be a generic virtual method on every box.
        internal unsafe ж<T>? Words<T>()
        {
            if (Variable is NativeBox<uintptr> native)
                return new NativeBox<T>(native.NativeAddress, retainedSource: NativeDerivation.Kept(native));

            IReinterpretSource source = (IReinterpretSource)Variable;

            if (!source.TryGetElementArray(out Array? backing, out nint index) || index < 0 || index >= backing.Length ||
                PinnedBuffer.PinOnly(backing) is not { } pin)
            {
                return null;
            }

            void* number = Unsafe.AsPointer(ref source.RawSlot);
            void* element = (byte*)Unsafe.AsPointer(ref MemoryMarshal.GetArrayDataReference(backing)) + index * source.PointeeSize;

            if (number != element)
            {
                pin.Dispose();
                return null;
            }

            return new NativeBox<T>((nuint)number, pin, retainedSource: Variable);
        }

        public override ref byte RawSlot
        {
            get
            {
                if (NativeWord != 0)
                    StoreUnsaid();

                lock (this)
                {
                    if (!ReferenceEquals(m_value, m_given))
                        throw Uncommitted();

                    nuint now = Number;

                    if (now != m_from)
                        (m_from, m_given) = (now, m_value = Named(now));
                }

                if (NativeWord != 0)
                    Open(this);

                return ref Unsafe.As<object?, byte>(ref m_value);
            }
        }

        private object? Named(nuint number) =>
            number == 0 ? null :
            IsBox(word) ? ((GoTypeOps.IStorageViews)GoTypeOps.Of(PointeeOf(word))).OfNumber(number, carried: null, bare: true) :
            GoFuncCookie.ResolveAs(number, word);

        internal void StoreMine(bool atTheEnd = false)
        {
            if (ReferenceEquals(m_value, m_given))
                return;

            lock (this)
            {
                if (ReferenceEquals(m_value, m_given))
                    return;

                // C, or another pointer, has stored there since. Said once: the word keeps the later store.
                if (Number != m_from)
                {
                    m_value = m_given;

                    if (atTheEnd)
                        return;

                    throw Refusal("a value was stored through it, and the number was changed before the store could reach it; store it whole, *p = v");
                }

                Commit();
            }
        }

        // A number that names no func is refused where it is read, and not where a func is stored over it.
        internal override void BeforeStore()
        {
            if (NativeWord != 0)
                StoreUnsaid();

            lock (this)
                (m_from, m_given, m_value) = (Number, null, null);
        }

        internal override void Commit()
        {
            // The number was stored past this view, as a field of a C struct is, and nothing through it since.
            if (ReferenceEquals(m_value, m_given) && Number != m_from)
                return;

            object? value = m_value;
            m_value = m_given;

            nuint number = value is Delegate func ? GoFuncCookie.Of(func) : value is INilPointer { IsNilPointer: false } pointer ? pointer.Number() : 0;
            Number = number;
            (m_from, m_given, m_value) = (number, value, value);
        }
    }

    /// <summary>
    /// A variable of type []*A read as a slice of unsafe.Pointer, or of a struct that is one unsafe.Pointer.
    /// </summary>
    // The two slices cannot share an array, so each array of *A has a mirror, an array of words, which lives as long as it
    // does. A load brings the mirror up to date and answers the same slice of it: it compares every element, a nanosecond or
    // two each, because the program may have stored any of them through the variable, and makes only the changed ones anew.
    //
    // `*sp = append(*sp, p)` loads nothing: the converter emits it as an append to the variable (HeaderStore.AppendSlot), so a
    // loop of them grows as Go's does, though each costs microseconds. An append kept in another variable lands in the mirror
    // where the capacity allows, and otherwise makes a new array of words; storing the slice back writes the array of *A
    // behind it. An element stored through the loaded slice, `s[i] = p`, is refused by name at the next load.
    private sealed class PointerSliceView(object variable, Type held, Type read) : PointerWordView(variable)
    {
        private sealed class Mirror(Array words)
        {
            internal readonly Array Words = words;                             // what the program reads
            internal readonly object?[] Made = new object?[words.Length];      // each word as this view made it
            internal readonly object?[] From = Unknown(words.Length);          // the *A it was made from

            private static object?[] Unknown(int length)
            {
                object?[] unknown = new object?[length];
                unknown.AsSpan().Fill(s_unknown);
                return unknown;
            }
        }

        private static readonly object s_unknown = new();
        private static readonly ConditionalWeakTable<Array, Mirror> s_mirrors = new();

        private object? m_value;                                                // a boxed slice of words
        private (object? backing, nint low, nint len, nint cap) m_given;

        private protected override Type Read => read;

        internal static bool Reads(Type held, Type read) =>
            typeof(ISlice).IsAssignableFrom(held) && read.IsGenericType && read.GetGenericTypeDefinition() == typeof(slice<>) &&
            GoReflect.ElementType(held) is { } from && IsBox(from) &&
            ReinterpretAliasing.SoleField(read.GetGenericArguments()[0]) is { IsClass: true } word && typeof(IUnsafePointer).IsAssignableFrom(word);

        private Type Element => GoReflect.ElementType(held)!;

        private Type Word => read.GetGenericArguments()[0];

        private static ref object? At(Array array, nint index) => ref Unsafe.Add(ref Unsafe.As<byte, object?>(ref MemoryMarshal.GetArrayDataReference(array)), index);

        private static (object? backing, nint low, nint len, nint cap) Describe(object? value) => value is IGoReflectSlice slice ? slice.ReflectDescribe() : default;

        public override ref byte RawSlot
        {
            get
            {
                lock (this)
                {
                    if (m_value is not null && Describe(m_value) != m_given)
                        throw Uncommitted();

                    (object? backing, nint low, nint len, nint cap) = Describe(Held);
                    object zero = Zero(read);

                    if (backing is null)
                        m_value = zero;
                    else if (backing is Array pointers)
                        m_value = ((IGoReflectSlice)zero).ReflectRebase(UpToDate(pointers, low, len).Words, low, low + len, low + cap) ?? throw Refusal("its elements are not words");
                    else
                        throw Refusal("its elements are not in a Go array");

                    m_given = Describe(m_value);
                    return ref Unsafe.As<RawData>(m_value!).First;
                }
            }
        }

        private Mirror UpToDate(Array pointers, nint low, nint len)
        {
            Mirror mirror = s_mirrors.GetValue(pointers, key => new Mirror(NewArray(Word, key.Length)));

            if (mirror.Words.GetType().GetElementType() != Word)
                s_mirrors.AddOrUpdate(pointers, mirror = new Mirror(NewArray(Word, pointers.Length)));

            lock (mirror)
            {
                for (nint i = low; i < low + len; i++)
                {
                    object? from = At(pointers, i);

                    if (!ReferenceEquals(mirror.From[i], from))
                        (mirror.From[i], mirror.Made[i]) = (from, At(mirror.Words, i) = PointerWords.Of(from));
                    else if (!ReferenceEquals(mirror.Made[i], At(mirror.Words, i)))
                        throw Refusal($"element {i - low} was stored through it, which cannot reach the variable");
                }
            }

            return mirror;
        }

        internal override void Commit()
        {
            (object? backing, nint low, nint len, nint cap) = Describe(m_value);

            // The next access reads the variable, whether this store is refused or not.
            m_value = null;

            if (backing is not Array words)
            {
                Held = Zero(held);
                return;
            }

            Array? pointers = Describe(Held).backing as Array;

            // Still the mirror of the variable's own array: the append stayed within the capacity.
            if (pointers is null || !s_mirrors.TryGetValue(pointers, out Mirror? mirror) || !ReferenceEquals(mirror.Words, words))
            {
                // What the words of the old array were made from is known, so only new words are resolved.
                Mirror? before = null;

                if (pointers is not null)
                    s_mirrors.TryGetValue(pointers, out before);

                pointers = NewArray(Element, words.Length);
                mirror = new Mirror(words);

                for (nint i = 0; before is not null && i < Math.Min(before.Made.Length, words.Length); i++)
                {
                    if (before.Made[i] is { } made && ReferenceEquals(made, At(words, i)))
                        (mirror.From[i], mirror.Made[i], At(pointers, i)) = (before.From[i], made, before.From[i]);
                }

                s_mirrors.AddOrUpdate(pointers, mirror);
            }

            lock (mirror)
            {
                for (nint i = low; i < low + len; i++)
                {
                    object? word = At(words, i);

                    if (!ReferenceEquals(mirror.From[i], s_unknown) && ReferenceEquals(mirror.Made[i], word))
                        continue;

                    object? pointer = PointerOf(word, i - low);
                    (mirror.From[i], mirror.Made[i], At(pointers, i)) = (pointer, word, pointer);
                }
            }

            Store(pointers, low, len, cap);
        }

        internal override void Append(ReadOnlySpan<object?> words)
        {
            if (m_value is not null && Describe(m_value) != m_given)
                throw Uncommitted();

            object now = Held ?? Zero(held);
            nint count = Describe(now).len;
            object?[] added = new object?[words.Length]; // the *A of each word, resolved before the slice changes

            for (int i = 0; i < added.Length; i++)
                added[i] = PointerOf(words[i], count + i);

            (object? backing, nint low, nint len, nint cap) = Describe(((IGoReflectSlice)now).ReflectGrow(added.Length));

            if (added.Length == 0)
                return;

            if (backing is not Array pointers)
                throw Refusal("its elements are not in a Go array");

            for (int i = 0; i < added.Length; i++)
                At(pointers, low + len + i) = added[i];

            Store(pointers, low, len + added.Length, cap);
            m_value = null;
        }

        private object? PointerOf(object? word, nint index) => PointerWords.IsNil(word)
            ? null
            : PointerWords.To(word, Element) ?? throw Refusal($"element {index} is not a pointer to a {GoReflect.GoTypeName(PointeeOf(Element))}");

        private void Store(Array pointers, nint low, nint len, nint cap)
        {
            object? slice = ((IGoReflectSlice)Zero(held)).ReflectRebase(pointers, low, low + len, low + cap);

            // A defined slice type is a struct around the slice.
            if (slice is not null && slice.GetType() != held && !GoReflect.TryConvertTo(slice, held, out slice))
                slice = null;

            Held = slice ?? throw Refusal("its elements are not pointers");
        }

        [UnconditionalSuppressMessage("AOT", "IL3050", Justification = "The array type of a slice's element is the slice's own backing type, which the program compiled with the slice.")]
        private static Array NewArray(Type element, int length) => Array.CreateInstance(element, length);

        // A slice type's zero, the nil slice, boxed.
        [UnconditionalSuppressMessage("Trimming", "IL2067", Justification = "No constructor runs, and the program compiled the type: it is a variable's or a pointer's own.")]
        private static object Zero(Type slice) => RuntimeHelpers.GetUninitializedObject(slice);

        // A boxed value's data: its type pointer comes first, then the value.
        private sealed class RawData
        {
            internal byte First;
        }
    }
}

/// <summary>The pointer <c>(**T)(p)</c> itself, over a <see cref="PointerWordView"/>. Its number is the variable's.</summary>
internal sealed class PointerWordBox<T> : ж<T>, IReinterpretView, IPointerNumberForwarder, IGoReflectBox, IHeaderCommit
{
    private readonly PointerWordView m_view;

    internal PointerWordBox(PointerWordView view)
    {
        m_view = view;
        AllocationCounter.Count();
    }

    public override ref T Value => ref ValueSlot;

    public override ref T ValueSlot => ref RootReinterpretRef(m_view);

    public override void OnHeaderStore() => m_view.Commit();

    // A store through a pointer to the one field of a struct T.
    void IHeaderCommit.CommitField() => m_view.Commit();

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    public override PointerStorage StorageKind => PointerStorage.None;

    public override nuint PointerOrderToken => m_view.PointerOrderToken;

    internal override ulong AllocationId => m_view.AllocationId;

    public override object ReferentObject => m_view.ReferentObject;

    internal override nuint NativeIdentity => m_view.NativeWord;

    nuint IPointerNumberForwarder.ForwardedNumber() => m_view.StableAddress();

    nuint IGoReflectBox.TransientSlotAddress() => m_view.VariableBox.TransientSlotAddress();

    nuint IGoReflectBox.NativeArgumentAddress() => m_view.VariableBox.NativeArgumentAddress();

    object IReinterpretView.ReinterpretRoot => m_view;

    public override bool Equals(ж<T>? other) =>
        other is not null && (other is PointerWordBox<T> box && box.m_view.Equals(m_view) || TryNativeIdentityEquals(other, out bool equal) && equal);

    public override int GetHashCode() => m_view.GetHashCode();
}

/// <summary>unsafe.Pointer's two directions for a view above golib: the word of a pointer, and the pointer of a word.</summary>
// golib is below the unsafe package, which registers them.
[System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
public static class PointerWords
{
    private static Func<object?, object>? s_of;

    /// <summary>The unsafe package's own registration.</summary>
    public static void Register(Func<object?, object> of) => s_of = of;

    internal static object? Of(object? pointer) =>
        pointer is null or INilPointer { IsNilPointer: true } ? null : (s_of ?? throw new InvalidOperationException("the unsafe package is not loaded"))(pointer);

    internal static bool IsNil(object? word) => word is null or INilPointer { IsNilPointer: true };

    // The box of type `box` a word names, or null: the one it carries, that one read as the type, the one its number names, or
    // the memory at its number.
    internal static object? To(object? word, Type box)
    {
        if (IsNil(word))
            return null;

        object? carried = (word as IUnsafePointer)?.RetainedSource;

        if (box.IsInstanceOfType(carried))
            return carried;

        if (carried is not null && GoReflect.TryConvertPointer(carried, box, out object? viewed) && box.IsInstanceOfType(viewed))
            return viewed;

        if (word is not ж<uintptr> { Value.Value: var number })
            return null;

        Type pointee = box.GetGenericArguments()[0];

        if (GoReflect.ResolveNewAtPointee(number, pointee) is { } named && box.IsInstanceOfType(named))
            return named;

        return ManagedPointerTokens.IsTaggedToken(number) ? null : (GoTypeOps.Of(pointee) as GoTypeOps.INativeView)?.NativeViewOf(number, word);
    }
}
