namespace go.InlineArrayWholeUses;

using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class sockaddr_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 2), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Raw {
    [FieldOffset(0)] public uint16 Family;
    [FieldOffset(2)] public array14<int8> Data;
}

[global::go.golib.GoInlineLayout(Size = 112, Align = 2), StructLayout(LayoutKind.Explicit, Size = 112)] partial struct RawAny {
    [FieldOffset(0)] public Raw Addr;
    [FieldOffset(16)] public array96<int8> Pad;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 2), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct RawInet4 {
    [FieldOffset(0)] public uint16 Family;
    [FieldOffset(2)] public uint16 Port;
    [FieldOffset(4)] public array4<byte> Addr;
    [FieldOffset(8)] public array8<uint8> Zero;
}

[global::go.golib.GoInlineLayout(Size = 110, Align = 2), StructLayout(LayoutKind.Explicit, Size = 110)] partial struct RawUnix {
    [FieldOffset(0)] public uint16 Family;
    [FieldOffset(2)] public array108<int8> Path;
}

partial struct Inet4 {
    public nint Port;
    public array<byte> Addr = new(4);
    internal RawInet4 raw;
}

partial struct Unix {
    public @string Name;
}

[global::go.golib.GoInlineLayout(Size = 24, Align = 2), StructLayout(LayoutKind.Explicit, Size = 24)] partial struct RawService {
    [FieldOffset(0)] public uint16 Family;
    [FieldOffset(2)] public uint16 Id;
    [FieldOffset(4)] public array20<uint8> Name;
}

partial struct Service {
    public uint16 Id;
    public @string Name;
    internal RawService raw;
}

partial struct Request {
    internal RawService raw;
}

public static UntypedInt FamilyUnix => 1;
public static UntypedInt FamilyInet4 => 2;
public static UntypedInt FamilyService => 3;

internal static (@unsafe.Pointer, uint32) Raw⁔(/*this*/ ж<Service> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    sa.raw.Family = FamilyService;
    sa.raw.Id = sa.Id;
    copy(Ꮡsa.Ꮡraw.ᏑName.ΔInlineSlice<uint8>()[..], sa.Name);

    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), (uint32)/* unsafe.Sizeof(sa.raw) */ (uintptr)24);
}

public partial struct label /*@string*/;

internal static (nint, /*[20]*/ array<uint8>) Rename⁔(/*this*/ ж<Service> Ꮡsa, label l) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    nint n = copy(Ꮡsa.Ꮡraw.ᏑName.ΔInlineSlice<uint8>()[1..4], "abcdef"u8);
    n += copy(Ꮡsa.Ꮡraw.ᏑName.ΔInlineSlice<uint8>()[4..], l + "-"u8 + ((label)sa.Name));

    return (n, sa.raw.Name.ΔCopy());
}

public static ж<Request> NewRequest(@string name) {
    ref var raw = ref heap(new RawService(), out var Ꮡraw);
    copy(Ꮡraw.ᏑName.ΔInlineSlice<uint8>()[..], name);

    return Ꮡ(new Request(raw: raw));
}

internal static slice<byte> Name⁔(/*this*/ ж<Request> Ꮡr) { return Ꮡr.Ꮡraw.ᏑName.ΔInlineSlice<uint8>()[..4]; }
internal static void Clear⁔(/*this*/ ж<Request> Ꮡr) { clear(Ꮡr.Ꮡraw.ᏑName.ΔInlineSlice<uint8>()[..]); }
internal static uint32 Word⁔(/*this*/ ж<Request> Ꮡr) { return ~Ꮡ(Ꮡr.Ꮡraw.ᏑName.ΔInlineSlice<uint8>()[..4], 0).Reinterpret<uint8, uint32>(); }

internal static (@unsafe.Pointer, uint32) Raw⁔(/*this*/ ж<Inet4> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    sa.raw.Family = FamilyInet4;
    var p = @unsafe.ArrayPointer<byte>.Of(Ꮡsa.Ꮡraw.ᏑPort, 2);
    p.ElementRef(0) = (byte)(sa.Port >> 8);
    p.ElementRef(1) = (byte)sa.Port;
    sa.raw.Addr = sa.Addr;

    return (@unsafe.Pointer.FromPinnedBox(Ꮡsa.Ꮡraw), (uint32)/* unsafe.Sizeof(sa.raw) */ (uintptr)16);
}

public static void Receive(ж<RawAny> rsa, @unsafe.Pointer from, uint32 n) {
    copy(@unsafe.Slice(rsa.Reinterpret<RawAny, byte>(), /* unsafe.Sizeof(*rsa) */ (uintptr)112), @unsafe.Slice(@unsafe.Pointer.To<byte>(from), n));
}

public static any Decode(ж<RawAny> Ꮡrsa) {
    ref var rsa = ref Ꮡrsa.DerefOrNull();

    switch (rsa.Addr.Family) {
    case var ᴛ when ᴛ == FamilyInet4: {
        var pp = Ꮡrsa.Reinterpret<RawAny, RawInet4>();
        var sa = @new<Inet4>();
        var p = @unsafe.ArrayPointer<byte>.Of(pp.ᏑPort, 2);
        sa.Port = ((nint)p.ElementRef(0) << 8) + (nint)p.ElementRef(1);
        sa.Addr.Assign(pp.Addr.ΔCopy());

        return sa.OrTypedNil();
    }
    case var ᴛ when ᴛ == FamilyUnix: {
        var pp = Ꮡrsa.Reinterpret<RawAny, RawUnix>();

        if (pp.Path[0] == 0) {
            pp.Path[0] = (int8)'@';
        }

        nint n = 0;

        while (n < /* len(pp.Path) */ 108 && pp.Path[n] != 0) {
            n++;
        }

        return Ꮡ(new Unix(Name: ((@string)@unsafe.Slice(pp.ᏑPath.ΔInlineArray<int8>().at<int8>(0).Reinterpret<int8, byte>(), n))));
    }
    case var ᴛ when ᴛ == FamilyService: {
        var pp = Ꮡrsa.Reinterpret<RawAny, RawService>();

        return Ꮡ(new Service(Id: pp.Id, Name: ((@string)(pp.ᏑName.ΔInlineSlice<uint8>()[..5]))));
    }}

    return default;
}

[global::go.golib.GoInlineLayout(Size = 12, Align = 4), StructLayout(LayoutKind.Explicit, Size = 12)] partial struct Luid {
    [FieldOffset(0)] public uint32 Low;
    [FieldOffset(4)] public uint32 High;
    [FieldOffset(8)] public uint32 Attr;
}

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Privileges {
    [FieldOffset(0)] public uint32 Count;
    [FieldOffset(4)] public array1<Luid> First;
}

internal static slice<Luid> All⁔(/*this*/ ж<Privileges> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return @unsafe.Slice(Ꮡp.ᏑFirst.ΔInlineArray<Luid>().at<Luid>(0), p.Count);
}

public static ж<Privileges> View(slice<byte> b) {
    return Ꮡ(b, 0).Reinterpret<byte, Privileges>();
}

[global::go.golib.GoInlineLayout(Size = 28, Align = 4), StructLayout(LayoutKind.Explicit, Size = 28)] partial struct Record {
    [FieldOffset(0)] public uint32 Id;
    [FieldOffset(4)] public array4<uint32> Key;
    [FieldOffset(20)] public array8<byte> Name;
}

public static slice<byte> Bytes(ж<Record> r) {
    return @unsafe.Slice(r.Reinterpret<Record, byte>(), /* unsafe.Sizeof(*r) */ (uintptr)28);
}

internal static void SetKey⁔(/*this*/ ref Record r, /*[4]*/ array<uint32> k) {
    k = k.Clone();

    r.Key = k;
}

internal static /*[4]*/ array<uint32> GetKey⁔(/*this*/ ref Record r) { return r.Key.ΔCopy(); }

internal static Record Renamed⁔(/*this*/ Record r, /*[8]*/ array<byte> n) {
    n = n.Clone();

    r.Name = n;
    return r;
}

internal static ж<uint32> KeyPointer⁔(/*this*/ ж<Record> Ꮡr) { return Ꮡr.ᏑKey.ΔInlineArray<uint32>().at<uint32>(1); }
internal static slice<uint32> KeySlice⁔(/*this*/ ж<Record> Ꮡr) { return Ꮡr.ᏑKey.ΔInlineSlice<uint32>()[1..3]; }
internal static ж<uint64> NameWord⁔(/*this*/ ж<Record> Ꮡr) { return Ꮡr.ᏑName.ΔInlineArray<byte>().Reinterpret<array<byte>, uint64>(); }
internal static bool SameKey⁔(/*this*/ ref Record r, Record other) { return r.Key == other.Key; }

public static Record Make(uint32 id, /*[4]*/ array<uint32> key, /*[8]*/ array<byte> name) {
    key = key.Clone();
    name = name.Clone();

    return new Record(Id: id, Key: key.Clone(), Name: name.Clone());
}

public static Record From(ж<Record> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    return new Record(r.Id + 1, r.Key, r.Name);
}

public static (/*[4]*/ array<uint32>, error) Split() {
    return (array<uint32>([9, 8, 7, 6]), default);
}

internal static error /*err*/ Fill⁔(/*this*/ ref Record r) {
    error err = default;

    (r.Key, err) = Split();
    return err;
}

public static /*[4]*/ array<uint32> Exchange(ж<Record> Ꮡa, ж<Record> Ꮡb, /*[4]*/ array<uint32> k) {
    k = k.Clone();
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    (a.Key, b.Key) = (b.Key, a.Key);
    (a.Key, var kᴛ1) = (k, a.Key.ΔCopy());
    k.Assign(kᴛ1);

    return k.Clone();
}

} // end sockaddr_package
