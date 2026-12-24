namespace go.ReflectStructOfUnexported;

using reflect = reflect_package;

partial class other_package {

partial struct secret /*[2]@string*/;

public static reflect.Type Type() { return reflect.TypeFor<map<@string, ж<secret>>>(); }

} // end other_package
