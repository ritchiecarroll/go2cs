# Hunt programs: Generics

Go programs from the P2 generics hunt of 2026-11-30, kept as regression cover, the matching ones too. Each was built
with `go build` and run, then converted by go2cs at master `4e3850f0b8`, built at Debug for linux/amd64 and run;
stdout and the exit code were compared. The base column is that comparison. A finding id names the entry in P2's hunt
report to COORD (2026-11-30T21:44:32Z and its addendum); `-` is a shape that matched and is kept as cover.

Command, for a program `<name>.go` (each is a single-file `package main`):

```
mkdir <name> && cp <name>.go <name>/main.go && printf 'module go2cs/<name>\n\ngo 1.26\n' > <name>/go.mod
(cd <name> && go build -o gobin . && ./gobin > go.out; echo $?)
go2cs -go2cspath <repo>/src <name> <name>
(cd <name> && dotnet build -c Debug -p:GoTargetOS=linux -p:go2csPath=<repo>/src/ && dotnet bin/Debug/net10.0/<name>.dll > cs.out; echo $?)
cmp <name>/go.out <name>/cs.out
```

MATCH means stdout and the exit code agreed. DIFF gives both exit codes; when they are equal, stdout differed.
COMPILE-FAIL counts the C# errors by code; TRANSPILE-FAIL means go2cs refused the program.

Findings:

| Id | Shape | Note |
|---|---|---|
| 1 | type switch `case T:` with T instantiated as an interface answers false (silent wrong) | the comma-ok `x.(T)` matches |
| 2 | an exported generic in package main building a zero value of an unnamed array type argument panics | lower-case matches |
| 3a | a field named like its type parameter, or promoted to that name (CS0102) | |
| 3b | a conversion into a numeric type parameter (CS0030) | |
| 3c | a generic type with pointer-receiver methods assigned to an interface (CS1929) | |
| 3d | a method expression on a type parameter (CS0452) | |
| 3e | `interface{ comparable; Key() string }` as a map key in the body (CS0315) | |
| 3f | a pointer type written through an alias, generic or not (CS1061) | matched on claude/p1-pointer-alias-reads |
| K1 | a constraint with a method and a type term (CS0535) | known: c1's Known issues entry 312ff3ddfc |
| K2 | `PT interface{ *T; Init(); Inc() }`, refused at transpile with GO2CS2005 | known: ruling 3a |

`L03InferFuncArg` is not valid Go (`go build` reports the inference error); it is kept as written, since the hunt counted it.

| Program | Exercises | Finding | Base `4e3850f0b8` |
|---|---|---|---|
| [`G01ConstraintMethods`](G01ConstraintMethods.go) | constraint methods | K1 | COMPILE-FAIL CS0246 x12 CS0305 x2 CS0535 x42 |
| [`G02EmbedGeneric`](G02EmbedGeneric.go) | embed generic | 3a | COMPILE-FAIL CS0102 x1 |
| [`G03MethodsInstantiated`](G03MethodsInstantiated.go) | methods instantiated | - | MATCH rc 0 |
| [`G04GenericAlias`](G04GenericAlias.go) | generic alias | 3f | COMPILE-FAIL CS1061 x2 |
| [`G05TypeParamArray`](G05TypeParamArray.go) | type param array | - | MATCH rc 0 |
| [`G06TypeParamChan`](G06TypeParamChan.go) | type param chan | - | MATCH rc 0 |
| [`G07TypeParamFunc`](G07TypeParamFunc.go) | type param func | - | MATCH rc 0 |
| [`G08InferNested`](G08InferNested.go) | infer nested | - | MATCH rc 0 |
| [`G09ZeroValues`](G09ZeroValues.go) | zero values | 2 | DIFF (Go exit 0, C# exit 2) |
| [`G10TypeSwitchT`](G10TypeSwitchT.go) | type switch T | - | MATCH rc 0 |
| [`H01PtrMethodConstraint`](H01PtrMethodConstraint.go) | ptr method constraint | K2 | TRANSPILE-FAIL rc 1 |
| [`H02MethodValueMap`](H02MethodValueMap.go) | method value map | - | MATCH rc 0 |
| [`H03RecursiveGeneric`](H03RecursiveGeneric.go) | recursive generic | - | MATCH rc 0 |
| [`H05EmbedGenericIface`](H05EmbedGenericIface.go) | embed generic iface | 3c | COMPILE-FAIL CS1929 x1 |
| [`H07ComparableMethod`](H07ComparableMethod.go) | comparable method | 3e | COMPILE-FAIL CS0315 x1 |
| [`H09GenericRecover`](H09GenericRecover.go) | generic recover | - | MATCH rc 0 |
| [`H10GenericArrayField`](H10GenericArrayField.go) | generic array field | - | MATCH rc 0 |
| [`H11NumericConv`](H11NumericConv.go) | numeric conv | 3b | COMPILE-FAIL CS0030 x1 |
| [`H13SliceConstraint`](H13SliceConstraint.go) | slice constraint | - | MATCH rc 0 |
| [`H17StructKey`](H17StructKey.go) | struct key | - | MATCH rc 0 |
| [`H18GenericFuncType`](H18GenericFuncType.go) | generic func type | - | MATCH rc 0 |
| [`H19RangeFuncGeneric`](H19RangeFuncGeneric.go) | range func generic | - | MATCH rc 0 |
| [`H20ChanOfChan`](H20ChanOfChan.go) | chan of chan | - | MATCH rc 0 |
| [`I01UnionNoMethod`](I01UnionNoMethod.go) | union no method | - | MATCH rc 0 |
| [`I02TildeIntMethod`](I02TildeIntMethod.go) | tilde int method | K1 | COMPILE-FAIL CS0535 x21 |
| [`I03UnionMethodNoOps`](I03UnionMethodNoOps.go) | union method no ops | K1 | COMPILE-FAIL CS0246 x6 CS0305 x1 CS0535 x14 |
| [`I04EmbedRenamedParam`](I04EmbedRenamedParam.go) | embed renamed param | - | MATCH rc 0 |
| [`I05ParamNamedLikeField`](I05ParamNamedLikeField.go) | param named like field | 3a | COMPILE-FAIL CS0102 x1 |
| [`I06GenericAliasPtr`](I06GenericAliasPtr.go) | generic alias ptr | 3f | COMPILE-FAIL CS1061 x2 |
| [`I07AliasPtrNonGeneric`](I07AliasPtrNonGeneric.go) | alias ptr non generic | 3f | COMPILE-FAIL CS1061 x2 |
| [`I08ZeroUnexported`](I08ZeroUnexported.go) | zero unexported | - | MATCH rc 0 |
| [`I09ZeroExportedMain`](I09ZeroExportedMain.go) | zero exported main | 2 | DIFF (Go exit 0, C# exit 2) |
| [`J01EmbedClosedIface`](J01EmbedClosedIface.go) | embed closed iface | - | MATCH rc 0 |
| [`J02GenericEmbedStringer`](J02GenericEmbedStringer.go) | generic embed stringer | - | MATCH rc 0 |
| [`J03MethodOnlyConstraint`](J03MethodOnlyConstraint.go) | method only constraint | - | MATCH rc 0 |
| [`J04ComparableMethodNoMap`](J04ComparableMethodNoMap.go) | comparable method no map | - | MATCH rc 0 |
| [`J05ConvConcreteToParam`](J05ConvConcreteToParam.go) | conv concrete to param | 3b | COMPILE-FAIL CS0030 x1 |
| [`J07PtrGenericIface`](J07PtrGenericIface.go) | ptr generic iface | 3c | COMPILE-FAIL CS1929 x1 |
| [`J08StringerNested`](J08StringerNested.go) | stringer nested | - | MATCH rc 0 |
| [`J09TypeNames`](J09TypeNames.go) | type names | 3a | COMPILE-FAIL CS0102 x2 |
| [`J10MethodExprOnTypeParam`](J10MethodExprOnTypeParam.go) | method expr on type param | 3d | COMPILE-FAIL CS0452 x1 |
| [`J11ClosureLoopT`](J11ClosureLoopT.go) | closure loop T | - | MATCH rc 0 |
| [`J12GenericZeroCompare`](J12GenericZeroCompare.go) | generic zero compare | - | MATCH rc 0 |
| [`J13IfaceReturnsGeneric`](J13IfaceReturnsGeneric.go) | iface returns generic | - | MATCH rc 0 |
| [`J14PartialInstantiation`](J14PartialInstantiation.go) | partial instantiation | 3b | COMPILE-FAIL CS0030 x2 |
| [`J16StdGenerics`](J16StdGenerics.go) | std generics | 3a | COMPILE-FAIL CS0102 x2 |
| [`J17ComparableAnyPanic`](J17ComparableAnyPanic.go) | comparable any panic | - | MATCH rc 0 |
| [`J21TypeSwitchCaseT`](J21TypeSwitchCaseT.go) | type switch case T | 1 | DIFF (Go exit 0, C# exit 0) |
| [`J22NewT`](J22NewT.go) | new T | - | MATCH rc 0 |
| [`K01CaseTIface`](K01CaseTIface.go) | case T iface | 1 | DIFF (Go exit 0, C# exit 0) |
| [`K02AssertTIface`](K02AssertTIface.go) | assert T iface | - | MATCH rc 0 |
| [`K03CaseTWithOtherCase`](K03CaseTWithOtherCase.go) | case T with other case | 1 | DIFF (Go exit 0, C# exit 0) |
| [`K04CaseTBound`](K04CaseTBound.go) | case T bound | 1 | DIFF (Go exit 0, C# exit 0) |
| [`L01VariadicSpread`](L01VariadicSpread.go) | variadic spread | - | MATCH rc 0 |
| [`L02InferNamedUntyped`](L02InferNamedUntyped.go) | infer named untyped | - | MATCH rc 0 |
| [`L03InferFuncArg`](L03InferFuncArg.go) | infer func arg | - | invalid Go (go build fails) |
| [`L04GenericSortIface`](L04GenericSortIface.go) | generic sort iface | - | MATCH rc 0 |
| [`L05CompositeLitT`](L05CompositeLitT.go) | composite lit T | - | MATCH rc 0 |
| [`L06GenericEnumStringer`](L06GenericEnumStringer.go) | generic enum stringer | - | MATCH rc 0 |
| [`L07EmbedPtrGenericPromotion`](L07EmbedPtrGenericPromotion.go) | embed ptr generic promotion | - | MATCH rc 0 |
| [`L08GenericMathFloat`](L08GenericMathFloat.go) | generic math float | 3b | COMPILE-FAIL CS0030 x1 |
| [`L09ChanDirection`](L09ChanDirection.go) | chan direction | - | MATCH rc 0 |
| [`L11GroupBy`](L11GroupBy.go) | group by | - | MATCH rc 0 |
| [`L12AliasOfInstantiation`](L12AliasOfInstantiation.go) | alias of instantiation | - | MATCH rc 0 |
| [`L13MethodValueCopy`](L13MethodValueCopy.go) | method value copy | - | MATCH rc 0 |
| [`L15GoroutineGeneric`](L15GoroutineGeneric.go) | goroutine generic | - | MATCH rc 0 |
| [`L16GenericError`](L16GenericError.go) | generic error | - | MATCH rc 0 |
| [`L17ReflectGenericName`](L17ReflectGenericName.go) | reflect generic name | - | MATCH rc 0 |
| [`L18NestedConstraint`](L18NestedConstraint.go) | nested constraint | - | MATCH rc 0 |
