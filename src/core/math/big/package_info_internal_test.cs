// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using reflect = go.reflect_package;
using Δrand = go.math.rand_package;
// </ImportedTypeAliases>

using go;
using static go.math.big_package;
using static go.math.big_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b6120696e7436343b206220696e7436343b206f757420737472696e677d", "setFrac64Testsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e7436343b206220696e7436343b2070726f6420737472696e677d", "mulRangesZᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b612075696e7436343b20622075696e7436343b2070726f6420737472696e677d", "mulRangesNᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6420737472696e673b207820737472696e673b207920737472696e673b206120737472696e673b206220737472696e677d", "gcdTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b656c656d656e7420737472696e673b206d6f64756c757320737472696e677d", "modInverseTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420696e747d", "bitLenTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e673b206261736520696e743b2076616c20696e7436343b206f6b20626f6f6c7d", "stringTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e677d", "notTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f75742075696e747d", "tzbTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b207072656320696e743b206f757420737472696e677d", "floatStringTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e70757420737472696e673b20666f726d617420737472696e673b206f757470757420737472696e677d", "formatTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7261743120737472696e673b207261743220737472696e673b206f757420696e747d", "ratCmpTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7320737472696e673b206261736520696e743b206672616320626f6f6c3b2078206d6174682f6269672e6e61743b206220696e743b20636f756e7420696e743b20657272206572726f723b206e6578742072756e657d", "natScanTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7320737472696e673b2062617365326f6b20626f6f6c3b207365704f6b20626f6f6c3b207820696e7436343b206220696e743b20657272206572726f723b206e6578742072756e657d", "exponentTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e7436343b207920696e7436343b207120696e7436343b207220696e7436343b206420696e7436343b206d20696e7436347d", "divisionSignsTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78206d6174682f6269672e576f72643b2079206d6174682f6269672e576f72643b2063206d6174682f6269672e576f72643b2071206d6174682f6269672e576f72643b2072206d6174682f6269672e576f72647d", "mulAddWWWTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78206d6174682f6269672e576f72643b2079206d6174682f6269672e576f72643b2071206d6174682f6269672e576f72643b2072206d6174682f6269672e576f72647d", "mulWWTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78206d6174682f6269672e6e61743b206220696e743b207320737472696e677d", "strTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b78206d6174682f6269672e6e61743b2079206d6174682f6269672e6e61743b207220696e747d", "cmpTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b206920696e743b20622075696e747d", "bitsetTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b20692075696e743b2077616e742075696e747d", "bitTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b207920737472696e673b20616e6420737472696e673b206f7220737472696e673b20786f7220737472696e673b20616e644e6f7420737472696e677d", "bitwiseTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b207920737472696e673b206d20737472696e673b206b302075696e7436343b206f7574333220737472696e673b206f7574363420737472696e677d", "montgomeryTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b207920737472696e673b206d20737472696e673b206f757420737472696e677d", "expTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b207920737472696e673b206e2075696e743b207a20737472696e677d", "subMod2NTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b207920737472696e673b207120737472696e673b207220737472696e677d", "quoTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820737472696e673b207920737472696e673b2073756d20737472696e673b2070726f6420737472696e677d", "ratBinTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7831206d6174682f6269672e576f72643b207830206d6174682f6269672e576f72643b2079206d6174682f6269672e576f72643b2071206d6174682f6269672e576f72643b2072206d6174682f6269672e576f72647d", "divWWTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(matrix))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("math/big/arith_test.go", "arith_test.cs", "ABcqlIKCgoLUwsLCwsLCwgABENKCgoKCgoKUgpSAgICwgoCAgMCCgpSCgoKUgoKCgpSCpoKCgpSClIKCgqaQgpC4goKCgoKCgoKUgpSAgIDAgoCAgNCCgoKUgoKClIKCgoKCgpSClIKmgoKCgpSCgpSCgoKmkIKQuIKqgoKCgoKUgpSAgICwgoKClIKCgoKUgoKClIKmgoKClIKUgoK4kLiCgoKU3IKqgoKCgoKUgpSAgICwgoKCgpSCgoKClIKCgpSCpoKCgpSClIKCypC4goKCgoKCgpSClICAgMCCgICA0IKCgpSCgoKUgoKCgpSCpoKCgpSClIKCgriQgpC4goKCgoKCgpSClICAgNCCgICA4IKCgoKUgoKClIKCgoKUgqaCgoKUgpSCgoLKkIKQAAYWooKCqqKClIKUggADFOKSgoKUpoKUgriClIKokqKClKKCppSCuIKCpILulIKmgoKClKiSgoKUAA0cgoKClAAQIoKCgpQAECKUgoKCgoKCgoKmgriCgoKmgoK4goKmkoKCgoKClMiCgoKCgoKCAAoWABk0goKCgoKCpoIADiCCgoKClAAJCIKCgoKUgoIACAoABBCCgoKCAAgKAAcWgoKCggAICgAGFIKCgoKCgriCgoKCgpSCgoKC3AAGGuKCgpSigoKCgpSCggAFEpCUgoIAAiQADQCUgoKClKaCgpSUgoKCgoKCgoKCgoKUAAgGgoKmgoKmgoAACwaCgoKmgoKCpoKAtoK4goKmuJSAtoKCpoKCpoKAtoKCpoKAtoKCpoKAtoKmgoA=", "56-91:1;57-90:1.1;108-151:1;109-150:1.1;171-205:1;215-215:1;216-216:2;236-272:1;288-325:1;289-324:1.1;341-380:1;342-379:1.1;418-467:1;443-453:1.1;782-792:1;864-864:1;880-880:1;884-894:1;899-899:1;913-913:1;922-922:1;931-931:1;939-939:1")]
[assembly: GoPositionMap("math/big/bits_test.go", "bits_test.cs", "ABo4gqaCgoKCpuaCAAgWgoKCAAQSsoKigoKUlIKCgqaC5oIABxSCgoIABBDClpKCgpSCpoKCupKCgoKUtMaClNqCgpSUgpSsxIK6koKCyoKClIKClLiCgqaU9oIAECaCgg==")]
[assembly: GoPositionMap("math/big/calibrate_test.go", "calibrate_test.cs", "ABs4AAwGgoKmgoKC5oKAkqaCgoKCsviCgoCSpoKCgsaCAAgKgoCSpoKCgqL4goCSpoKCgoLCAAkIxIKUgoKClpKClIKmpoKCgoIABBIACAyCgoKCgpSCAAkUgqaCgoKCgoKCgoKCgpSmlIKCyriCgoKCgoKUuIKCgoKCgoKmgpSmlpKCgqaCgpSCgpSCgpSCgpSCgoKClIKY4oKCgpSm", "43-43:1;51-53:1;58-58:1;65-71:1;75-75:1;82-84:1;88-88:1;96-98:1", "", "", "158:17")]
[assembly: GoPositionMap("math/big/decimal_test.go", "decimal_test.cs", "ABAYggAJFoIACgqCAAwigoKCAAoKggAaPpSCgoKAgraCgoCCtoKCgIL+ooKCgoLKgoKCgpKCgg==", "127-132:1")]
[assembly: GoPositionMap("math/big/escape_test.go", "escape_test.cs", "AB4egqaCgpSAgICAgoKkkKaCgoKCgoKCgLCS2oKCgoKCgoCgkg==", "23-27:1;37-37:1;49-49:1")]
[assembly: GoPositionMap("math/big/float_test.go", "float_test.cs", "ABAilIKCgpSmgoKClAAIBoSSgriCuIKCgqaUABQygoKCgpSC7oKCgpQACQaCABQ0goKClICCpICSAAoKgoIADCCCggAJCoIABxaCgoLMwqaUppQACAaCAAoegoKCgoLKgoKClIIACQiCABEsgoKCgoKmgoIACgqCAAcYgoCCpICCpICCAAkKggAPIIKCgsqCgoKUpoKmhJKUtIKUxoKUxrS0pIK4gpS0yKaCgoKCuO6CgszKgoLMAAgKkgBImAGCgoKCgpSCgoKUgpSCvrKCgoKCgoKCyoIACRSCgoK6koKCgoKCyoIACxSCgpSCgoLMkoKCgoKCyoIAEySCgpSCgoLckoKCgoKC2oKSpoKUkpSCAAcQgoKCgpSUgqaClIK4goLuggAKFoKCgoKUlJKCgqaClIKmgoIACgqCggAFFIKCAAoKggAQKoKCggAKCoIAGj6CgoIACgqCAE2kAZSigoKCuIKmgoKCqJKCggALDIKCAEaWAZSigoKCuIKmgoKCqJKCggAPDIIAEi6CgoKClILKgoKCggAJCoIADyaCgoKClIKClIKCuIKCgtyCgoKCyoIACBKCgoKmgoKCyoIACBKCgoKCgpSCyoKCgoKUkoKCgpSC3LgACyDCgpSCgoKUgoKCgoKCuIKCggAIGLKCgoKCgpSCgoKmgoIABRK0koKCgoKmgoKUgoKCgqaCgoKCAAUQpJKCgoKCpoKClIKCgoKmgoKCggAJDIIABhKCgoKCgqaCgoKCAAQUwoKUgoKClIKCgoKCgriClIKCggAMFqIACRiCgoKUgpSCpoKClIKCgoKmgpSCgoKC3IKCgoKCgpSCgqaCgqaCgpSClIKUgsq0gpSUgoKUgpSClKaUgsqAgtqCgoKCgoIABxCYooKCpoKCgoKCpoKCpoKCgoKUgoKClIIABxaygoKCgoKCgoK4gpSCgqqUgoK0goK0goK0goK0pJSygoKCpoKCgoKUlIKClIKCAA4OggAeSoKCgpS0tLS0pIIADR7yABAsooKCgpS0tLS0pIIABRSygoKCgoKCuICCpIKCgoKUtKSC7oKCgpSCgoKUsoKC3IKCgpSCgoKUsoKC", "48-55:1;645-649:1;1641-1649:1;1642-1647:1.1;1830-1835:1;1849-1854:1", "", "433=toBinary/1/3/1,toBinary/2/3/2,toBinary/3/3/3;446=toBinary/1/4/1,int64/1/1/2,toBinary/2/4/2,toBinary/3/4/3,toBinary/4/4/4;458=toBinary/1/4/1,int64/1/1/2,toBinary/2/4/2,toBinary/3/4/3,toBinary/4/4/4;1733=Invoke/1/1/8;1829=Text/1/2/2,Text/2/2/2,Acc/1/1/2", "", "697:55,698:9,1737:86,1738:25")]
[assembly: GoPositionMap("math/big/floatconv_test.go", "floatconv_test.cs", "ABgkgoKUAJEBqgKCgoKUgpSmgoKUgoKCygAPDoIAlAG0AoKCgoKmgpSCuIKCzJKUlAALBoKUAJIBtAKCgoKUgqaCgu6CgoKClIKCAAsMggBw6gGClLS0xLaCyqKCABImgoKC3KKCABYugoKCAA0MggARMIKCgoKCgoKClKaCpoKUgg==")]
[assembly: GoPositionMap("math/big/floatmarsh_test.go", "floatmarsh_test.cs", "ABAgAA0cgoKCgoKCgoKClIKCgoK4gqaCgqaCgoKmgoKmgqaCpoIAChCCgoKAgqSUgoCCtoCCtoKAgsiCgoKCgpSCgoKCgpSCgoKUgoKCgpSCAAkOgriCggAJCoIACRqCgsqCgoKCgpSCgoKCgpSCgoKClIKCgoKUgu6CgoKCgg==")]
[assembly: GoPositionMap("math/big/gcd_test.go", "gcd_test.cs", "AA4gkoKCAAkGgoKUgpSCuKKCgoKCgoKClIKCuIKCgoKCgoKCgoKCgoKC", "26-28:1;29-31:2")]
[assembly: GoPositionMap("math/big/hilbert_test.go", "hilbert_test.cs", "ABMqgoKUpoKClKaCgpSCgoKCpoKCgoKCgpSmpoKCgoKmpoKCgoKCgoKUgoKClIKmpqaigpSCgoKCgpSmpqKClIKCgrimgoKCgpSUpoKCgoKCgoKUgoKCuIKmooI=")]
[assembly: GoPositionMap("math/big/int_test.go", "int_test.cs", "ABcoooKmAAcQAAgSAAcQgoKCgoKCyoKCgoKClILKgoKCgoKCgoKUgsqCgoKClIIADQiCgoKCgpSClIKUggAJCIKCgoKUgr6ypoKCgoKCgoKCgpSUuIKCpqaCooKClIKUpoKC+AAaPoKUlIKUgoK4goKCAAkKgoIAFDCCyqKCggAJCgAIGoKCgoKCgoKUgoKClIKUgqaCgpSClIKmgoKClIKUgqaCgpSClILKgoKClKaCAAcQgoKCgoKmgqaCgsqCgpSCpoKmpoKCuKaClIKmgoK4goKUgqaClIKmgoKU5gAOJIKCpoKCgoKUgpSCABQKuIKUgoKCgoKChLiigoKClIKC+AAOJIKCgoKCpoIACAoATKABgoKClIKUgpSmgpSmgoKmgoKUgqamgoKC3KKCgoKCggAICIKCggAQKIKCgsKCgtyigoKCgoK4goKCgpSCgoKUrLKCuIKUgpSClIKClKaCgoKmgoKClKaCgpSCpoKUpoKCgoKUgqaClNYAESiCgoKUgoKmgoKUgpSCuIKCgoKUgpSCpoKCgoKUgpSCpoKCgoKUgpSCpoKCgoKUgpSCuIKCgoKCgpSCgoKmgIK2gIK2gIIAChQAGjaCgoKClIKUgsqCgoKClIKUgsoAFSyCgoKClIKUgsqCgoKClIKUgsqCgoKClIKUgqaCgoKUgpSC3AANFoKCgoKCgpSClIKmgpSCkoKCgpSCpoKClLSkgu6CgoKClIKCgsoAEyiCgoKCgoKmgoKCgqaUpoKmgoLKABEkgoKCgoKCpoKUgoKmlKaCpoKCAAgKACpcgoKUgoK4goKCgpSCgriCgoKClKaCgoKUpJSmooKCgoKCgoKUgoKClIKUgoKClIKUgoKCpoIACAgADiaCgoKCgoKClIKCgoKCpoKCgvgACRqCgoKClILKooKCgoK4ooKCgoK4ooKCgoK4ooKCgoK8ooKCgoKCpqKCgoKCuKKCgoKCuKKCgoKCgoK4ooKCgoKCggALCIKCgoKClIKCgoKCgoL4AAsegoKCgoKCgoKClIKCAAgKAAcWgrKCgoKCgoKCgriCgoKCgoKUgoKCgtyigoKCgoKCvKKigoKCgriCgoKUgoKCuIKCuIKUgoKmgsKCgoKmgoKCgriCuIK4goKClKaCgoKUuIKCgoIACgyCABMupIKCgoKCggAICoKCgoKClJSClIKmlIKmgoKCgoKUgoKCgriCgoKCgsqCgoK8ooKCgpS4goKCyqKCgoKCuKKCgoKCgriCgoKUgsqigoKCgpSClIKCuIK4goKCyoKCgoKCpoKAkoKmAAkUooKCgriCgqaCgpSmgoKQku6UgoK4goKCgsikggAKCoIAFziCgoK4goK4goI=", "102-102:1;103-103:2;120-120:1;700-705:1;1756-1762:1;1852-1854:1;1881-1883:1;1888-1894:1;1895-1899:2;1896-1896:2.1;1911-1937:3;1933-1933:3.1;1953-1958:1", "", "39=NewInt/1/18/1,NewInt/2/18/1,NewInt/3/18/1,NewInt/4/18/2,NewInt/5/18/2,NewInt/6/18/2,NewInt/7/18/3,NewInt/8/18/3,NewInt/9/18/3,NewInt/10/18/4,NewInt/11/18/4,NewInt/12/18/4,NewInt/13/18/5,NewInt/14/18/5,NewInt/15/18/5,NewInt/16/18/6,NewInt/17/18/6,NewInt/18/18/6;48=NewInt/1/12/1,NewInt/2/12/1,NewInt/3/12/1,NewInt/4/12/2,NewInt/5/12/2,NewInt/6/12/2,NewInt/7/12/3,NewInt/8/12/3,NewInt/9/12/3,NewInt/10/12/4,NewInt/11/12/4,NewInt/12/12/4;535=String/3/4/1,String/4/4/1", "", "1879:51,1880:9,2025:55,2026:13")]
[assembly: GoPositionMap("math/big/intconv_test.go", "intconv_test.cs", "ABYcAEWYAYKCgoKmgoKCpoKCpoLKgoKCgoKmgoKCpoKCpoKCgsqClKSklKaCgoKClJSCgriCgoKCpoLcgoKmgoKCgoKClIKClJSCgpSmgpSCpoKUggAJCgCUAbICgoKCgoKCgqaCggALGAAXMIKCgoKUgpS4goKCgoKCgpSClII=")]
[assembly: GoPositionMap("math/big/intmarsh_test.go", "intmarsh_test.cs", "ABAeAAkUgoKCgoKCgoKCgoCCgqSCgIKCpIIABRCigoKUooKClIKCgpSClIKCuIKCgoKCgoKCgpSCgoKUggAJDIKCgoKUgoKCuIKCgoKCgoKCgpSCgoKUgtyCgoKCgoKCgoKClIKCgpSC3IKCgoKC")]
[assembly: GoPositionMap("math/big/link_test.go", "link_test.cs", "ACAkooKUgoKCgtiClIKCgqaCgoKClIKUlMqCgqaC")]
[assembly: GoPositionMap("math/big/nat_test.go", "nat_test.cs", "ABciABAogoKCggAKFgAJEpSCgoKUqqKCgoKCgoKCgoKCgoK4poKCgoKCgpSCgoKCpoKCgpSCgoKCgpSCgqa2ACVMgoKClKaCgoKCyoKCgriCgoKSgoKUlKKCgpD2gqKCgviCooKUggANCIKCgqKClIKCpoKCooKCuIKigoLKgoKkgoKCgoKU1IKCgoKCgpSCgqaCgoKCgoKmgoKCggAICgAVNIKCpIKCgqaWkoKCgoKCrLKCpIKCgrKUgoKUmrKokoKClKaigoKCgoKCuJSCgoKUgsqCgoKClAAKFAAIEoKCgoKCgoLsAAkUgoKCgoKCggAPDIKUkoKCppKCuJKCgqaSggAKFri4goKCgpSCgsqCgpSCAAgIAEKOAbKCpIKCgoKCgoKUgqaCgpSCgqaCgpTcgoKCgoK4goKCgoK4goKCppQAH0aCgqSCgoKUgoKmgoKmlIKCgpSCgoKCgoLKgoKkgqaSgoK4lIKUpJSCgoKCgpSmAA0cgoKCgoLKooKCgoKCggAICAAUMoKCgoLKABIugoKCgIKklIKC7qKCgoKCgrjcgoKClIIACgoACyKCgoKCgoKCgoKCpLSkgoKUgpSC7oKC3IKCgqKC3IKCpLiCgoKUgqaCgoKmgpSCgoKUgriasoLagpSCgoKClJqygqSCgoKC", "203-203:1;225-235:1;236-243:2;245-251:3;268-279:1;280-288:2;289-295:3;356-358:1;399-401:1;469-474:1;475-479:2;481-486:3;487-491:4;720-732:1;743-748:1;899-901:1;924-949:1;964-968:1", "", "134=natFromString/1/9/16,natFromString/2/9/17,natFromString/3/9/18,Repeat/1/7/24,natFromString/4/9/24,Repeat/2/7/25,Repeat/3/7/25,natFromString/5/9/25,Repeat/4/7/26,natFromString/6/9/26,Repeat/5/7/32,natFromString/7/9/32,Repeat/6/7/33,natFromString/8/9/33,Repeat/7/7/34,natFromString/9/9/34;885=Repeat/1/4/19,Repeat/2/4/20,Repeat/3/4/21,Repeat/4/4/22;915=Repeat/1/2/19,Repeat/2/2/20")]
[assembly: GoPositionMap("math/big/natconv_test.go", "natconv_test.cs", "ABAggoK+sqaUlLS4gqamgoKCgqb2AAwihJKCgpSCgoKmgoKCpoKClIKUggAPCgBv8gGCgoKCgpSClIKUgpSCgoKUggAGdpKCgoKUgriCgoKCkoKmgriigoK4goKCgpSSgsqCgqSCgoKClJKCgpSCgpSUgsqUgoKkgoKCgpSSgoKCgpSCypSCkoC2goDIooKCgoKUgoKCgoKCgpSCuIKCgqaCgoKCgsqCgqSCgoKClIKCgoKmgqY=", "76-81:1;77-79:1.1;322-325:1;345-349:1;362-376:1;391-401:1;408-408:1;412-412:2", "", "80=Invoke/1/1/5", "", "81:52,82:13")]
[assembly: GoPositionMap("math/big/prime_test.go", "prime_test.cs", "AA0cAB9AAEmQAYKClKaCgoKUgoKCuKKCgoLKgoKSgoKmgpQACQiCgqSCgpKCyqKCpqKCptSCgqTI1IKCpMiUgoKCgoKUgqaCgoKCgpSCpoI=", "148-157:1;149-153:1.1;167-171:1;174-178:2;179-183:3;191-191:1;201-201:1", "", "152=Invoke/1/1/9", "", "154:63,155:17")]
[assembly: GoPositionMap("math/big/rat_test.go", "rat_test.cs", "AAsYgqKUgqaAgraAgraCgIK2goCCtoKAgsiCgqaClIKCgpKClIKCggAICgALHoKCgpSCgsqCgoKCgpSCgoLKgoKCgoKUgoKUgoLKgoKCgoKUgoKCyoKCgoKClIKUgoKCAAkUgoKCgpSC+AAkMIKCgpSClIKUgpSClIKUgoKmgoLKgoKCgoKCpoKCgoKCpoKCgoL4AAkagoKCgsqUgoKCgriCgoK4goKCuIKCgriCgoKCgriCgoKCpoKCgriCgoK4goKCuIKCgoKCuIKCuIKCgriCgoKCuIKCgriCgoKCgoK4iAALEpKCpoKCgoKClIKCgpSUgpSUuO6IAAsSkoKmgoKCgoKUgoKClJSClJS4AAYSooKCgs6igpSCgoKUgoLOooKUgoKClIKCzJKCrLKmuIKmgoKCgoKUgoKUgoKUgoKUrLKmuIKmgoKCgoKUgoKUgoKUgoKUpoKUggAHEIKCpsqCgsqCAAgSgoKCgpSCgpSCgsqC3IKCgoKUgoKUgoLKooKCAAgMopiioqKiouyCgoLKgoKCgoLGgoKmgg==", "44-48:1;711-711:1;712-712:2;713-713:3;714-714:4;715-715:5;716-716:6;735-741:1", "", "464=Ldexp/1/1/1;513=Ldexp/1/1/1;668=NaN/1/1/1,Inf/1/2/2,Inf/2/2/3", "", "56:47,57:9")]
[assembly: GoPositionMap("math/big/ratconv_test.go", "ratconv_test.cs", "ABskACZegoKCgoKUgpSClIKCgpSCAAkUACpWAC9ggoKClIKUgoKCgqaCgoLcgoKCgriCgoKCgpSCgoKUlJSCAAkKABMwgoKUgu4AwwGMA6LmgqKCgpSmgoKClMqCgsoACQzIgriUuKaCyoKigoKUpoKCgpTKgsoACQzIgriUuKaCyoKCyoKCggAJCoKCAAwggoIACgiCACNSgqaCgoLKgoKCgpSCgqaCgtyClIKClpKUgoKCgu6ClIKClpKUgoKCgu6ClIKCgpaSlIKCgoI=", "711-718:1;733-740:1;756-763:1", "", "278=Repeat/1/2/165,Repeat/2/2/175")]
[assembly: GoPositionMap("math/big/ratmarsh_test.go", "ratmarsh_test.cs", "ABAegoKCgoKCgoKAgoKkgoCCgqSCzqKCgpSigoKUgoKClIKUgoK4AAsY7oKCgoKCgoKClIKCgpSC3IKCgoKCgoKClIKCgpSC3ILKgoLKgoKCgoKCgoKClIKCgpSC")]
[assembly: GoPositionMap("math/big/sqrt_test.go", "sqrt_test.cs", "AA4gooKClJSCgoKCAAkKggASLIKClIKCgoIADyCCgqaClIIACw6CAAQQgoIABRKSgoKCooKC", "119-124:1")]
// </GoSourcePositionMaps>

namespace go.math;

using static go.math.big_package;
using static go.math.big_internal_test_package;
using reflect = go.reflect_package;
using Δrand = go.math.rand_package;

[GoPackage("big")]
public static partial class big_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸgob() => builtin.initPackage(typeof(encoding.gob_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸxml() => builtin.initPackage(typeof(encoding.xml_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsysinfo() => builtin.initPackage(typeof(@internal.sysinfo_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(go.math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrandꓸv2() => builtin.initPackage(typeof(go.math.rand.v2.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸquick() => builtin.initPackage(typeof(go.testing.quick_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(big_internal_test_package.Bits)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class big_internal_testᴛBits;
[GoMethodHost(typeof(global::go.math.big_package.Float)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class big_internal_testᴛFloat;
[GoMethodHost(typeof(big_internal_test_package.matrix)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class big_internal_testᴛmatrix;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class big_internal_testᴛBits {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Bits add(this Bits x, Bits y) => big_internal_test_package.add⁔(x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Bits mul(this Bits x, Bits y) => big_internal_test_package.mul⁔(x, y);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Bits norm(this Bits x) => big_internal_test_package.norm⁔(x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.math.big_package.Float> round(this Bits x, nuint prec, global::go.math.big_package.RoundingMode mode) => big_internal_test_package.round⁔(x, prec, mode);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<global::go.math.big_package.Float> Float(this Bits bits) => big_internal_test_package.Float⁔(bits);
}
partial class big_internal_testᴛFloat {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint64 uint64(this ж<global::go.math.big_package.Float> Ꮡx) => big_internal_test_package.uint64⁔(Ꮡx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static int64 int64(this ж<global::go.math.big_package.Float> Ꮡx) => big_internal_test_package.int64⁔(Ꮡx);
}
partial class big_internal_testᴛmatrix {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.math.big_package.Rat> at(this ref matrix a, nint i, nint j) => big_internal_test_package.at⁔(ref a, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void set(this ref matrix a, nint i, nint j, ж<global::go.math.big_package.Rat> Ꮡx) => big_internal_test_package.set⁔(ref a, i, j, Ꮡx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<matrix> mul(this ref matrix a, ж<matrix> Ꮡb) => big_internal_test_package.mul⁔(ref a, Ꮡb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool eql(this ref matrix a, ж<matrix> Ꮡb) => big_internal_test_package.eql⁔(ref a, Ꮡb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref matrix a) => big_internal_test_package.String⁔(ref a);
}
// </MethodForwarders>
