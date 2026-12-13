// HAND-WRITTEN PROBE (DESIGN-shape-witness-scout section 11): what the converter would add to x's <ShapeWitnesses>
// section, one Dyn witness per witness interface, beside IΔshapeOf<T>; and, at the bottom, golib's binder.
namespace go.WitnessCrossModule;

using System.Runtime.CompilerServices;

partial class x_package {

public readonly partial struct ObjectΔshapeDyn<T> : ObjectΔshape<T> { public static ж<@string> GetName(T self) => ObjectΔdyn<T>.GetName(self); }
public readonly partial struct namedΔshapeDyn<T> : namedΔshape<T> { public static ж<@string> GetName(T self) => namedΔdyn<T>.GetName(self); }

// One delegate per method of I, bound once per T, the first time a Dyn witness over T is called.
internal static class ObjectΔdyn<T> { internal static readonly Func<T, ж<@string>> GetName = ShapeDyn.Bind<T, Func<T, ж<@string>>>("GetName"); }
internal static class namedΔdyn<T> { internal static readonly Func<T, ж<@string>> GetName = ShapeDyn.Bind<T, Func<T, ж<@string>>>("GetName"); }

} // end x_package

// golib's part in a cut: T's method, from the generated method set of its element (go2cs-gen's IGoMethodSet).
internal static class ShapeDyn
{
    internal static TDelegate Bind<T, TDelegate>(string method) where TDelegate : Delegate
    {
        Type type = typeof(T);
        bool pointer = type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>);
        Type element = pointer ? type.GetGenericArguments()[0] : type;

        if (element.IsValueType && RuntimeHelpers.GetUninitializedObject(element) is IGoMethodSet set)
        {
            Delegate? arm = set.ᴛMethod(method, pointer, false, null);

            if (arm is TDelegate bound)
                return bound;

            Console.Error.WriteLine($"PROBE: {type} arm for {method} is {arm?.GetType().ToString() ?? "null"}");
        }

        throw panic($"{type} has no method {method} in its generated method set");
    }
}
