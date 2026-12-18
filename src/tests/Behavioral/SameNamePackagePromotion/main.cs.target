namespace go;

using fmt = fmt_package;
using metav1 = SameNamePackagePromotion.meta.v1_package;
using rbacv1 = SameNamePackagePromotion.rbac.v1_package;
using SameNamePackagePromotion.meta;

partial class main_package {

internal static partial void main() {
    ref var r = ref heap<rbacv1.Role>(new rbacv1.Role(TypeMeta: new metav1.TypeMeta(Kind: "Role", APIVersion: "rbac/v1"), ObjectMeta: new metav1.ObjectMeta(Name: "reader")), out var Ꮡr);
    Ꮡr.of(rbacv1.Role.ᏑObjectMeta).SetSelfLink("/roles/reader");
    Ꮡr.of(rbacv1.Role.ᏑObjectMeta).SetLabels(new map<@string, @string>{["tier"] = "read"});
    Ꮡr.of(rbacv1.Role.ᏑTypeMeta).SetKind("ClusterRole");
    var evalᴛ1 = Ꮡr.of(rbacv1.Role.ᏑObjectMeta).GetName();
    var evalᴛ2 = Ꮡr.of(rbacv1.Role.ᏑObjectMeta).GetSelfLink();
    var evalᴛ3 = Ꮡr.of(rbacv1.Role.ᏑObjectMeta).GetLabels();
    var evalᴛ4 = r.TypeMeta.GroupVersionKind();
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3["tier"], evalᴛ4);

    metav1.Object o = new v1_RoleжObject(Ꮡr);
    o.SetSelfLink("/roles/reader2");
    fmt.Println(o.GetName(), o.GetSelfLink(), r.SelfLink);

    var l = new rbacv1.RoleList(Items: [r]);
    l.ListMeta.SetResourceVersion("42");
    l.TypeMeta.SetKind("RoleList");
    fmt.Println(l.ListMeta.GetResourceVersion(), l.TypeMeta.GroupVersionKind(), len(l.Items));

    var b = new rbacv1.Binding(ObjectMeta: Ꮡ(new metav1.ObjectMeta(Name: "bind")), Subject: "alice");
    b.ObjectMeta.Value.SetName("binding");
    metav1.Object bo = new v1_BindingᴠObject(b);
    bo.SetSelfLink("/bindings/binding");
    fmt.Println(b.ObjectMeta.Value.GetName(), b.ObjectMeta.Value.GetSelfLink(), b.Subject);
}

} // end main_package
