namespace go.SameNamePackagePromotion.rbac;

using metav1 = go.SameNamePackagePromotion.meta.v1_package;
using v1 = go.SameNamePackagePromotion.meta.v1_package;

partial class v1_package {

partial struct Role {
    /*embed*/ public go.SameNamePackagePromotion.meta.v1_package.TypeMeta TypeMeta;
    /*embed*/ public go.SameNamePackagePromotion.meta.v1_package.ObjectMeta ObjectMeta;
    public slice<@string> Rules;
}

partial struct RoleList {
    /*embed*/ public go.SameNamePackagePromotion.meta.v1_package.TypeMeta TypeMeta;
    /*embed*/ public go.SameNamePackagePromotion.meta.v1_package.ListMeta ListMeta;
    public slice<Role> Items;
}

partial struct Binding {
    /*embed*/ public ж<go.SameNamePackagePromotion.meta.v1_package.ObjectMeta> ObjectMeta;
    public @string Subject;
}

} // end v1_package
