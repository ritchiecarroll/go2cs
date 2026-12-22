namespace go.ForeignValueTypeConstraint.lib;

using @unsafe = unsafe_package;

partial class util_package {

internal static uintptr size<T>(T v) { return @unsafe.Sizeof(v); }

} // end util_package
