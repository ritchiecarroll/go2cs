namespace go.LocalDefinedPromotedMethods;

using bytes = bytes_package;
using fmt = fmt_package;
using io = io_package;
using sync = sync_package;
using System.Runtime.CompilerServices;

partial class lib_package {

public static readonly ж<nint> ᏑSet = new StaticBox<nint>(3);
public static ref nint Set => ref ((StaticBox<nint>)ᏑSet).ValueSlot;

public static nint Len() { return Set; }

partial struct inner {
    internal nint v;
}

internal static void Set⁔(/*this*/ ref inner i, nint v) { i.v = v; }
internal static nint Len⁔(/*this*/ inner i) { return i.v; }

partial struct Base {
    /*embed*/ internal inner inner;
    /*embed*/ public sync_package.Mutex Mutex;
    /*embed*/ public ж<bytes_package.Buffer> Buffer;
}

partial interface sizer {
    nint Len();
}

internal partial struct Run_local /*Base*/;

// Go method set entry for 'local.Available()', which Base promotes from an embedded field; local is defined over it.
internal static nint Available⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Available();

// Go method set entry for 'local.AvailableBuffer()', which Base promotes from an embedded field; local is defined over it.
internal static slice<byte> AvailableBuffer⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.AvailableBuffer();

// Go method set entry for 'local.Bytes()', which Base promotes from an embedded field; local is defined over it.
internal static slice<byte> Bytes⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Bytes();

// Go method set entry for 'local.Cap()', which Base promotes from an embedded field; local is defined over it.
internal static nint Cap⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Cap();

// Go method set entry for 'local.Grow()', which Base promotes from an embedded field; local is defined over it.
internal static void Grow⁔(/*this*/ Run_local recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Grow(n);

// Go method set entry for 'local.Lock()', which Base promotes from an embedded field; local is defined over it.
internal static void Lock⁔(/*this*/ ж<Run_local> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<Run_local, Base>().of(Base.ᏑMutex).Lock();

// Go method set entry for 'local.Next()', which Base promotes from an embedded field; local is defined over it.
internal static slice<byte> Next⁔(/*this*/ Run_local recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Next(n);

// Go method set entry for 'local.Peek()', which Base promotes from an embedded field; local is defined over it.
internal static (slice<byte>, error) Peek⁔(/*this*/ Run_local recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Peek(n);

// Go method set entry for 'local.Read()', which Base promotes from an embedded field; local is defined over it.
internal static (nint, error) Read⁔(/*this*/ Run_local recvᴛ, slice<byte> p) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Read(p);

// Go method set entry for 'local.ReadByte()', which Base promotes from an embedded field; local is defined over it.
internal static (byte, error) ReadByte⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.ReadByte();

// Go method set entry for 'local.ReadBytes()', which Base promotes from an embedded field; local is defined over it.
internal static (slice<byte>, error) ReadBytes⁔(/*this*/ Run_local recvᴛ, byte delim) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.ReadBytes(delim);

// Go method set entry for 'local.ReadFrom()', which Base promotes from an embedded field; local is defined over it.
internal static (int64, error) ReadFrom⁔(/*this*/ Run_local recvᴛ, io.Reader r) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.ReadFrom(r);

// Go method set entry for 'local.ReadRune()', which Base promotes from an embedded field; local is defined over it.
internal static (rune, nint, error) ReadRune⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.ReadRune();

// Go method set entry for 'local.ReadString()', which Base promotes from an embedded field; local is defined over it.
internal static (@string, error) ReadString⁔(/*this*/ Run_local recvᴛ, byte delim) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.ReadString(delim);

// Go method set entry for 'local.Reset()', which Base promotes from an embedded field; local is defined over it.
internal static void Reset⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Reset();

// Go method set entry for 'local.Set()', which Base promotes from an embedded field; local is defined over it.
internal static void Set⁔(/*this*/ ref Run_local recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).inner.Set(v);

// Go method set entry for 'local.String()', which Base promotes from an embedded field; local is defined over it.
internal static @string String⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.String();

// Go method set entry for 'local.Truncate()', which Base promotes from an embedded field; local is defined over it.
internal static void Truncate⁔(/*this*/ Run_local recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Truncate(n);

// Go method set entry for 'local.TryLock()', which Base promotes from an embedded field; local is defined over it.
internal static bool TryLock⁔(/*this*/ ж<Run_local> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<Run_local, Base>().of(Base.ᏑMutex).TryLock();

// Go method set entry for 'local.Unlock()', which Base promotes from an embedded field; local is defined over it.
internal static void Unlock⁔(/*this*/ ж<Run_local> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<Run_local, Base>().of(Base.ᏑMutex).Unlock();

// Go method set entry for 'local.UnreadByte()', which Base promotes from an embedded field; local is defined over it.
internal static error UnreadByte⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.UnreadByte();

// Go method set entry for 'local.UnreadRune()', which Base promotes from an embedded field; local is defined over it.
internal static error UnreadRune⁔(/*this*/ Run_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.UnreadRune();

// Go method set entry for 'local.Write()', which Base promotes from an embedded field; local is defined over it.
internal static (nint, error) Write⁔(/*this*/ Run_local recvᴛ, slice<byte> p) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.Write(p);

// Go method set entry for 'local.WriteByte()', which Base promotes from an embedded field; local is defined over it.
internal static error WriteByte⁔(/*this*/ Run_local recvᴛ, byte c) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.WriteByte(c);

// Go method set entry for 'local.WriteRune()', which Base promotes from an embedded field; local is defined over it.
internal static (nint, error) WriteRune⁔(/*this*/ Run_local recvᴛ, rune r) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.WriteRune(r);

// Go method set entry for 'local.WriteString()', which Base promotes from an embedded field; local is defined over it.
internal static (nint, error) WriteString⁔(/*this*/ Run_local recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.WriteString(s);

// Go method set entry for 'local.WriteTo()', which Base promotes from an embedded field; local is defined over it.
internal static (int64, error) WriteTo⁔(/*this*/ Run_local recvᴛ, io.Writer w) => global::System.Runtime.CompilerServices.Unsafe.As<Run_local, Base>(ref recvᴛ).Buffer.Value.WriteTo(w);

public static partial @string Run() {
    ref var l = ref heap<Run_local>(new Run_local(new Base(Buffer: Ꮡ(new bytes.Buffer()))), out var Ꮡl);
    var set = Ꮡl.of(Run_local.Ꮡinner).Set;
    set(2);
    var recvʗ1 = l.Buffer;
    var write = recvʗ1.WriteString;
    write("ab");
    l.Buffer.Write(slice<byte>("cd"u8));
    var @lock = Ꮡl.Lock;
    @lock();
    io.Writer w = new Run_localжWriter(Ꮡl);
    fmt.Fprint(w, "ef");
    var e = ((Func<ж<Run_local>, byte, error>)([GoWrapper("(*local).WriteByte")] (p0, p1) => libᴛRun_local.WriteByte(builtin.wrapperRecv(p0).Value, p1)));
    e(Ꮡl, (byte)'g');
    var evalᴛ1 = l.Buffer.String();
    var evalᴛ2 = Ꮡl.of(Run_local.ᏑMutex).TryLock();
    var evalᴛ3 = Len();
    return fmt.Sprint(evalᴛ1, " ", evalᴛ2, " ", l.v, " ", evalᴛ3);
}

internal partial struct Generic_pair<K, V> /*dyn*/ {
    /*embed*/ internal inner inner;
    internal K k;
    internal V v;
}

internal partial struct Generic_local<K, V> /*Generic_pair<K, V>*/;

// Go method set entry for 'local.Len()', which pair promotes from an embedded field; local is defined over it.
internal static nint Len⁔<K, V>(/*this*/ Generic_local<K, V> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Generic_local<K, V>, Generic_pair<K, V>>(ref recvᴛ).inner.Len();

// Go method set entry for 'local.Set()', which pair promotes from an embedded field; local is defined over it.
internal static void Set⁔<K, V>(/*this*/ ref Generic_local<K, V> recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<Generic_local<K, V>, Generic_pair<K, V>>(ref recvᴛ).inner.Set(v);

public static partial @string Generic<K, V>(K k, V v) {
    ref var l = ref heap<Generic_local<K, V>>(new Generic_local<K, V>(new Generic_pair<K, V>(k: k.ΔCopy(), v: v.ΔCopy())), out var Ꮡl);
    var f = Ꮡl.Set;
    f(5);
    var recvʗ1 = l.ΔClone();
    
    var lʗ1 = l;
    var g = [GoWrapper("inner.Len-fm")] () => recvʗ1.Len();
    sizer s = l.ΔClone();
    var evalᴛ1 = g();
    var evalᴛ2 = s.Len();
    return fmt.Sprint((l.k.ΔCopy()).OrTypedNilOf(), (l.v.ΔCopy()).OrTypedNilOf(), evalᴛ1, evalᴛ2);
}

internal partial struct Literal_base /*dyn*/ {
    /*embed*/ internal inner inner;
}

internal partial struct Literal_local /*Literal_base*/;

// Go method set entry for 'local.Len()', which base promotes from an embedded field; local is defined over it.
internal static nint Len⁔(/*this*/ Literal_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Literal_local, Literal_base>(ref recvᴛ).inner.Len();

// Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
internal static void Set⁔(/*this*/ ref Literal_local recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<Literal_local, Literal_base>(ref recvᴛ).inner.Set(v);

public static Func<nint> Literal() {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Literal.func1")] () => {
        ref var l = ref heap(new Literal_local(), out var Ꮡl);
        var f = ((Action<ж<Literal_local>, nint>)(libᴛLiteral_local.Set));
        f(Ꮡl, 6);
        return ((sizer)l).Len();
    };
}


internal partial struct Value_base /*dyn*/ {
    /*embed*/ internal inner inner;
}

internal partial struct Value_local /*Value_base*/;

// Go method set entry for 'local.Len()', which base promotes from an embedded field; local is defined over it.
internal static nint Len⁔(/*this*/ Value_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Value_local, Value_base>(ref recvᴛ).inner.Len();

// Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
internal static void Set⁔(/*this*/ ref Value_local recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<Value_local, Value_base>(ref recvᴛ).inner.Set(v);
public static readonly ж<nint> ᏑValue = new StaticBox<nint>(func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func1")] nint () => {
    var l = Ꮡ(new Value_local(new Value_base()));
    var recvʗ1 = l.of(Value_local.Ꮡinner);
    
    var lʗ1 = l;
    var f = [GoWrapper("(*inner).Set-fm")] (nint p1) => recvʗ1.Set(p1);
    f(7);
    return l.Len();
})());
public static ref nint Value => ref ((StaticBox<nint>)ᏑValue).ValueSlot;

} // end lib_package
