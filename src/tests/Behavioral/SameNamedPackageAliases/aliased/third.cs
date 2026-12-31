namespace go.SameNamedPackageAliases;

partial class aliased_package {

partial struct User {
}

internal static (Second, error) Use⁔(/*this*/ User _, Second k) { return (k + 1, default); }

} // end aliased_package
