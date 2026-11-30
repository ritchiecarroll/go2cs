namespace go;

using fmt = fmt_package;

partial class main_package {

internal static slice<T> asSlice<T>(any v) {
    switch (v.type()) {
    case array<T> a when a.Length == 0: {
        return [];
    }
    case array<T> a when a.Length == 1: {
        return [a[0]];
    }
    case array<T> a when a.Length == 2: {
        return [a[0], a[1]];
    }
    case array<T> a when a.Length == 3: {
        return [a[0], a[1], a[2]];
    }}

    return default;
}

internal static @string kind(any v) {
    switch (v.type()) {
    case array<nint> ᴛ0 when ᴛ0.Length == 2: {
        return "two";
    }
    case array<nint> ᴛ0 when ᴛ0.Length == 3: {
        return "three";
    }
    case slice<nint>: {
        return "slice";
    }
    case array<nint> ᴛ0 when ᴛ0.Length == 4:
    case array<nint> ᴛ1 when ᴛ1.Length == 5: {
        return "four or five";
    }}

    return "other";
}

internal static void main() {
    fmt.Println(asSlice<nint>(new nint[]{}.array()), asSlice<nint>(array<nint>([7])), asSlice<@string>(array<@string>(["a", "b"])), asSlice<nint>(array<nint>([1, 2, 3])), asSlice<nint>(new nint[]{}.array(4)) == nil);
    fmt.Println(kind(new nint[]{}.array(2)), kind(new nint[]{}.array(3)), kind(slice<nint>([1])), kind(new nint[]{}.array(4)), kind(new nint[]{}.array(5)), kind(new nint[]{}.array(6)));
}

} // end main_package
