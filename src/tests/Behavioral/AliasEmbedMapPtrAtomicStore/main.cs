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

internal static @string describe(libꓸExtensionDescriptor d) {
    lib.ExtensionTypeDescriptor t = new extensionTypeDescriptorжExtensionTypeDescriptor(Ꮡ(new extensionTypeDescriptor(ExtensionDescriptor: d, kind: "ext")));
    lib.FieldDescriptor f = t;
    return fmt.Sprintf("%s %d %t %s %d"u8, t.Name(), t.Number(), t.IsExtension(), t.Kind(), f.Number() + t.Descriptor().Number());
}

partial struct extensionField {
    internal nint v;
}

partial struct extensionMap /*map[int32, extensionField]*/;

internal static nint Len(this ref extensionMap m) { return len(m); }

internal static nint grow(ж<map<int32, extensionField>> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    nint n = (((ж<extensionMap>)Ꮡp)).Len();
    (Ꮡp.Reinterpret<map<int32, extensionField>, extensionMap>()).ValueSlot = new extensionMap(new map<int32, extensionField>{[7] = new(v: 1), [8] = new(v: 2), [9] = new(v: 3)});
    return n * 10 + len(p);
}

internal static nint empty(ж<extensionMap> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    (Ꮡm.Reinterpret<extensionMap, map<int32, extensionField>>()).ValueSlot = default;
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

internal static void store(this ж<messageState> Ꮡms, ж<messageInfo> Ꮡmi) {
    ref var mi = ref Ꮡmi.DerefOrNull();

    atomic.StorePointer(Ꮡms.ᏑatomicMessageInfo, mi);
}

internal static void main() {
    fmt.Println("embed:", describe(new lib.Field(N: 4, Text: "fext")));

    ref var m = ref heap<map<int32, extensionField>>(new map<int32, extensionField>{[1] = new(v: 2), [3] = new(v: 4)}, out var Ꮡm);
    fmt.Println("grow:", grow(Ꮡm), len(m), m[8].v);
    ref var em = ref heap<extensionMap>(new extensionMap(new map<int32, extensionField>{[1] = new(v: 1)}), out var Ꮡem);
    fmt.Println("empty:", empty(Ꮡem), em == nil);

    ref var ms = ref heap(new messageState(), out var Ꮡms);
    var mi = Ꮡ(new messageInfo(name: "mi"));
    Ꮡms.store(mi);
    var evalᴛ1 = Ꮡms.load();
    var evalᴛ2 = Ꮡms.load();
    fmt.Println("store:", evalᴛ1.name, evalᴛ2 == mi);
}

} // end main_package
