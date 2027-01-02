namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using reflect = reflect_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using go.os;
using Δio = io_package;

partial class main_package {

partial struct quad /*[4]int32*/;


partial struct armsᴛ1 /*dyn*/ {
    internal @string name;
    internal Func<reflect.Type> typ;
    internal bool zero;
}
[GoLazy] partial class lazyᴛarms { internal static slice<armsᴛ1> arms = new armsᴛ1[]{
    new("a: New of TypeOf([2]quad{})", [GoFunc("init.func1")] () => reflect.TypeOf(new quad[]{}.array(2)), false),
    new("b: Zero of TypeOf([2]quad{})", [GoFunc("init.func2")] () => reflect.TypeOf(new quad[]{}.array(2)), true),
    new("c: New of ArrayOf(2, TypeOf(quad{}))", [GoFunc("init.func3")] () => reflect.ArrayOf(2, reflect.TypeOf(new quad(new int32[4].array()))), false),
    new("d: Zero of ArrayOf(2, TypeOf(quad{}))", [GoFunc("init.func4")] () => reflect.ArrayOf(2, reflect.TypeOf(new quad(new int32[4].array()))), true),
    new("e: New of TypeOf([][2]quad{{}}).Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func5")] () => reflect.TypeOf(GoReflect.WithElemDims(new array<quad>[]{new quad[]{}.array(2)}.slice(), 2, 4)).Elem(), false),
    new("f: Zero of TypeOf([][2]quad{{}}).Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func6")] () => reflect.TypeOf(GoReflect.WithElemDims(new array<quad>[]{new quad[]{}.array(2)}.slice(), 2, 4)).Elem(), true),
    new("g: New of TypeOf((*[2]quad)(nil)).Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func7")] () => reflect.TypeOf(ж<array<quad>>.NilBoxOfDims(2L, 4L)).Elem(), false),
    new("h: Zero of TypeOf((*[2]quad)(nil)).Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func8")] () => reflect.TypeOf(ж<array<quad>>.NilBoxOfDims(2L, 4L)).Elem(), true)
}.slice(); }

internal static partial void main() {
    @string arm = Δos.Getenv("SIZED_ARRAY_NAMED_ELEM_ARM"); if (arm != ""u8) {
        if (arm == "i"u8) {
            makeSlice();
            return;
        }
        foreach (var (_, a) in range(arms)) {
            if (a.name[..1] == arm) {
                child(a.typ(), a.zero);
            }
        }
        return;
    }

    foreach (var (_, a) in range(arms)) {
        parent(a.name);
    }
    parent("i: MakeSlice of TypeOf([]quad{}), length 2");
}

internal static void child(reflect.Type t, bool zero) {
    reflect.Value v = new(nil);
    if (zero) {
        v = reflect.Zero(t);
    } else {
        v = reflect.New(t).Elem();
    }
    fmt.Printf("type %v len %d elem lens %d %d\n"u8, v.Type(), v.Len(), v.Index(0).Len(), v.Index(1).Len());
    fmt.Printf("value %v\n"u8, v.Interface());
    if (zero) {
        return;
    }
    v.Index(1).Index(3).SetInt(7);
    var got = v.Interface()._<array<quad>>(2);
    fmt.Printf("after write %v, [1][3] = %d\n"u8, got, got[1][3]);
}

internal static void makeSlice() {
    var v = reflect.MakeSlice(reflect.TypeOf(GoReflect.WithElemDims(new quad[]{}.slice(), 4)), 2, 2);
    fmt.Printf("type %v len %d elem lens %d %d\n"u8, v.Type(), v.Len(), v.Index(0).Len(), v.Index(1).Len());
    v.Index(1).Index(3).SetInt(7);
    var got = v.Interface()._<slice<quad>>();
    fmt.Printf("after write %v, [1][3] = %d\n"u8, got, got[1][3]);
}

internal static void parent(@string name) {
    var cmd = exec.Command(Δos.Args[0]);
    cmd.Env = append(Δos.Environ(), "SIZED_ARRAY_NAMED_ELEM_ARM=" + name[..1]);
    ref var stdout = ref heap(new bytes.Buffer(), out var Ꮡstdout);
    ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
    cmd.Stdout = new bytes_BufferжWriter(Ꮡstdout);
    cmd.Stderr = new bytes_BufferжWriter(Ꮡstderr);
    var err = cmd.Run();

    nint code = 0;
    var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
        code = exit.Value.ProcessState.ExitCode();
    } else if (err != nil) {
        code = -1;
    }

    fmt.Println("== arm", name);
    foreach (var (_, line) in range(strings.Split(strings.TrimRight(Ꮡstdout.String(), "\n"), "\n"))) {
        if (line != ""u8) {
            fmt.Println("  stdout:", line);
        }
    }

    @string first = "";
    var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr)); if (scanner.Scan()) {
        first = scanner.Text();
    }
    fmt.Println("  stderr first line:", first);
    fmt.Println("  exit status:", code);
}

} // end main_package
