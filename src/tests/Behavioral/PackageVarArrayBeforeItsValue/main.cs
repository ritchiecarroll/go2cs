global using words = go.array<go.@string>;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Doer {
    nint Do();
}

partial struct reader {
    internal @string name;
    internal Func<any> read;
}

internal static nint /*result*/ Do(this reader r) { nint result = default; GoFrame ᒐ = default; try {
    var rʗ1 = r;
    defer([GoFunc("reader.Do.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(rʗ1.name, "panic:", e);
            result = -1;
        }
    }, ref ᒐ);

    fmt.Println(r.name, r.read());
    result = 1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return result; }

internal static partial nint run(Doer d) { return d.Do(); }

internal static partial nint wait(Func<nint> f) {
    var d = new channel<nint>(0);
    var dʗ1 = d;
    goǃ([GoFunc("wait.func1")] () => {
        dʗ1.ᐸꟷ(f());
    });
    return ᐸꟷ(d);
}

partial struct record_B /*dyn*/ {
    public array<@string> C = new(2);
}

partial struct Δrecord {
    public nint N;
    public array<nint> A = new(2);
    public record_B B;
}

partial struct named /*[2]nint*/;

internal static nint Sum(this named n) {
    n = n.Clone();

    return n[0] + n[1];
}

partial struct embeds {
    /*embed*/ internal ж<inner> inner;
    public array<nint> A = new(2);
}

partial struct inner {
    internal nint k;
}

internal static (/*[2]*/ array<nint>, map<@string, nint>) two() { return (array<nint>([1, 2]), new map<@string, nint>{["a"] = 1}); }

internal static (/*[2][2]*/ array<array<nint>>, Δrecord, error) three() { return (new array<nint>[]{array<nint>(2, [1])}.array(2, () => new(2)), new Δrecord(N: 1), default); }

internal static nint started;
internal static void initᴛstarted() { started = wait([GoFunc("init.func1")] () => 5); }

partial struct buffers {
}

internal static nint Do(this buffers _) { return copy(buffer[..], "ab"u8); }

internal static nint copied;
internal static void initᴛcopied() { copied = run(new buffers()); }
internal static array<byte> zeros = new(4);
internal static array<byte> buffer = new array<byte>(4);
internal static void initᴛbuffer() { buffer = zeros.Clone(); }

partial struct tables {
    internal @string name;
}

internal static nint Do(this tables r) {
    return new reader(r.name, [GoFunc("tables.Do.func1")] () => (nint)lower[(rune)'x'] + len(lower)).Do();
}

internal static nint looked;
internal static void initᴛlooked() { looked = run(new tables("table")); }
internal static array<byte> table = new(256);
internal static array<byte> lower = new array<byte>(256);
internal static void initᴛlower() { lower = table.Clone(); }

partial struct records {
    internal @string name;
}

internal static nint Do(this records r) {
    return new reader(r.name, [GoFunc("records.Do.func1")] () => fmt.Sprint(second, second.A[1], len(second.B.C), second == new Δrecord())
    ).Do();
}

internal static nint beforeRecord;
internal static void initᴛbeforeRecord() { beforeRecord = run(new records("record")); }
internal static Δrecord first = new();
internal static Δrecord second = new Δrecord();
internal static void initᴛsecond() { second = first.ΔClone(); }

partial struct nameds {
    internal @string name;
}

internal static nint Do(this nameds r) {
    return new reader(r.name, [GoFunc("nameds.Do.func1")] () => {
        var evalᴛ1 = name2.Sum();
        var evalᴛ2 = list[0].Sum();
        return fmt.Sprint(evalᴛ1, name2.Clone(), grid2.Clone(), grid2[1][1], list.Clone(), evalᴛ2, plain == new nint[]{}.array(2), text.Clone(), len(text[2]), embed.A[1], embed.inner == nil);
    }
    ).Do();
}

internal static nint beforeNamed;
internal static void initᴛbeforeNamed() { beforeNamed = run(new nameds("named")); }
internal static named name1;
internal static named name2;
internal static void initᴛname2() { name2 = name1.Clone(); }
internal static array<array<nint>> grid1 = new(2, () => new(2));
internal static array<array<nint>> grid2 = new array<array<nint>>(2, () => new(2));
internal static void initᴛgrid2() { grid2 = grid1.Clone(); }
internal static array<named> list = new array<named>(1);
internal static void initᴛlist() { list = new named[]{name1.Clone()}.array(); }
internal static array<nint> plain = new array<nint>(2);
internal static void initᴛplain() { plain = ((array<nint>)name1).Clone(); }
internal static words text1 = new(3);
internal static words text = new words(3);
internal static void initᴛtext() { text = text1.Clone(); }
internal static embeds embed1 = new(nil);
internal static embeds embed = new embeds(nil);
internal static void initᴛembed() { embed = embed1.ΔClone(); }

partial struct pointers {
    internal @string name;
}

internal static nint Do(this pointers r) {
    return new reader(r.name, [GoFunc("pointers.Do.func1")] () => {
        pointer.Value.A[1]++;
        return fmt.Sprint((~pointer).A, element.Value[1], /* len(element) */ (nint)2, all[0].Value);
    }
    ).Do();
}

internal static nint beforePointer;
internal static void initᴛbeforePointer() { beforePointer = run(new pointers("pointer")); }
partial struct target1ᴛ1 /*dyn*/ {
    public array<nint> A = new(2);
}
internal static readonly ж<target1ᴛ1> Ꮡtarget1 = new StaticBox<target1ᴛ1>(new target1ᴛ1());
internal static ref target1ᴛ1 target1 => ref ((StaticBox<target1ᴛ1>)Ꮡtarget1).ValueSlot;
internal static readonly ж<target1ᴛ1> Ꮡtarget = new StaticBox<target1ᴛ1>(new target1ᴛ1());
internal static ref target1ᴛ1 target => ref ((StaticBox<target1ᴛ1>)Ꮡtarget).ValueSlot;
internal static void initᴛtarget() { target = target1.ΔClone(); }
internal static ж<target1ᴛ1> pointer = Ꮡtarget;
internal static ж<array<nint>> element = Ꮡtarget.of(target1ᴛ1.ᏑA);
internal static slice<ж<target1ᴛ1>> all = [Ꮡtarget, Ꮡtarget1];

partial struct tuples {
    internal @string name;
}

internal static nint Do(this tuples r) {
    return new reader(r.name, [GoFunc("tuples.Do.func1")] () => {
        pair[1] += 3;
        var cell = Ꮡcells.at<array<nint>>(1);
        cell.Value[0]++;
        return fmt.Sprint(pair, len(index), cells, rec.A, rec.B.C[1] == "");
    }
    ).Do();
}

internal static nint beforeTuple;
internal static void initᴛbeforeTuple() { beforeTuple = run(new tuples("tuple")); }
internal static array<nint> pair = new array<nint>(2);
internal static map<@string, nint> index;
internal static void initᴛpair() { var tupleᴛ1ʗ = two(); pair = tupleᴛ1ʗ.Item1; index = tupleᴛ1ʗ.Item2; }
internal static readonly ж<array<array<nint>>> Ꮡcells = new StaticBox<array<array<nint>>>(new array<array<nint>>(2, () => new(2)));
internal static ref array<array<nint>> cells => ref ((StaticBox<array<array<nint>>>)Ꮡcells).ValueSlot;
internal static Δrecord rec = new Δrecord();
internal static void initᴛcells() { var tupleᴛ2ʗ = three(); cells = tupleᴛ2ʗ.Item1; rec = tupleᴛ2ʗ.Item2; }

internal static void main() {
    fmt.Println(started, copied, looked, beforeRecord, beforeNamed, beforePointer, beforeTuple);
    run(new records("record"));
    run(new nameds("named"));
    run(new pointers("pointer"));
    run(new tuples("tuple"));
    (buffer[0], lower[(rune)'x'], second.A[0], target.A[0]) = ((byte)'z', 1, 2, 9);
    fmt.Println((@string)(buffer[..1]), zeros, table[(rune)'x'], first.A, pointer.Value, element.Value, all[0].Value);
}

} // end main_package
