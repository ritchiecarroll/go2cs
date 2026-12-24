namespace go.NearerNamespaceRoot;

using meta = go.NearerNamespaceRoot.meta_package;
using go.NearerNamespaceRoot;

partial class defaults_package {

public static readonly ж<meta.GroupVersion> ᏑVersion = new StaticBox<meta.GroupVersion>(new meta.GroupVersion(Group: "apps", Version: "v1"));
public static ref meta.GroupVersion Version => ref ((StaticBox<meta.GroupVersion>)ᏑVersion).ValueSlot;

public static ж<meta.Meta> Owner() { return Ꮡ(new meta.Meta(Name: "owner")); }

} // end defaults_package
