namespace go.go.namedunsafeptr;

using @unsafe = unsafe_package;

partial class spl_package {

partial struct Ptr /*global::go.unsafe_package.Pointer*/;

internal static array<Ptr> kept = new(2);

public static nint ReadInt(Ptr p, nint add) {
    return ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)p) + add;
}

public static void Keep(nint slot, Ptr p) { kept[slot] = p; }

public static nint ReadKept(nint slot) { return ReadInt(kept[slot], 0); }

} // end spl_package
