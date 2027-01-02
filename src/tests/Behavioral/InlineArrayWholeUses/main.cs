namespace go;

using bytes = bytes_package;
using binary = encoding.binary_package;
using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using kept = InlineArrayWholeUses.kept_package;
using sockaddr = InlineArrayWholeUses.sockaddr_package;
using views = InlineArrayWholeUses.views_package;
using InlineArrayWholeUses;
using System.Runtime.InteropServices;
using encoding;
using go.arrays;
using go.golib;
using Δio = io_package;

partial class main_package {

[global::go.golib.GoInlineLayout(Size = 16, Align = 4), StructLayout(LayoutKind.Explicit, Size = 16)] public partial struct packet {
    [FieldOffset(0)] public uint16 Kind;
    [FieldOffset(2)] public array6<byte> Mac;
    [FieldOffset(8)] public array2<uint32> Seq;
}

internal static ж<packet> packetAt(slice<byte> b) {
    return Ꮡ(b, 0).Reinterpret<byte, packet>();
}

internal static readonly ж<packet> Ꮡlast = new StaticBox<packet>(new packet());
internal static ref packet last => ref ((StaticBox<packet>)Ꮡlast).ValueSlot;

internal static slice<byte> masked(this packet pʗp) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    var m = Ꮡp.ᏑMac.ΔInlineSlice<byte>()[..];
    m[0] = 0xff;

    return m;
}

internal static void zero(ref byte b) { b = 0; }

internal static uint32 sum(/*[2]*/ array<uint32> a) {
    a = a.Clone();

    a[0] += a[1];
    return a[0];
}

internal static void sockets() {
    ref var rsa = ref heap(new sockaddr.RawAny(), out var Ꮡrsa);

    var @in = Ꮡ(new sockaddr.Inet4(Port: 8080, Addr: array<byte>([127, 0, 0, 1])));
    var (p, n) = @in.Raw();
    sockaddr.Receive(Ꮡrsa, p, n);
    var @out = sockaddr.Decode(Ꮡrsa)._<ж<sockaddr.Inet4>>();
    fmt.Println(@out.Port, @out.Addr, n);

    var name = append(slice<byte>([sockaddr.FamilyUnix, 0]), ((@string)"/run/x.sock\x00").ꓸꓸꓸ);
    sockaddr.Receive(Ꮡrsa, @unsafe.Pointer.FromPinnedBox(Ꮡ(name, 0)), (uint32)len(name));
    fmt.Println(sockaddr.Decode(Ꮡrsa)._<ж<sockaddr.Unix>>().Name);

    var @abstract = append(slice<byte>([sockaddr.FamilyUnix, 0]), ((@string)"\x00hidden\x00").ꓸꓸꓸ);
    sockaddr.Receive(Ꮡrsa, @unsafe.Pointer.FromPinnedBox(Ꮡ(@abstract, 0)), (uint32)len(@abstract));
    fmt.Println(sockaddr.Decode(Ꮡrsa)._<ж<sockaddr.Unix>>().Name, rsa.Addr.Data[0]);

    var service = Ꮡ(new sockaddr.Service(Id: 7, Name: "print"));
    (p, n) = service.Raw();
    sockaddr.Receive(Ꮡrsa, p, n);
    var named = sockaddr.Decode(Ꮡrsa)._<ж<sockaddr.Service>>();
    fmt.Println(named.Id, named.Name, n);
    var (ᴛ1, ᴛ2) = service.Rename((@string)"xy");
    fmt.Println(ᴛ1, ᴛ2);

    var request = sockaddr.NewRequest("eth0");
    var held = request.Name();
    held[3] = (byte)'1';
    var evalᴛ1 = request.Name();
    var evalᴛ2 = request.Word();
    fmt.Println((@string)evalᴛ1, evalᴛ2);
    request.Clear();
    fmt.Println(held, request.Word());
}

internal static void privileges() {
    var b = new slice<byte>(4 + 2 * 12);
    b[0] = 2;

    foreach (var i in range(6)) {
        b[4 + 4 * i] = (byte)(10 + i);
    }

    var p = sockaddr.View(b);
    var all = p.All();
    fmt.Println(p.Count, all, p.Value);

    all[1].Attr = 0x0102;
    var q = p.ᏑFirst.ΔInlineArray<sockaddr.Luid>().at<sockaddr.Luid>(0);
    q.High = 77;
    fmt.Println(b[8], b[24], b[25], p.First[0].High);
}

internal static void records() {
    ref var r = ref heap<sockaddr.Record>(sockaddr.Make(1, array<uint32>([1, 2, 3, 4]), array<byte>(8, [(byte)'a', (byte)'b'])), out var Ꮡr);
    ref var c = ref heap<sockaddr.Record>(r, out var Ꮡc);
    r.SetKey(array<uint32>([5, 6, 7, 8]));
    var k = r.GetKey();
    k[0] = 100;
    var evalᴛ1 = r.SameKey(c);
    fmt.Println(r, c, k.Clone(), evalᴛ1);

    Ꮡr.KeyPointer().Value = 60;
    Ꮡr.KeySlice()[1] = 70;
    Ꮡr.NameWord().Value |= ((uint64)0x7a << 56);
    var evalᴛ2 = sockaddr.Bytes(Ꮡr);
    var evalᴛ3 = Ꮡr.KeySlice();
    var evalᴛ4 = len(evalᴛ3);
    var evalᴛ5 = Ꮡr.KeySlice();
    fmt.Println(r.Key.ΔCopy(), r.Name.ΔCopy(), evalᴛ2[8], evalᴛ4, cap(evalᴛ5));

    var other = sockaddr.From(Ꮡr);
    var renamed = other.Renamed(array<byte>(8, [(byte)'n']));
    fmt.Println(other, renamed.Name.ΔCopy(), r.SameKey(other));

    var err = r.Fill();
    fmt.Println(err, r.Key.ΔCopy());
    fmt.Println(sockaddr.Exchange(Ꮡr, Ꮡc, array<uint32>([0, 0, 0, 1])), r.Key.ΔCopy(), c.Key.ΔCopy());
}

internal static void importer() {
    sockaddr.Record r = new();

    var key = array<uint32>([4, 3, 2, 1]);
    r.Key = key;
    key[0] = 0;
    fmt.Println(r.Key.ΔCopy(), r.Key.ΔCopy() == key);

    (r.Key, r.Name) = (key, new array8<byte>(1));
    error err = default;
    (r.Key, err) = sockaddr.Split();
    fmt.Println(r, err);

    ref var s = ref heap<sockaddr.Record>(new sockaddr.Record(Key: key.Clone(), Name: r.Name), out var Ꮡs);
    (s.Key, r.Key) = (r.Key, s.Key);
    fmt.Println(s, r);

    var p = Ꮡs.ᏑKey.ΔInlineArray<uint32>().at<uint32>(2);
    p.Value = 55;
    var word = @unsafe.ArrayPointer<uint32>.Of(Ꮡs.ᏑKey.ΔInlineArray<uint32>(), 2);
    word.ElementRef(1) = 44;
    var window = Ꮡs.ᏑKey.ΔInlineSlice<uint32>()[1..];
    window[2] = 66;
    fmt.Println(s.Key.ΔCopy(), window, p == Ꮡs.ᏑKey.ΔInlineArray<uint32>().at<uint32>(2), p == Ꮡs.ᏑKey.ΔInlineArray<uint32>().at<uint32>(1));
}

partial struct capture {
    public @string Name;
    public packet Pkt;
}

internal static partial void reflected() {
    ref var pk = ref heap<packet>(new packet(Kind: 7, Mac: new array6<byte>(1, 2, 3, 4, 5, 6), Seq: new array2<uint32>(8, 9)), out var Ꮡpk);
    fmt.Printf("%v %+v %#v %x\n"u8, pk, Ꮡpk, pk, pk);

    var v = reflect.ValueOf(pk);
    fmt.Println(v.Field(1).Type(), AreEqual(v.Field(1).Type(), reflect.TypeOf(new byte[]{}.array(6))), v.Field(1).Len(), v.Field(1).Index(2), v.Field(1).CanAddr());
    fmt.Println(v.Field(2).Interface()._<array<uint32>>(2)[1], v.Type().Field(1).Type, v.Type().Field(2).Offset);

    var e = reflect.ValueOf(Ꮡpk).Elem();
    e.Field(1).Index(0).SetUint(100);
    e.Field(2).Set(reflect.ValueOf(array<uint32>([10, 11])));
    copy(e.Field(1).Bytes()[4..], "z"u8);
    e.Field(2).Slice(1, 2).Index(0).SetUint(12);
    copy(e.Field(1).Addr().Interface()._<ж<array<byte>>>(6).slice(), slice<byte>([1, 0, 0, 0, 0, pk.Mac[4]]));
    e.Field(2).Index(0).Addr().Interface()._<ж<uint32>>().Value += 5;
    var evalᴛ1 = reflect.DeepEqual(pk, last);
    var evalᴛ2 = e.Field(1);
    var evalᴛ3 = evalᴛ2.IsZero();
    fmt.Println(pk, evalᴛ1, evalᴛ3);

    ref var c = ref heap<capture>(new capture("c", pk), out var Ꮡc);
    var h = reflect.ValueOf(Ꮡc).Elem().Field(1);
    h.Field(1).Index(1).SetUint(33);
    h.Field(2).Set(reflect.Zero(h.Field(2).Type()));
    var seq = h.Field(2).Index(1).Addr().Interface()._<ж<uint32>>();
    seq.Value = 6;
    fmt.Printf("%v %+v %v\n"u8, c, Ꮡc, seq.Value);

    ref var @out = ref heap(new bytes.Buffer(), out var Ꮡout);
    fmt.Println(binary.Write(new bytes_BufferжWriter(Ꮡout), binary.BigEndian, Ꮡpk), @out.Bytes());

    ref var back = ref heap(new packet(), out var Ꮡback);
    fmt.Println(binary.Read(new bytes_BufferжReader(Ꮡout), binary.BigEndian, Ꮡback), back == pk, back);
}

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct grid_E /*dyn*/ {
    [FieldOffset(0)] public int32 G;
    [FieldOffset(4)] public int32 K;
}

[global::go.golib.GoInlineLayout(Size = 40, Align = 4), StructLayout(LayoutKind.Explicit, Size = 40)] partial struct grid {
    [FieldOffset(0)] [GoInlineArrayNamed<array<array<int32>>>] public array2<array3<int32>> M;
    [FieldOffset(24)] public array2<grid_E> E;
}

internal static partial void nested() {
    var b = new slice<int32>(10);

    foreach (var i in range(len(b))) {
        b[i] = (int32)i;
    }

    var g = Ꮡ(b, 0).Reinterpret<int32, grid>();
    var boxed = (any)g.M[1].ΔCopy();
    var row = g.M[1].ΔCopy();
    row[0] = 100;
    g.M[0] = row;
    g.M[1][2] = 77;
    fmt.Println(boxed, row.Clone(), g.M[0].ΔCopy(), b, g.M[1].ΔCopy() == row, g.M[0] == new array3<int32>(100, 4, 5));
    var evalᴛ1 = reflect.TypeOf(g.Value);
    var evalᴛ2 = evalᴛ1.Field(0);
    fmt.Println(g.E.ΔCopy(), g.Value, g.M.ΔSelect(static Δe1 => Δe1.ΔCopy()), evalᴛ2.Type);
}

internal static void main() {
    sockets();
    nested();
    reflected();
    privileges();
    records();
    importer();
    stepped();
    pointers();
    distances();
    places();
    offsets();
    spellings();
    views.Run();
    kept.Run();

    var b = slice<byte>([1, 0, 2, 3, 4, 5, 6, 7, 1, 0, 0, 0, 2, 0, 0, 0]);
    var pk = packetAt(b);
    ref var mac = ref heap<array<byte>>(pk.Mac.ΔCopy(), out var Ꮡmac);
    last = pk.Value;
    zero(ref (pk.ᏑMac.ΔInlineArray<byte>().at<byte>(1)).DerefOrNull());
    zero(ref last.Mac[2]);
    var evalᴛ1 = sum(pk.Seq.ΔCopy());
    fmt.Println(mac.Clone(), pk.Mac.ΔCopy(), last.Mac.ΔCopy(), b[3], evalᴛ1, pk.Seq.ΔCopy());

    fmt.Println(last.masked(), last.Mac.ΔCopy());

    var seq = Ꮡlast.ᏑSeq.ΔInlineSlice<uint32>()[..];
    seq[1] = 9;
    last.Seq[0]++;
    fmt.Println(last.Seq.ΔCopy(), pk.Seq == last.Seq, pk.Seq == new array2<uint32>(1, 2));

    ref var local = ref heap<packet>(new packet(Kind: 3, Mac: mac.Clone(), Seq: pk.Seq), out var Ꮡlocal);
    var first = Ꮡlocal.ᏑMac.ΔInlineArray<byte>().at<byte>(0);
    first.Value = 200;
    var saved = local;
    first.Value = 201;
    (local.Mac, saved.Mac) = (saved.Mac, local.Mac);
    fmt.Println(local, saved, first.Value);

    var byMac = GoReflect.WithMapKeyDims(new map<array<byte>, @string>{[mac.Clone()] = "known"}, 6);
    fmt.Println(byMac[mac], byMac[pk.Mac.ΔCopy()] == "", AreEqual(((any)pk.Seq.ΔCopy()), ((any)array<uint32>([1, 2]))));

    var macʗ1 = mac;
    var pkʗ1 = pk;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        nint i = len(macʗ1);
        zero(ref (pkʗ1.ᏑMac.ΔInlineArray<byte>().at<byte>(i)).DerefOrNull());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
