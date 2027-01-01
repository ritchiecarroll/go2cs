// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
using context = go.context_package;
using strings = go.strings_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.itchyny.gojq_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b4c6f6164496e69744d6f64756c6573282920285b5d2a6769746875622e636f6d2f69746368796e792f676f6a712e51756572792c206572726f72297d", "Compile_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c6f61644a534f4e28737472696e67292028616e792c206572726f72297d", "compileImport_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c6f61644a534f4e576974684d65746128737472696e672c206d61705b737472696e675d616e79292028616e792c206572726f72297d", "compileImport_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c6f61644d6f64756c6528737472696e672920282a6769746875622e636f6d2f69746368796e792f676f6a712e51756572792c206572726f72297d", "compileImport_typeᴛ3")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c6f61644d6f64756c65576974684d65746128737472696e672c206d61705b737472696e675d616e792920282a6769746875622e636f6d2f69746368796e792f676f6a712e51756572792c206572726f72297d", "compileImport_typeᴛ2")]
[assembly: GoDynamicTypeLift("696e746572666163657b696f2e5772697465723b20696f2e427974655772697465723b20696f2e537472696e675772697465727d", "encoder_w")]
[assembly: GoDynamicTypeLift("7374727563747b737461746520696e743b20746f6b656e20696e743b206d736720737472696e677d", "yyErrorMessagesᴛ1")]
[assembly: GoTypeAlias("ModuleLoader", "object")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(sliceIter<>), typeof(Iter), Pointer = true)]
[assembly: GoImplement<HaltError, ValueError>(Pointer = true)]
[assembly: GoImplement<ParseError, error>(Pointer = true)]
[assembly: GoImplement<arrayIndexNegativeError, error>(Pointer = true)]
[assembly: GoImplement<arrayIndexNotNumberError, error>(Pointer = true)]
[assembly: GoImplement<arrayIndexTooLargeError, error>(Pointer = true)]
[assembly: GoImplement<breakError, error>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, encoder_w>(Pointer = true)]
[assembly: GoImplement<emptyIter, Iter>]
[assembly: GoImplement<env, Iter>(Pointer = true)]
[assembly: GoImplement<expectedArrayError, error>(Pointer = true)]
[assembly: GoImplement<expectedObjectError, error>(Pointer = true)]
[assembly: GoImplement<expectedStartEndError, error>(Pointer = true)]
[assembly: GoImplement<func0TypeError, error>(Pointer = true)]
[assembly: GoImplement<func1TypeError, error>(Pointer = true)]
[assembly: GoImplement<func1WrapError, error>(Pointer = true)]
[assembly: GoImplement<funcNotFoundError, error>(Pointer = true)]
[assembly: GoImplement<inputNotAllowedError, error>(Pointer = true)]
[assembly: GoImplement<invalidPathError, error>(Pointer = true)]
[assembly: GoImplement<invalidPathIterError, error>(Pointer = true)]
[assembly: GoImplement<iteratorError, error>(Pointer = true)]
[assembly: GoImplement<jsonParseError, error>(Pointer = true)]
[assembly: GoImplement<lengthMismatchError, error>(Pointer = true)]
[assembly: GoImplement<lexer, yyLexer>(Pointer = true)]
[assembly: GoImplement<limitedWriter, encoder_w>(Pointer = true)]
[assembly: GoImplement<objectKeyNotStringError, error>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<queryParseError, error>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, encoder_w>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<timeArrayError, error>(Pointer = true)]
[assembly: GoImplement<tryEndError, error>(Pointer = true)]
[assembly: GoImplement<unitIter, Iter>(Pointer = true)]
[assembly: GoImplement<variableNameError, error>(Pointer = true)]
[assembly: GoImplement<variableNotFoundError, error>(Pointer = true)]
[assembly: GoImplement<yyParserImpl, yyParser>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ConstObject))]
[assembly: GoFieldAccess(typeof(ConstObjectKeyVal))]
[assembly: GoFieldAccess(typeof(ConstTerm))]
[assembly: GoFieldAccess(typeof(FuncDef))]
[assembly: GoFieldAccess(typeof(IfElif))]
[assembly: GoFieldAccess(typeof(Import))]
[assembly: GoFieldAccess(typeof(PatternObject))]
[assembly: GoFieldAccess(typeof(Query))]
[assembly: GoFieldAccess(typeof(Suffix))]
[assembly: GoFieldAccess(typeof(Term))]
[assembly: GoFieldAccess(typeof(breakError))]
[assembly: GoFieldAccess(typeof(code))]
[assembly: GoFieldAccess(typeof(compiler))]
[assembly: GoFieldAccess(typeof(funcBuiltins_funcNameArity))]
[assembly: GoFieldAccess(typeof(funcinfo))]
[assembly: GoFieldAccess(typeof(go.github.com.itchyny.gojq_package.Func))]
[assembly: GoFieldAccess(typeof(go.github.com.itchyny.gojq_package.Index))]
[assembly: GoFieldAccess(typeof(go.github.com.itchyny.gojq_package.String))]
[assembly: GoFieldAccess(typeof(lexer))]
[assembly: GoFieldAccess(typeof(listModuleDefs_funcNameArity))]
[assembly: GoFieldAccess(typeof(scopeStack))]
[assembly: GoFieldAccess(typeof(scopeinfo))]
[assembly: GoFieldAccess(typeof(sortItem))]
[assembly: GoFieldAccess(typeof(tryEndError))]
[assembly: GoFieldAccess(typeof(varinfo))]
[assembly: GoFieldAccess(typeof(yyParserImpl))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/builtin.go", "builtin.cs", "yoI=")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/code.go", "code.cs", "ACpWgpSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKQ=")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/compare.go", "compare.cs", "AAsagqaUpKTsgoKmpoKClIKCpgAEEIKmgqSkgpTkpKSk", "16-25:1;28-35:2;36-47:3;48-50:4")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/compiler.go", "compiler.cs", "ACNOoqiygoKClAAaMKKCgpSCgoKWsoKUgpSChoKClIKCyoCCpIKCgu6ygoKmgIKkggASBrKCgoKUlIKUgoKGgpSGgqaUgoKCgpSCgIaClIaCtoKClIKmsoKCkoKUgpKCuIKCpoKCpqaCpoKCgoKmpoKCgoKCpoKCgoKCuKaCgoKCgoK4goK4poKCgoKmpqKGgqiSgriCgoKmgoKSgpKCggAICMKCgpSUhoKCgpSCgoKUlJaCioKCgoKCgoKUgqaigoKCgoKClJSClIKmooKCpoKUlKSClIKUpKSmpAANGAANGO6ChoKUhoKmooKCgoaClIKCgoKGgoKCgoKCgtaymISCgoKClIKCgpSk7oKCgIKkggAVKqKCgoKAgqSCgoKCgoKYgrKCpoKUgoamgpSClJTWsoKCgoKCgoKCgrKCgoKmgoKCgoKSgoKClIKCgqaCgqaClIKElIKClIKmgoK4lLiygoKCgoKAgqSCgpSUgoaCgIKkgoaCgpSCgoiGgoKmlKaygoaCgpSCgoaCgoKUgqaygoKCgoKAgqSCgoaAgqSAgqSCgoCCpIKCgoKCgqaygoKCgoKAgqSCgoCCpICCpIKCgIKkgoKCgoKUprKCgoLWgpKClIKCgqaCqrKCgoKClJSkpIKkgqSCpKSkpKSCpKSkpKSkpKSkpIKk2LKCgpSCgpSCgpSClIKUgpSmsoKCgoKCgpSClIKCgoKCgriCgoKmgoKCgsqAgqSCgoKCgpSCpoKktLTGgqaAgqSCpIKAgqSCpO6ClO7uhoCCpICCgpSkgoKk7saAgsyUgpSkAAYUooKCsrSyACFG2KKCgrKysgAtXpiigoLSABMq5IKKgoKCuLKCooLasoKigtqYgoKkpoKCgpSmgoKClIKUgoKGgpSGgqaCgpSCgvaCioKCppiCgqSmgoKCgoKUgoKUgoKUgpSmgqaygoKClIKCgoKCgqaEgoKUgoamgoKUgoKmwoKCgpSCgqaCgoKmgoKCgoKmgoKUgoKChKaCgoKClJSCgoKmprKCgoKUgoKCgoaCgpSCgoKCgoKWgpSCgoamgoKUgoKmsoKCgpSClJSkpMiCgoLKgpSmgpSkpKSkpKSkpKSkyMKCgpSClIKigpSClKamwoKCgoKUgoKCgoSCgpSmlLiigoKUtLS0zJSClKaipqaCgpSCgoKUgoKCgpSClIKCgoKCtIKCgpSCgpSCgrSCgsaUgoKClLiClJSCpoKmoqaigoKAxqKCgoKClIKCxoKAhIKAgrSCpKSCgpSUpOiClAAICoKCgpSUgrSC5oKCgILW", "82-84:1;192-195:1;197-201:2;280-282:1;288-291:2;304-308:1;318-320:1;323-325:2;333-335:3;433-435:1;439-441:2;450-452:1;460-462:2;540-542:1;554-556:2;654-656:1;662-664:2;671-682:3;690-692:1;699-701:2;722-724:1;796-798:1;986-988:1;1197-1200:1;1259-1262:1;1396-1398:1;1646-1646:1", "", "472=getFunc/1/1/1;538=getFunc/1/1/2;553=getFunc/1/1/8;1241=funcBreak/1/1/36", "", "222:67,223:9,228:71,229:13,363:114,364:9,734:61,735:13")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/encoder.go", "encoder.cs", "ABIygoKCpoKCgqaCAA4YgpS0gpTG1LTUxLS0xMqCgoKUgoKClIKEgoKmqIKCgoKCgoKUgpSUtLS0tLS0tIKCgrSCgpSCgoKUgoKClJSClKaCgoKClJT2goKKgoKClJaCgpSCgpQ=", "180-182:1")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/env.go", "env.cs", "ABcsgg==", "", "", "25=newStack/1/2/1,newStack/2/2/2,newScopeStack/1/1/3")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/error.go", "error.cs", "ABAkgu6C7oLugu6CAAcQgu6C7oLugu6C2oLagu6CAAkQggAIEIIACRCCAAsSggAKEoIACxKCAAsQgoKUpoKmggAEGIKqgqiC7oLaggAHEIIACBCCAAgOgu6C7oIABxCC6oLugu6C7oIABxCCpoLugu6C7oIABxCCpoIACBCCpoK2gpSkpA==")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/execute.go", "execute.cs", "AAoUwoKCgoKUgqaigqKSgJKCgoKCgqSC2Mi0tIKCtIK01OSClIKCgoKCgoKUgqa0gtSCgpSClLSCgpSUgtS0gsSCpIKUtIKClJS0goKUgpS0goKClJSCgoKitLSCtICCgtaClJKCgoKmgoCCgqSCgoKClMaClJSCxIKCgpSCgoKUgoKkgoKUtIKClOqCgpSCAAkK1oK0tIKCtIKCgoKUppSCgqaCgoKCgsaClJKCxoKUgoKktIKClIKUgoLGgoKUgpSCgoKClLiCgoKCgoKUgpTEgoKkgoKClIKCxrS0gpK0gpSCgIKCpIK05oKClIKUpoKmgqaCgoKClKaCgoKCgoKmgoKChIKCgqaigoKClJTugoK0pILWgramooKCgoKUlIKU", "25-25:1;298-300:2", "", "", "", "35:47,36:9")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/func.go", "func.cs", "ACxYgsqCAKEBxAKCzoLOgs6CzoKCgoKUuIKCgoKUgoKUuIKCgoKUgoKUgoKUuIKUgpSkpIKUpIKUtLiClKSClKSkgpSkgpSkpKS0uIKCgpSmgpSCgpSkgoKUtLiCgoKCgpSCpoKUpIKClLS4gpSCxoKCxpSmgoKClKaAgoKAgICAgpSklIKCgqSCxpSCgoKkgsaUgqSCtoCCpIKCgICUkICAkoCCpKaClLSUpKTmuILUtIKUtLiCpoKClKaCpoKCgpSCgpSmgtyCgoKCprSmgpSCgqamgpS6gqaCpoKCgpSCgqamgoKClIKCpriCgoKUgoKmuIKUpJS01oKUtLiCgoKUgoKUpoKCgpSCgpSmgoKClIKClKaCgoKUgoKUpoKCgpSCgpSmgoKClKaCgoKUpoKCgpSmgoKClKaCgoKCgpSmgoKClIKCgoKClKampoKCgpSCgpSCgoKUpoKCgpSClJKigoKUgpTkpILcgoKClIKClLiCgoKUgoKUuIKmgoKClIKCgoCCpICCpKaCgoKUgoKClKYABhCCpLS4gqS0uIKkgoKUtLi6gqoABhCCprqCgpSqgoKClIKCtKTEgsimgqS0uIKkgpSCgpS0uIKUlKS0AAgGgpSkpLTGlKS0xoKUgoKUgoKUtJSkpOqCgoKUpoKCgoKCgrimgpSkpLS4goKCgpSmgoKUppSmgoKCgoKUpoKClKaUgoKCgriUgoKCgriUpoKClIKCgpS4goKClIKClIKClIKmpoKCgpSm7oKClIKCpoKC9ramgoKClKaCgoKUgoKUgpSmgoKClKaCgoKUgoKUgpSmgoKUooKCpu6CgoKClJSCgpSClIKClJamgqaCpoKCgpSCgpSmgoKClIKCgoKUpqaCpoKmgoKClIKCgoKmpoKCpoKmgoKClIKmgoKClIKUgqaCgqaCgoKUpoKClIKUpoKClIKUpoKmgqaCpoKmgoKmgoKmgqaCgoKClJSmgoKClAAEEoKmgoKmgoKClKaCgoKUpoSogqaCgoKUgoKUpoKogqaCgoKUgpqCgoKCgoKUgoKmpoKClJSUpKS0AAgGgpSkpLTGlKSktNaUpOqCgoKClJSCgpSCgpSCgoKmgoKCgoKUlIKCgpSCgpSUgqaCgpSSgoKClIKUlIKUgoKCpoKCgpSCgpSCgoKUpoKClKaUgoKUlIKClJSCgpSCgpSCpIKClIKUgpS0uIKUpIKClKakgoKCgqaClLS4goKClIKCtIKCxramgoKClIKUgoKCgpSCpoKCgoKClIKCpqaCgoKUloKUpoKClKaCgpSmgoIACxiCgoKUgoKUpoKmgoKUgoKUgoKUgoKUpoKClIKClIKClIKClKaCgoKUgoKUgoKUgpSmgoIACAS4gpSCgoKUlIKUpriCpoKCgpSUgoKCgoKmgoKUgoKUgoKUgpSCgpSUgoKCgoKCgpSC3JTu7qaCgoKUhpSClIKUgoKUgqaCgoKUgoKCgrimgoKUpoKmgoKCgoKmpoKUpKSCgqaClKS0uIKClKaCgpSClKaClKSkpIK0uKKClIKUpoKAgqSCgqaClIKU", "215-217:1;223-225:1;231-233:1;239-241:1;246-252:1;256-266:1;270-284:1;423-466:1;534-534:1;535-535:2;536-536:3;537-537:4;538-549:5;550-560:6;561-566:7;592-602:1;606-616:1;788-805:1;813-818:1;826-831:1;913-915:1;939-941:1;1294-1296:1;1833-1835:1;2051-2053:1", "", "52=argFunc0/1/53/1,argFunc1/1/27/2,argFunc0/2/53/3,argFunc0/3/53/4,argFunc0/4/53/5,argFunc0/5/53/6,argFunc1/2/27/7,argFunc0/6/53/8,argFunc0/7/53/9,argFunc0/8/53/10,argFunc0/9/53/11,argFunc1/3/27/12,argFunc0/10/53/13,argFunc0/11/53/14,argFunc0/12/53/15,argFunc0/13/53/16,argFunc0/14/53/17,argFunc0/15/53/18,argFunc1/4/27/19,argFunc1/5/27/20,argFunc1/6/27/21,argFunc1/7/27/22,argFunc1/8/27/23,argFunc1/9/27/24,argFunc1/10/27/25,argFunc1/11/27/26,argFunc1/12/27/27,argFunc1/13/27/28,argFunc0/16/53/29,argFunc0/17/53/30,argFunc0/18/53/31,argFunc0/19/53/32,argFunc0/20/53/33,argFunc1/14/27/34,argFunc1/15/27/35,argFunc0/21/53/36,argFunc0/22/53/37,argFunc0/23/53/38,argFunc0/24/53/39,argFunc1/16/27/40,argFunc0/25/53/41,argFunc0/26/53/42,argFunc0/27/53/43,argFunc0/28/53/44,argFunc0/29/53/45,argFunc0/30/53/46,argFunc0/31/53/47,argFunc0/32/53/48,argFunc2/1/14/49,argFunc3/1/2/50,argFunc0/33/53/51,argFunc0/34/53/52,argFunc2/2/14/53,argFunc2/3/14/54,argFunc2/4/14/55,argFunc2/5/14/56,argFunc2/6/14/57,argFunc2/7/14/58,argFunc2/8/14/59,argFunc2/9/14/60,argFunc2/10/14/61,argFunc2/11/14/62,argFunc2/12/14/63,argFunc2/13/14/64,argFunc0/35/53/67,argFunc1/17/27/68,argFunc0/36/53/69,argFunc1/18/27/70,argFunc0/37/53/71,argFunc1/19/27/72,argFunc1/20/27/73,argFunc0/38/53/74,argFunc1/21/27/75,mathFunc/1/40/76,mathFunc/2/40/77,mathFunc/3/40/78,mathFunc/4/40/79,mathFunc/5/40/80,mathFunc/6/40/81,mathFunc/7/40/82,mathFunc/8/40/83,mathFunc/9/40/84,mathFunc/10/40/85,mathFunc/11/40/86,mathFunc/12/40/87,mathFunc/13/40/88,mathFunc/14/40/89,mathFunc/15/40/90,mathFunc/16/40/91,mathFunc/17/40/92,mathFunc/18/40/93,mathFunc/19/40/94,mathFunc/20/40/95,mathFunc/21/40/96,mathFunc/22/40/97,mathFunc/23/40/98,mathFunc/24/40/99,mathFunc/25/40/100,mathFunc/26/40/101,argFunc0/39/53/102,argFunc0/40/53/103,mathFunc/27/40/104,mathFunc/28/40/105,mathFunc/29/40/106,mathFunc/30/40/107,mathFunc/31/40/108,mathFunc/32/40/109,mathFunc/33/40/110,mathFunc/34/40/111,mathFunc/35/40/112,mathFunc/36/40/113,mathFunc/37/40/114,mathFunc/38/40/115,mathFunc/39/40/116,mathFunc/40/40/117,mathFunc2/1/17/118,mathFunc2/2/17/119,mathFunc2/3/17/120,mathFunc2/4/17/121,mathFunc2/5/17/122,mathFunc2/6/17/123,mathFunc2/7/17/124,mathFunc2/8/17/125,mathFunc2/9/17/126,mathFunc2/10/17/127,mathFunc2/11/17/128,mathFunc2/12/17/129,mathFunc2/13/17/130,mathFunc2/14/17/131,mathFunc2/15/17/132,mathFunc2/16/17/133,mathFunc2/17/17/134,mathFunc3/1/1/135,argFunc0/41/53/136,argFunc0/42/53/137,argFunc0/43/53/138,argFunc0/44/53/139,argFunc0/45/53/140,argFunc0/46/53/141,argFunc2/14/14/142,argFunc1/22/27/143,argFunc1/23/27/144,argFunc0/47/53/145,argFunc1/24/27/146,argFunc0/48/53/147,argFunc0/49/53/148,argFunc0/50/53/149,argFunc1/25/27/150,argFunc1/26/27/151,argFunc1/27/27/152,argFunc0/51/53/153,argFunc3/2/2/154,argFunc0/52/53/155,argFunc0/53/53/157;2017=Year/1/1/1,Month/1/1/2,Day/1/1/3,Hour/1/1/4,Minute/1/1/5,Second/1/1/6,Nanosecond/1/1/6,Weekday/1/1/7,YearDay/1/1/8")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/iter.go", "iter.cs", "AAgSopSkpIL8ggAHEIKClILKgoKUgoI=")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/lexer.go", "lexer.cs", "ABMkgsoAFzCygJKCgpSCgoKUgoKClJSCgoKCgpSClKSCgoKClIKCpJSClIKCpKKCpIKCgoKUgoKk1oKCgoKCgpTGgoKCgsaCgoKCgpTGgoKCgsaCgoKCxoKCgoLGlIKCgqSCgoKCgpSCgtaCgoKCxoKCgoKUgoKkgoKCgsaCgoKClIKCpIKCgoKUgoKkgqKCxoKCpIKEgsamgoKCgoKClIKCgsqCgpSkpLSC+KTqgoKUpoKClKaCgoKCgoKCgoKClKampoKClIIABxSCgpSAgpSUgoKUgrSClLS0goKU+ICCgoKUgpSkgrTqgoKUgrSCgoKClKaCgoKSgoKUlIKClJSClJSCgpSClKSCgoKCpoKkpIKClIKCgpSCgoKClKSCgtaCgoKCgpSUgoKCgoKUlIKCpIKUgtiCgqaCgoKUgoKCgoKUgoKCgoKClIKmAAgUgpSkpKSkyIKygpSmgpSkyIKqgqqC", "49-49:1;402-419:1", "", "659=isNumber/1/1/2;663=isNumber/1/1/2", "", "54:48,55:9")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/module_loader.go", "module_loader.cs", "ABE0goKigqbuooKygpSCgoKUlIKUgoKUkoKUlLaCkoKUgoKUkoKUpqKSgpSCgpSSgoKCgoKCgpSClIKClJSUpoKCgIKCtoKCgIKkgoCCtqaCgoKUgoKCgoKClO6mgpSkgoKUpIKClIKClKQ=", "", "", "", "101:17")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/operator.go", "operator.cs", "ACdWgpSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKTagoCSlKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKTYgpSkpKSkpKSkpKSkpKSkpNgAABKAgqSAgqSUlKSktMaUpKS0xpSkpLTGlLTGlLTGlLTWuIKUpKSktLiCgpSmgpSkpKSClLS4gpSClILcgpSClIKCgqaClIKUgoKCpoKUgpS6gpSClILcgoKCgoKmtN6ClIKUgpSCAAcQgoKmgoKmuoKCgqKCgoK4lKaCgpSCgpSmgpSUpKSClMiClKaClIKClKaClIKCgpQABhCClJSkpMiClIKClKaClAAHEoKClKaCpoKmgqaCpoKmgg==", "100-100:1;309-315:1;316-316:2;317-317:3;318-318:4;319-330:5;331-342:6;343-351:7;357-363:1;364-364:2;365-365:3;366-366:4;367-379:5;380-380:6;381-381:7;387-396:1;397-397:2;398-398:3;399-399:4;400-400:5;402-414:6;447-459:1;460-465:2;466-475:3;476-486:4;487-487:5;488-488:6;489-489:7;495-504:1;505-514:2;515-520:3;521-521:4;522-522:5;523-523:6;524-524:7", "", "", "", "122:53,123:9")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/option.go", "option.cs", "AAgUgoK+goK8gpIAAxqCAAIQgr6CgpSCgoKUgJKClLaClLgABRSCgg==", "11-13:1;20-22:1;28-30:1;53-55:1;64-84:1;74-79:1.1;93-95:1")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/parser.go", "parser.cs", "AAYYgoKUpoKCgoIANnIAQoYBAAUWABImAEyaAQAfQO4AEiYAEiYAH0AAH0AADyAABxAACQgAFECCpoLKgoKCpqaCgoKmpoKUgqaCgriWloKCgoKUuIKCgqiCgoKUgpSogriCgpSUlKaygoKCgpSCgpSCgoKmgoKCgriCgpSClKaCpqKCgoKClIKCgoKChIKClIKUgpSClISCpoKCgoKUgpSCgoKUgpSCgpSCgoKCgoKClKaEgoKCqIKCgpSUgoKCpoKCpoSkgoKCgpSmloKCgoKCuoKUlqaClIKUgoLKgqaCgpSGgoKClJaCgpSClIKCqJaGgoKCgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgoKCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCgoKU2IaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCxoaCgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsaGgsY=", "598-603:1", "", "", "", "582:57,583:9", "1=0:1,5=1:2,11=1:2,28=1:19,155=1:669,158=2:1,431=3:1,765=1:58,775=1:67,782=1:71,789=1:77,796=1:81,803=1:87,810=1:91,817=1:97,824=1:104,831=1:111,838=1:115,845=1:121,852=1:125,859=1:131,866=1:135,873=1:145,882=1:151,889=1:155,896=1:159,903=1:163,910=1:170,917=1:174,924=1:178,931=1:182,938=1:186,945=1:190,952=1:194,959=1:198,966=1:202,973=1:206,980=1:210,987=1:216,994=1:220,1001=1:226,1008=1:230,1015=1:234,1022=1:240,1029=1:244,1036=1:250,1043=1:254,1050=1:260,1057=1:264,1064=1:268,1071=1:272,1078=1:278,1085=1:282,1092=1:286,1099=1:290,1111=1:299,1118=1:303,1125=1:307,1132=1:311,1139=1:315,1146=1:319,1153=1:323,1160=1:327,1167=1:331,1174=1:335,1181=1:339,1188=1:343,1195=1:347,1202=1:351,1209=1:355,1216=1:359,1223=1:363,1230=1:367,1237=1:371,1244=1:375,1251=1:379,1258=1:383,1265=1:387,1272=1:391,1279=1:395,1286=1:399,1293=1:403,1300=1:407,1307=1:411,1314=1:415,1321=1:421,1328=1:425,1335=1:431,1342=1:435,1349=1:439,1357=1:454,1364=1:458,1371=1:462,1378=1:466,1385=1:470,1392=1:476,1399=1:480,1406=1:486,1413=1:490,1420=1:496,1427=1:500,1434=1:506,1441=1:510,1448=1:516,1455=1:520,1462=1:526,1469=1:530,1476=1:534,1483=1:538,1490=1:542,1497=1:553,1504=1:560,1511=1:564,1518=1:568,1525=1:572,1532=1:576,1539=1:580,1546=1:584,1553=1:590,1560=1:594,1567=1:598,1574=1:604,1581=1:608,1588=1:614,1595=1:618,1602=1:622,1609=1:628,1616=1:632,1623=1:638,1630=1:642\nparser.go.y\nyacctab\nyaccpar")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/preview.go", "preview.cs", "AAcagoKCgpS0tLS0goKUlKaCgpKClIIABhCCgoKUpoKCgpSmgoKClKaC", "38-41:1", "", "", "", "42:54,43:9")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/query.go", "query.cs", "AAccgoKClAANJIKogoKClKaCgoKmgoKCgpSClIKClIKCgoKClIKClJSClIKCuIKClKaCgpQACRaCgoKmgoKCgoKUgpSCgpQACBSCgoKmgoKCgoKCgpSUlIKCABYwgoKCpoKUtLS0tLS0tLS0tLSCgoLGtLS0tLS0grSCgrSCuIKUpKSClKTIgpSCxoLGpIKCpqaCgpQABxKCgoKmgoKmgoKClAAIFIKCgqaCgoKCgoKClJSCgoKCgpSUAAoYgoKCpoKCgoKCgoKClIKCAAsagoKCpqKEgqaCpoKCgoKUgoKClIKCppS4goKCgoKUgpSCgoKClIKClIKmpoKClAAHEoKCgqaCgoKCgoKUlAAIFIKCgqaCgoKUgoKCgpSCpgAGEIKCgqaCgoKUgoKClJQACRaCgoKmgoKCgoKCgoKUgoIABxKCgoKmgoKClAAIFIKCgqaCgoKUlIKCgriCgoKClLiCgpQACRaCgoKmgoKCgoKCgpSCgpQABxKCgoKmgoKCggAHEoKCgqaCgoKCggAKGIKCgqaCgoKCgoKCgoIAChiCgoKmgoKCgoKCgoKCgoKUAAcSgoKCpoKCgoIADByCgoKmgoKCgoKCgoKCgoKClLiCgoKCgoKCgoKCgoKUuIKElAAGEIKCgqaCgoKUgoKClJSoooKUgoKCgpSUAAgUgoKCpoKClJSCAAYQgoKCpoKCgoKUlKaCgoKU")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/release.go", "release.cs", "/pSUlJQ=")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/scope_stack.go", "scope_stack.cs", "AA8cgqaCgoKClLiCgoKmgqaygoKUpoI=")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/stack.go", "stack.cs", "AA8cgqaCgoKClLiCgoKmgqaCprKCgpSmgg==")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/term_type.go", "term_type.cs", "ABs+goCSlKSkpKSkpKSkpKSkpKSkpKSkpKSk", "32-32:1", "", "", "", "29:53,30:9")]
[assembly: GoPositionMap("github.com/itchyny/gojq@v0.12.19/type.go", "type.cs", "AAocgpSk1KSkpKQ=")]
// </GoSourcePositionMaps>

namespace go.github.com.itchyny;

using static go.github.com.itchyny.gojq_package;
using context = go.context_package;
using strings = go.strings_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸжcode = variadic<ж<gojq_package.code>>;

[GoPackage("gojq", ImportPath = "github.com/itchyny/gojq")]
public static partial class gojq_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface Compile_type {}
    internal partial interface compileImport_type {}
    internal partial interface compileImport_typeᴛ1 {}
    internal partial interface compileImport_typeᴛ2 {}
    internal partial interface compileImport_typeᴛ3 {}
    internal partial interface encoder_w {}
    internal partial interface yyLexer {}
    internal partial interface yyParser {}
    internal partial struct allocator {}
    internal partial struct arrayIndexNegativeError {}
    internal partial struct arrayIndexNotNumberError {}
    internal partial struct arrayIndexTooLargeError {}
    internal partial struct binopTypeError {}
    internal partial struct block {}
    internal partial struct breakError {}
    internal partial struct code {}
    internal partial struct codeinfo {}
    [GoLocalName("varIndex")] [GoValueClone("index")] internal partial struct compileFuncDef_varIndex {}
    internal partial struct emptyIter {}
    [GoLocalName("keyVal")] internal partial struct encodeObject_keyVal {}
    [GoValueClone("buf")] internal partial struct encoder {}
    [GoValueClone("args")] internal partial struct env {}
    internal partial struct expectedArrayError {}
    internal partial struct expectedObjectError {}
    internal partial struct expectedStartEndError {}
    internal partial struct expectedVariableError {}
    internal partial struct flattenDepthError {}
    internal partial struct fork {}
    internal partial struct formatNotFoundError {}
    internal partial struct formatRowError {}
    internal partial struct func0TypeError {}
    internal partial struct func0WrapError {}
    internal partial struct func1TypeError {}
    internal partial struct func1WrapError {}
    internal partial struct func2TypeError {}
    internal partial struct func2WrapError {}
    [GoLocalName("funcNameArity")] internal partial struct funcBuiltins_funcNameArity {}
    internal partial struct funcNotFoundError {}
    internal partial struct funcinfo {}
    internal partial struct function {}
    internal partial struct inputNotAllowedError {}
    internal partial struct invalidPathError {}
    internal partial struct invalidPathIterError {}
    internal partial struct iteratorError {}
    internal partial struct jsonParseError {}
    internal partial struct lengthMismatchError {}
    internal partial struct lexer {}
    internal partial struct limitedWriter {}
    [GoLocalName("funcNameArity")] internal partial struct listModuleDefs_funcNameArity {}
    internal partial struct moduleLoader {}
    internal partial struct objectKeyNotStringError {}
    internal partial struct opcode {}
    internal partial struct pathValue {}
    internal partial struct queryParseError {}
    internal partial struct rangeIter {}
    internal partial struct repeatStringTooLargeError {}
    internal partial struct scope {}
    internal partial struct scopeBlock {}
    internal partial struct scopeStack {}
    internal partial struct scopeinfo {}
    internal partial struct sliceIter<T> {}
    internal partial struct sortItem {}
    internal partial struct stack {}
    internal partial struct stringIndexNotNumberError {}
    internal partial struct timeArrayError {}
    internal partial struct tooManyVariableValuesError {}
    internal partial struct tryEndError {}
    internal partial struct unaryTypeError {}
    internal partial struct unitIter {}
    internal partial struct variableNameError {}
    internal partial struct variableNotFoundError {}
    [GoValueClone("index")] internal partial struct varinfo {}
    internal partial struct yyErrorMessagesᴛ1 {}
    [GoBoxViews] [GoValueClone("stack")] internal partial struct yyParserImpl {}
    internal partial struct yySymType {}
    internal partial struct zeroDivisionError {}
    internal partial struct zeroModuloError {}
    public partial interface Iter {}
    [GoLocalName("ModuleLoader", Stored = typeof(object))] public partial interface ModuleLoaderᴅ {}
    public partial interface ValueError {}
    public partial struct Array {}
    public partial struct Code {}
    public partial struct ConstArray {}
    public partial struct ConstObject {}
    public partial struct ConstObjectKeyVal {}
    public partial struct ConstTerm {}
    public partial struct Foreach {}
    public partial struct Func {}
    public partial struct FuncDef {}
    public partial struct HaltError {}
    public partial struct If {}
    public partial struct IfElif {}
    public partial struct Import {}
    public partial struct Index {}
    public partial struct Label {}
    public partial struct Object {}
    public partial struct ObjectKeyVal {}
    public partial struct Operator {}
    public partial struct ParseError {}
    public partial struct Pattern {}
    public partial struct PatternObject {}
    public partial struct Query {}
    public partial struct Reduce {}
    public partial struct String {}
    public partial struct Suffix {}
    public partial struct Term {}
    public partial struct TermType {}
    public partial struct Try {}
    public partial struct Unary {}
    [GoBoxViews] [GoMemberRecord("moduleLoader", GoMemberFact.Descriptor, typeof(ModuleLoaderᴅ))] public partial struct compiler {}
    public partial struct exitCodeError {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸitchynyꓸtimefmt_go() => builtin.initPackage(typeof(go.github.com.itchyny.timefmt_go.timefmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(gojq_package.Array)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛArray;
[GoMethodHost(typeof(gojq_package.Code)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛCode;
[GoMethodHost(typeof(gojq_package.ConstArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛConstArray;
[GoMethodHost(typeof(gojq_package.ConstObject)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛConstObject;
[GoMethodHost(typeof(gojq_package.ConstObjectKeyVal)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛConstObjectKeyVal;
[GoMethodHost(typeof(gojq_package.ConstTerm)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛConstTerm;
[GoMethodHost(typeof(gojq_package.Foreach)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛForeach;
[GoMethodHost(typeof(gojq_package.Func)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛFunc;
[GoMethodHost(typeof(gojq_package.FuncDef)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛFuncDef;
[GoMethodHost(typeof(gojq_package.HaltError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛHaltError;
[GoMethodHost(typeof(gojq_package.If)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛIf;
[GoMethodHost(typeof(gojq_package.IfElif)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛIfElif;
[GoMethodHost(typeof(gojq_package.Import)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛImport;
[GoMethodHost(typeof(gojq_package.Index)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛIndex;
[GoMethodHost(typeof(gojq_package.Label)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛLabel;
[GoMethodHost(typeof(gojq_package.Object)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛObject;
[GoMethodHost(typeof(gojq_package.ObjectKeyVal)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛObjectKeyVal;
[GoMethodHost(typeof(gojq_package.Operator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛOperator;
[GoMethodHost(typeof(gojq_package.ParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛParseError;
[GoMethodHost(typeof(gojq_package.Pattern)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛPattern;
[GoMethodHost(typeof(gojq_package.PatternObject)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛPatternObject;
[GoMethodHost(typeof(gojq_package.Query)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛQuery;
[GoMethodHost(typeof(gojq_package.Reduce)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛReduce;
[GoMethodHost(typeof(gojq_package.String)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛString;
[GoMethodHost(typeof(gojq_package.Suffix)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛSuffix;
[GoMethodHost(typeof(gojq_package.Term)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛTerm;
[GoMethodHost(typeof(gojq_package.TermType)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛTermType;
[GoMethodHost(typeof(gojq_package.Try)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛTry;
[GoMethodHost(typeof(gojq_package.Unary)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛUnary;
[GoMethodHost(typeof(gojq_package.allocator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛallocator;
[GoMethodHost(typeof(gojq_package.arrayIndexNegativeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛarrayIndexNegativeError;
[GoMethodHost(typeof(gojq_package.arrayIndexNotNumberError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛarrayIndexNotNumberError;
[GoMethodHost(typeof(gojq_package.arrayIndexTooLargeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛarrayIndexTooLargeError;
[GoMethodHost(typeof(gojq_package.binopTypeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛbinopTypeError;
[GoMethodHost(typeof(gojq_package.breakError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛbreakError;
[GoMethodHost(typeof(gojq_package.compiler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛcompiler;
[GoMethodHost(typeof(gojq_package.emptyIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛemptyIter;
[GoMethodHost(typeof(gojq_package.encoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛencoder;
[GoMethodHost(typeof(gojq_package.env)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛenv;
[GoMethodHost(typeof(gojq_package.exitCodeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛexitCodeError;
[GoMethodHost(typeof(gojq_package.expectedArrayError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛexpectedArrayError;
[GoMethodHost(typeof(gojq_package.expectedObjectError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛexpectedObjectError;
[GoMethodHost(typeof(gojq_package.expectedStartEndError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛexpectedStartEndError;
[GoMethodHost(typeof(gojq_package.expectedVariableError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛexpectedVariableError;
[GoMethodHost(typeof(gojq_package.flattenDepthError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛflattenDepthError;
[GoMethodHost(typeof(gojq_package.formatNotFoundError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛformatNotFoundError;
[GoMethodHost(typeof(gojq_package.formatRowError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛformatRowError;
[GoMethodHost(typeof(gojq_package.func0TypeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfunc0TypeError;
[GoMethodHost(typeof(gojq_package.func0WrapError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfunc0WrapError;
[GoMethodHost(typeof(gojq_package.func1TypeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfunc1TypeError;
[GoMethodHost(typeof(gojq_package.func1WrapError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfunc1WrapError;
[GoMethodHost(typeof(gojq_package.func2TypeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfunc2TypeError;
[GoMethodHost(typeof(gojq_package.func2WrapError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfunc2WrapError;
[GoMethodHost(typeof(gojq_package.funcNotFoundError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfuncNotFoundError;
[GoMethodHost(typeof(gojq_package.function)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛfunction;
[GoMethodHost(typeof(gojq_package.inputNotAllowedError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛinputNotAllowedError;
[GoMethodHost(typeof(gojq_package.invalidPathError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛinvalidPathError;
[GoMethodHost(typeof(gojq_package.invalidPathIterError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛinvalidPathIterError;
[GoMethodHost(typeof(gojq_package.iteratorError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛiteratorError;
[GoMethodHost(typeof(gojq_package.jsonParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛjsonParseError;
[GoMethodHost(typeof(gojq_package.lengthMismatchError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛlengthMismatchError;
[GoMethodHost(typeof(gojq_package.lexer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛlexer;
[GoMethodHost(typeof(gojq_package.limitedWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛlimitedWriter;
[GoMethodHost(typeof(gojq_package.moduleLoader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛmoduleLoader;
[GoMethodHost(typeof(gojq_package.objectKeyNotStringError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛobjectKeyNotStringError;
[GoMethodHost(typeof(gojq_package.opcode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛopcode;
[GoMethodHost(typeof(gojq_package.queryParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛqueryParseError;
[GoMethodHost(typeof(gojq_package.rangeIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛrangeIter;
[GoMethodHost(typeof(gojq_package.repeatStringTooLargeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛrepeatStringTooLargeError;
[GoMethodHost(typeof(gojq_package.scopeStack)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛscopeStack;
[GoMethodHost(typeof(gojq_package.sliceIter<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛsliceIter;
[GoMethodHost(typeof(gojq_package.stack)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛstack;
[GoMethodHost(typeof(gojq_package.stringIndexNotNumberError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛstringIndexNotNumberError;
[GoMethodHost(typeof(gojq_package.timeArrayError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛtimeArrayError;
[GoMethodHost(typeof(gojq_package.tooManyVariableValuesError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛtooManyVariableValuesError;
[GoMethodHost(typeof(gojq_package.tryEndError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛtryEndError;
[GoMethodHost(typeof(gojq_package.unaryTypeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛunaryTypeError;
[GoMethodHost(typeof(gojq_package.unitIter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛunitIter;
[GoMethodHost(typeof(gojq_package.variableNameError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛvariableNameError;
[GoMethodHost(typeof(gojq_package.variableNotFoundError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛvariableNotFoundError;
[GoMethodHost(typeof(gojq_package.yyParserImpl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛyyParserImpl;
[GoMethodHost(typeof(gojq_package.zeroDivisionError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛzeroDivisionError;
[GoMethodHost(typeof(gojq_package.zeroModuloError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class gojqᴛzeroModuloError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class gojqᴛArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Array e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Array e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛCode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Iter Run(this ж<Code> Ꮡc, any v, params ꓸꓸꓸany valuesʗp) => gojq_package.Run⁔(Ꮡc, v, valuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Iter RunWithContext(this ж<Code> Ꮡc, context.Context ctx, any v, params ꓸꓸꓸany valuesʗp) => gojq_package.RunWithContext⁔(Ꮡc, ctx, v, valuesʗp);
}
partial class gojqᴛConstArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref ConstArray e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref ConstArray e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> toValue(this ref ConstArray e) => gojq_package.toValue⁔(ref e);
}
partial class gojqᴛConstObject {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref ConstObject e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref ConstObject e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<@string, any> ToValue(this ж<ConstObject> Ꮡe) => gojq_package.ToValue⁔(Ꮡe);
}
partial class gojqᴛConstObjectKeyVal {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref ConstObjectKeyVal e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref ConstObjectKeyVal e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛConstTerm {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref ConstTerm e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref ConstTerm e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any toValue(this ref ConstTerm e) => gojq_package.toValue⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, bool) toString(this ref ConstTerm e) => gojq_package.toString⁔(ref e);
}
partial class gojqᴛForeach {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Foreach e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Foreach e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Func e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Func e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛFuncDef {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref FuncDef e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref FuncDef e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛHaltError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ж<HaltError> Ꮡerr) => gojq_package.Error⁔(Ꮡerr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Value(this ж<HaltError> Ꮡerr) => gojq_package.Value⁔(Ꮡerr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ExitCode(this ж<HaltError> Ꮡerr) => gojq_package.ExitCode⁔(Ꮡerr);
}
partial class gojqᴛIf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref If e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref If e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛIfElif {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref IfElif e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref IfElif e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛImport {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Import e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Import e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛIndex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Index e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Index e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeSuffixTo(this ref Index e, ж<strings.Builder> Ꮡs) => gojq_package.writeSuffixTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any toIndexKey(this ref Index e) => gojq_package.toIndexKey⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> toIndices(this ref Index e, slice<any> xs) => gojq_package.toIndices⁔(ref e, xs);
}
partial class gojqᴛLabel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Label e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Label e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛObject {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Object e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Object e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛObjectKeyVal {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref ObjectKeyVal e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref ObjectKeyVal e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛOperator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Operator op) => gojq_package.String⁔(op);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string /*str*/ GoString(this Operator op) => gojq_package.GoString⁔(op);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string getFunc(this Operator op) => gojq_package.getFunc⁔(op);
}
partial class gojqᴛParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref ParseError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛPattern {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Pattern e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Pattern e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛPatternObject {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref PatternObject e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref PatternObject e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛQuery {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Iter Run(this ж<Query> Ꮡe, any v) => gojq_package.Run⁔(Ꮡe, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Iter RunWithContext(this ж<Query> Ꮡe, context.Context ctx, any v) => gojq_package.RunWithContext⁔(Ꮡe, ctx, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Query e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Query e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any toIndexKey(this ref Query e) => gojq_package.toIndexKey⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> toIndices(this ref Query e, slice<any> xs) => gojq_package.toIndices⁔(ref e, xs);
}
partial class gojqᴛReduce {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Reduce e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Reduce e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref String e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref String e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛSuffix {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Suffix e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Suffix e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Term> toTerm(this ref Suffix e) => gojq_package.toTerm⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> toIndices(this ref Suffix e, slice<any> xs) => gojq_package.toIndices⁔(ref e, xs);
}
partial class gojqᴛTerm {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Term e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Term e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any toIndexKey(this ref Term e) => gojq_package.toIndexKey⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> toIndices(this ref Term e, slice<any> xs) => gojq_package.toIndices⁔(ref e, xs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any toNumber(this ref Term e) => gojq_package.toNumber⁔(ref e);
}
partial class gojqᴛTermType {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string /*str*/ GoString(this TermType termType) => gojq_package.GoString⁔(termType);
}
partial class gojqᴛTry {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Try e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Try e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
}
partial class gojqᴛUnary {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref Unary e) => gojq_package.String⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeTo(this ref Unary e, ж<strings.Builder> Ꮡs) => gojq_package.writeTo⁔(ref e, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any toNumber(this ref Unary e) => gojq_package.toNumber⁔(ref e);
}
partial class gojqᴛallocator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool allocated(this allocator a, any v) => gojq_package.allocated⁔(a, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static map<@string, any> makeObject(this allocator a, nint l) => gojq_package.makeObject⁔(a, l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> makeArray(this allocator a, nint l, nint c) => gojq_package.makeArray⁔(a, l, c);
}
partial class gojqᴛarrayIndexNegativeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref arrayIndexNegativeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛarrayIndexNotNumberError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref arrayIndexNotNumberError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛarrayIndexTooLargeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref arrayIndexTooLargeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛbinopTypeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref binopTypeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛbreakError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref breakError err) => gojq_package.Error⁔(ref err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint ExitCode(this ref breakError _) => gojq_package.ExitCode⁔(ref _);
}
partial class gojqᴛcompiler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compile(this ж<compiler> Ꮡc, ж<Query> Ꮡq) => gojq_package.compile⁔(Ꮡc, Ꮡq);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error compileImport(this ж<compiler> Ꮡc, ж<Import> Ꮡi) => gojq_package.compileImport⁔(Ꮡc, Ꮡi);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileModule(this ж<compiler> Ꮡc, ж<Query> Ꮡq, @string alias) => gojq_package.compileModule⁔(Ꮡc, Ꮡq, alias);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*[2]*/ array<nint> newVariable(this ref compiler c) => gojq_package.newVariable⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*[2]*/ array<nint> pushVariable(this ref compiler c, @string name) => gojq_package.pushVariable⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*[2]*/ array<nint> createVariable(this ref compiler c, @string name) => gojq_package.createVariable⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (/*[2]*/ array<nint>, error) lookupVariable(this ref compiler c, @string name) => gojq_package.lookupVariable⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<funcinfo>, ж<varinfo>) lookupFuncOrVariable(this ref compiler c, @string name) => gojq_package.lookupFuncOrVariable⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<funcinfo> lookupBuiltin(this ref compiler c, @string name, nint argcnt) => gojq_package.lookupBuiltin⁔(ref c, name, argcnt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Action appendBuiltin(this ж<compiler> Ꮡc, @string name, nint argcnt) => gojq_package.appendBuiltin⁔(Ꮡc, name, argcnt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<scopeinfo> newScope(this ref compiler c) => gojq_package.newScope⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Action newScopeDepth(this ref compiler c) => gojq_package.newScopeDepth⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileFuncDef(this ж<compiler> Ꮡc, ж<FuncDef> Ꮡe, bool Δbuiltin) => gojq_package.compileFuncDef⁔(Ꮡc, Ꮡe, Δbuiltin);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileQuery(this ж<compiler> Ꮡc, ж<Query> Ꮡe) => gojq_package.compileQuery⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileComma(this ж<compiler> Ꮡc, ж<Query> Ꮡl, ж<Query> Ꮡr) => gojq_package.compileComma⁔(Ꮡc, Ꮡl, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileAlt(this ж<compiler> Ꮡc, ж<Query> Ꮡl, ж<Query> Ꮡr) => gojq_package.compileAlt⁔(Ꮡc, Ꮡl, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileQueryUpdate(this ж<compiler> Ꮡc, ж<Query> Ꮡl, ж<Query> Ꮡr, Operator op) => gojq_package.compileQueryUpdate⁔(Ꮡc, Ꮡl, Ꮡr, op);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileBind(this ж<compiler> Ꮡc, ж<Query> Ꮡl, ж<Query> Ꮡr, slice<ж<Pattern>> patterns) => gojq_package.compileBind⁔(Ꮡc, Ꮡl, Ꮡr, patterns);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<array<nint>>, error) compilePattern(this ж<compiler> Ꮡc, slice<array<nint>> vs, ж<Pattern> Ꮡp) => gojq_package.compilePattern⁔(Ꮡc, vs, Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileIf(this ж<compiler> Ꮡc, ж<If> Ꮡe) => gojq_package.compileIf⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileTry(this ж<compiler> Ꮡc, ж<Try> Ꮡe) => gojq_package.compileTry⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileReduce(this ж<compiler> Ꮡc, ж<Reduce> Ꮡe) => gojq_package.compileReduce⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileForeach(this ж<compiler> Ꮡc, ж<Foreach> Ꮡe) => gojq_package.compileForeach⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileLabel(this ж<compiler> Ꮡc, ж<Label> Ꮡe) => gojq_package.compileLabel⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileBreak(this ref compiler c, @string label) => gojq_package.compileBreak⁔(ref c, label);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileTerm(this ж<compiler> Ꮡc, ж<Term> Ꮡe) => gojq_package.compileTerm⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileIndex(this ж<compiler> Ꮡc, ж<Term> Ꮡe, ж<Index> Ꮡx) => gojq_package.compileIndex⁔(Ꮡc, Ꮡe, Ꮡx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileFunc(this ж<compiler> Ꮡc, ж<Func> Ꮡe) => gojq_package.compileFunc⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compileAssign(this ж<compiler> Ꮡc) => gojq_package.compileAssign⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compileModify(this ж<compiler> Ꮡc) => gojq_package.compileModify⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void compileLast(this ж<compiler> Ꮡc) => gojq_package.compileLast⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any funcBuiltins(this ref compiler c, any _Δp1, slice<any> _Δp2) => gojq_package.funcBuiltins⁔(ref c, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static any funcInput(this ref compiler c, any _Δp1, slice<any> _Δp2) => gojq_package.funcInput⁔(ref c, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static any funcModulemeta(this ref compiler c, any v, slice<any> _) => gojq_package.funcModulemeta⁔(ref c, v, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any funcMatch(this ж<compiler> Ꮡc, any v, slice<any> args) => gojq_package.funcMatch⁔(Ꮡc, v, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileObject(this ж<compiler> Ꮡc, ж<Object> Ꮡe) => gojq_package.compileObject⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error compileObjectKeyVal(this ж<compiler> Ꮡc, /*[2]*/ array<nint> v, ж<ObjectKeyVal> Ꮡkv) => gojq_package.compileObjectKeyVal⁔(Ꮡc, v, Ꮡkv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileArray(this ж<compiler> Ꮡc, ж<Array> Ꮡe) => gojq_package.compileArray⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileUnary(this ж<compiler> Ꮡc, ж<Unary> Ꮡe) => gojq_package.compileUnary⁔(Ꮡc, Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileFormat(this ж<compiler> Ꮡc, @string format, ж<String> Ꮡstr) => gojq_package.compileFormat⁔(Ꮡc, format, Ꮡstr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileString(this ж<compiler> Ꮡc, ж<String> Ꮡs, ж<Func> Ꮡf) => gojq_package.compileString⁔(Ꮡc, Ꮡs, Ꮡf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileTermSuffix(this ж<compiler> Ꮡc, ж<Term> Ꮡe, ж<Suffix> Ꮡs) => gojq_package.compileTermSuffix⁔(Ꮡc, Ꮡe, Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileCall(this ж<compiler> Ꮡc, @string name, slice<ж<Query>> args) => gojq_package.compileCall⁔(Ꮡc, name, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileCallPc(this ж<compiler> Ꮡc, ж<funcinfo> Ꮡfn, slice<ж<Query>> args) => gojq_package.compileCallPc⁔(Ꮡc, Ꮡfn, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error compileCallInternal(this ж<compiler> Ꮡc, any fn, slice<ж<Query>> args, bool @internal, nint indexing) => gojq_package.compileCallInternal⁔(Ꮡc, fn, args, @internal, indexing);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void append(this ref compiler c, ж<code> Ꮡcode) => gojq_package.append⁔(ref c, Ꮡcode);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void appends(this ref compiler c, params ꓸꓸꓸжcode codesʗp) => gojq_package.appends⁔(ref c, codesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Action lazy(this ж<compiler> Ꮡc, Func<ж<code>> f) => gojq_package.lazy⁔(Ꮡc, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void optimizeTailRec(this ref compiler c) => gojq_package.optimizeTailRec⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void optimizeCodeOps(this ref compiler c) => gojq_package.optimizeCodeOps⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void appendCodeInfo(this ref compiler _Δp0, any _Δp1) => gojq_package.appendCodeInfo⁔(ref _Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void deleteCodeInfo(this ref compiler _Δp0, @string _Δp1) => gojq_package.deleteCodeInfo⁔(ref _Δp0, _Δp1);
}
partial class gojqᴛemptyIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this emptyIter _) => gojq_package.Next⁔(_);
}
partial class gojqᴛencoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void encode(this ref encoder e, any v) => gojq_package.encode⁔(ref e, v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void encodeFloat64(this ref encoder e, float64 f) => gojq_package.encodeFloat64⁔(ref e, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void encodeString(this ref encoder e, @string s) => gojq_package.encodeString⁔(ref e, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void encodeArray(this ref encoder e, slice<any> vs) => gojq_package.encodeArray⁔(ref e, vs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void encodeObject(this ref encoder e, map<@string, any> vs) => gojq_package.encodeObject⁔(ref e, vs);
}
partial class gojqᴛenv {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Iter execute(this ж<env> Ꮡenv, ж<Code> Ꮡbc, any v, params ꓸꓸꓸany varsʗp) => gojq_package.execute⁔(Ꮡenv, Ꮡbc, v, varsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ж<env> Ꮡenv) => gojq_package.Next⁔(Ꮡenv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void push(this ref env env, any v) => gojq_package.push⁔(ref env, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any pop(this ref env env) => gojq_package.pop⁔(ref env);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, nint) popscope(this ref env env) => gojq_package.popscope⁔(ref env);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void pushfork(this ref env env, nint pc) => gojq_package.pushfork⁔(ref env, pc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint popfork(this ref env env) => gojq_package.popfork⁔(ref env);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint index(this ref env env, /*[2]*/ array<nint> v) => gojq_package.index⁔(ref env, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool pathIntact(this ref env env, any v) => gojq_package.pathIntact⁔(ref env, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<any> poppaths(this ref env env) => gojq_package.poppaths⁔(ref env);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void debugCodes(this ref env _) => gojq_package.debugCodes⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void debugState(this ref env _Δp0, nint _Δp1, bool _Δp2) => gojq_package.debugState⁔(ref _Δp0, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void debugForks(this ref env _Δp0, nint _Δp1, @string _Δp2) => gojq_package.debugForks⁔(ref _Δp0, _Δp1, _Δp2);
}
partial class gojqᴛexitCodeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref exitCodeError err) => gojq_package.Error⁔(ref err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static any Value(this ref exitCodeError err) => gojq_package.Value⁔(ref err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ExitCode(this ref exitCodeError err) => gojq_package.ExitCode⁔(ref err);
}
partial class gojqᴛexpectedArrayError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref expectedArrayError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛexpectedObjectError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref expectedObjectError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛexpectedStartEndError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref expectedStartEndError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛexpectedVariableError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref expectedVariableError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛflattenDepthError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref flattenDepthError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛformatNotFoundError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref formatNotFoundError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛformatRowError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref formatRowError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfunc0TypeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref func0TypeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfunc0WrapError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref func0WrapError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfunc1TypeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref func1TypeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfunc1WrapError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref func1WrapError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfunc2TypeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref func2TypeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfunc2WrapError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref func2WrapError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfuncNotFoundError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref funcNotFoundError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛfunction {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool accept(this function fn, nint cnt) => gojq_package.accept⁔(fn, cnt);
}
partial class gojqᴛinputNotAllowedError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref inputNotAllowedError _) => gojq_package.Error⁔(ref _);
}
partial class gojqᴛinvalidPathError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref invalidPathError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛinvalidPathIterError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref invalidPathIterError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛiteratorError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref iteratorError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛjsonParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, @string, error) JSONParseError(this ref jsonParseError err) => gojq_package.JSONParseError⁔(ref err);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref jsonParseError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛlengthMismatchError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref lengthMismatchError _) => gojq_package.Error⁔(ref _);
}
partial class gojqᴛlexer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint /*tokenType*/ Lex(this ж<lexer> Ꮡl, ж<yySymType> Ꮡlval) => gojq_package.Lex⁔(Ꮡl, Ꮡlval);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (byte, bool) next(this ref lexer l) => gojq_package.next⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool skipComment(this ref lexer l) => gojq_package.skipComment⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static byte peek(this ref lexer l) => gojq_package.peek⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint scanIdent(this ref lexer l) => gojq_package.scanIdent⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, bool) scanIdentOrModule(this ref lexer l) => gojq_package.scanIdentOrModule⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool validVarName(this ref lexer l) => gojq_package.validVarName⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint scanNumber(this ref lexer l, nint state) => gojq_package.scanNumber⁔(ref l, state);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool validNumber(this ref lexer l) => gojq_package.validNumber⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, @string) scanString(this ref lexer l, nint start) => gojq_package.scanString⁔(ref l, start);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Error(this ref lexer l, @string _) => gojq_package.Error⁔(ref l, _);
}
partial class gojqᴛlimitedWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref limitedWriter w, slice<byte> bs) => gojq_package.Write⁔(ref w, bs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error WriteByte(this ref limitedWriter w, byte b) => gojq_package.WriteByte⁔(ref w, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) WriteString(this ref limitedWriter w, @string s) => gojq_package.WriteString⁔(ref w, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> Bytes(this ref limitedWriter w) => gojq_package.Bytes⁔(ref w);
}
partial class gojqᴛmoduleLoader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<ж<Query>>, error) LoadInitModules(this ref moduleLoader l) => gojq_package.LoadInitModules⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Query>, error) LoadModuleWithMeta(this ref moduleLoader l, @string name, map<@string, any> meta) => gojq_package.LoadModuleWithMeta⁔(ref l, name, meta);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, error) LoadJSONWithMeta(this ж<moduleLoader> Ꮡl, @string name, map<@string, any> meta) => gojq_package.LoadJSONWithMeta⁔(Ꮡl, name, meta);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) lookupModule(this ref moduleLoader l, @string name, @string extension, map<@string, any> meta) => gojq_package.lookupModule⁔(ref l, name, extension, meta);
}
partial class gojqᴛobjectKeyNotStringError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref objectKeyNotStringError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛopcode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this opcode op) => gojq_package.String⁔(op);
}
partial class gojqᴛqueryParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, @string, error) QueryParseError(this ref queryParseError err) => gojq_package.QueryParseError⁔(ref err);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref queryParseError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛrangeIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref rangeIter iter) => gojq_package.Next⁔(ref iter);
}
partial class gojqᴛrepeatStringTooLargeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref repeatStringTooLargeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛscopeStack {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void push(this ref scopeStack s, scope v) => gojq_package.push⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static scope pop(this ref scopeStack s) => gojq_package.pop⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool empty(this ref scopeStack s) => gojq_package.empty⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint index, nint limit) save(this ref scopeStack s) => gojq_package.save⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void restore(this ref scopeStack s, nint index, nint limit) => gojq_package.restore⁔(ref s, index, limit);
}
partial class gojqᴛsliceIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next<T>(this ref sliceIter<T> iter) => gojq_package.Next⁔<T>(ref iter);
}
partial class gojqᴛstack {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void push(this ref stack s, any v) => gojq_package.push⁔(ref s, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any pop(this ref stack s) => gojq_package.pop⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any top(this ref stack s) => gojq_package.top⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool empty(this ref stack s) => gojq_package.empty⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint index, nint limit) save(this ref stack s) => gojq_package.save⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void restore(this ref stack s, nint index, nint limit) => gojq_package.restore⁔(ref s, index, limit);
}
partial class gojqᴛstringIndexNotNumberError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref stringIndexNotNumberError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛtimeArrayError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref timeArrayError _) => gojq_package.Error⁔(ref _);
}
partial class gojqᴛtooManyVariableValuesError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref tooManyVariableValuesError _) => gojq_package.Error⁔(ref _);
}
partial class gojqᴛtryEndError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref tryEndError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛunaryTypeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref unaryTypeError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛunitIter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) Next(this ref unitIter iter) => gojq_package.Next⁔(ref iter);
}
partial class gojqᴛvariableNameError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref variableNameError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛvariableNotFoundError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref variableNotFoundError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛyyParserImpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Lookahead(this ref yyParserImpl p) => gojq_package.Lookahead⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Parse(this ж<yyParserImpl> Ꮡyyrcvr, yyLexer yylex) => gojq_package.Parse⁔(Ꮡyyrcvr, yylex);
}
partial class gojqᴛzeroDivisionError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref zeroDivisionError err) => gojq_package.Error⁔(ref err);
}
partial class gojqᴛzeroModuloError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref zeroModuloError err) => gojq_package.Error⁔(ref err);
}
// </MethodForwarders>
