namespace go.ZeroSizeEmbedOfOtherPackage.option;

partial class adapter_package {

partial struct Settings {
    public slice<@string> Applied;
}

partial struct Embeddable {
}

internal static void Apply⁔(/*this*/ ref Embeddable _, ж<Settings> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    s.Applied = append(s.Applied, (@string)"adapter");
}

internal static @string Kind⁔(/*this*/ Embeddable _) { return "embeddable"; }

} // end adapter_package
