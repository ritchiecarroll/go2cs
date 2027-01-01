global using plainMap = go.map<int, go.main_package.extensionField>;

namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using lib = AliasEmbedMapPtrAtomicStore.lib_package;
using AliasEmbedMapPtrAtomicStore;
using sync;

partial class main_package {

partial struct extensionTypeDescriptor {
    /*embed*/ public libꓸExtensionDescriptor ExtensionDescriptor;
    internal @string kind;
}

internal static @string Kind(this ref extensionTypeDescriptor x) { return x.kind; }
internal static libꓸExtensionDescriptor Descriptor(this ref extensionTypeDescriptor x) { return x.ExtensionDescriptor; }

internal static partial @string describe(libꓸExtensionDescriptor d) {
    lib.ExtensionTypeDescriptor t = new extensionTypeDescriptorжExtensionTypeDescriptor(Ꮡ(new extensionTypeDescriptor(ExtensionDescriptor: d, kind: "ext")));
    lib.FieldDescriptor f = t;
    return fmt.Sprintf("%s %d %t %s %d"u8, t.Name(), t.Number(), t.IsExtension(), t.Kind(), f.Number() + t.Descriptor().Number());
}

partial struct innerDesc {
    /*embed*/ public libꓸExtensionDescriptor ExtensionDescriptor;
}

partial struct outerDesc {
    /*embed*/ internal innerDesc innerDesc;
}

internal static partial @string describeDeep(libꓸExtensionDescriptor d) {
    lib.FieldDescriptor f = new outerDescжFieldDescriptor(Ꮡ(new outerDesc(new innerDesc(d))));
    return fmt.Sprintf("%s %d %t"u8, f.Name(), f.Number(), f.IsExtension());
}

partial struct pointerDesc {
    /*embed*/ internal ж<innerDesc> innerDesc;
    internal nint more;
}

partial struct belowPointerDesc {
    /*embed*/ internal pointerDesc pointerDesc;
}

internal static partial @string describeThroughPointer(libꓸExtensionDescriptor d) {
    var p = Ꮡ(new pointerDesc(Ꮡ(new innerDesc(d)), 1));
    var forms = array<lib.FieldDescriptor>([new pointerDescжFieldDescriptor(p), p.Value, new belowPointerDesc(p.Value), new belowPointerDescжFieldDescriptor(Ꮡ(new belowPointerDesc(p.Value)))]);
    p.ExtensionDescriptor = new lib.Field(N: d.Number() + 1, Text: "set");
    @string s = "";
    foreach (var (_, f) in range(forms.ΔRangeSnapshot())) {
        s += fmt.Sprint(f.Name(), f.Number(), " ");
    }
    return s;
}

partial struct extensionField {
    internal nint v;
}

partial struct extensionMap /*map[int32, extensionField]*/;

internal static nint Len(this ref extensionMap m) { return len(m); }

internal static nint grow(ж<map<int32, extensionField>> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    nint n = (Ꮡp.Reinterpret<map<int32, extensionField>, extensionMap>()).Len();
    (Ꮡp.Reinterpret<map<int32, extensionField>, extensionMap>()).ValueSlot = new extensionMap(new map<int32, extensionField>{[7] = new(v: 1), [8] = new(v: 2), [9] = new(v: 3)});
    return n * 10 + len(p);
}

internal static nint empty(ж<extensionMap> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    (Ꮡm.Reinterpret<extensionMap, map<int32, extensionField>>()).ValueSlot = default;
    return len(m);
}

internal static nint viaAlias(ж<extensionMap> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    var q = Ꮡm.Reinterpret<extensionMap, plainMap>();
    q.ValueSlot = new plainMap{[2] = new(v: 3), [4] = new(v: 5)};
    return len(m);
}

partial struct messageInfo {
    internal @string name;
}

partial struct messageState {
    internal ж<messageInfo> atomicMessageInfo;
}

internal static ж<messageInfo> load(this ж<messageState> Ꮡms) {
    return @unsafe.Pointer.To<messageInfo>(atomic.LoadPointer(Ꮡms.ᏑatomicMessageInfo));
}

internal static void store(this ж<messageState> Ꮡms, ж<messageInfo> mi) {
    atomic.StorePointer(Ꮡms.ᏑatomicMessageInfo, mi);
}

internal static void storeParen(this ж<messageState> Ꮡms, ж<messageInfo> mi) {
    atomic.StorePointer(Ꮡms.ᏑatomicMessageInfo, mi);
}

internal static void publish(this ж<messageInfo> Ꮡmi, ж<messageState> ms) {
    atomic.StorePointer(ms.ᏑatomicMessageInfo, Ꮡmi);
}

internal static void main() {
    fmt.Println("embed:", describe(new lib.Field(N: 4, Text: "fext")));
    fmt.Println("through a pointer embed:", describeThroughPointer(new lib.Field(N: 5, Text: "deep")));
    fmt.Println("embed deep:", describeDeep(new lib.Field(N: 6, Text: "deep")));

    ref var m = ref heap<map<int32, extensionField>>(new map<int32, extensionField>{[1] = new(v: 2), [3] = new(v: 4)}, out var Ꮡm);
    fmt.Println("grow:", grow(Ꮡm), len(m), m[8].v);
    ref var em = ref heap<extensionMap>(new extensionMap(new map<int32, extensionField>{[1] = new(v: 1)}), out var Ꮡem);
    fmt.Println("empty:", empty(Ꮡem), em == nil);
    ref var am = ref heap<extensionMap>(new extensionMap(new map<int32, extensionField>{[1] = new(v: 1)}), out var Ꮡam);
    fmt.Println("alias:", viaAlias(Ꮡam), am[4].v);

    ref var ms = ref heap(new messageState(), out var Ꮡms);
    var mi = Ꮡ(new messageInfo(name: "mi"));
    Ꮡms.store(mi);
    var evalᴛ1 = Ꮡms.load();
    var evalᴛ2 = Ꮡms.load();
    fmt.Println("store:", evalᴛ1.name, evalᴛ2 == mi);
    var mp = Ꮡ(new messageInfo(name: "paren"));
    Ꮡms.storeParen(mp);
    var evalᴛ3 = Ꮡms.load();
    var evalᴛ4 = Ꮡms.load();
    fmt.Println("store paren:", evalᴛ3.name, evalᴛ4 == mp);
    var pub = Ꮡ(new messageInfo(name: "pub"));
    pub.publish(Ꮡms);
    var evalᴛ5 = Ꮡms.load();
    var evalᴛ6 = Ꮡms.load();
    fmt.Println("publish:", evalᴛ5.name, evalᴛ6 == pub);
}

} // end main_package
