// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using crypto = go.crypto_package;
using exec = go.os.exec_package;
using io = go.io_package;
using net = go.net_package;
using reflect = go.reflect_package;
using testing = go.testing_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.crypto.tls_package;
using static go.crypto.tls_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b41637475616c20737472696e6720226a736f6e3a5c2261637475616c5c22223b20457870656374656420737472696e6720226a736f6e3a5c2265787065637465645c22223b204973556e657870656374656420626f6f6c20226a736f6e3a5c2269735f756e65787065637465645c22223b204572726f7220737472696e6720226a736f6e3a5c226572726f722c6f6d6974656d7074795c22227d", "bogoResults_Tests")]
[assembly: GoDynamicTypeLift("7374727563747b616c676f20737472696e673b206365727420737472696e673b206b657920737472696e677d", "keyPairTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e205b5d627974653b20676f6f6420626f6f6c3b2065787065637465644c656e20696e747d", "paddingTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e677d", "hostnameInSNITestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6d752073796e632e4d757465783b2061646472206e65742e416464723b206368206368616e206e65742e436f6e6e7d", "localListenerᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73657475702066756e63282a63727970746f2f746c732e436f6e6669672c202a63727970746f2f746c732e436f6e666967293b206578706563746564436c69656e744572726f7220737472696e673b207665726966792066756e63282a74657374696e672e542c20696e742c202a63727970746f2f746c732e436f6e6e656374696f6e5374617465297d", "getClientCertificateTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73657475702066756e6328636f6e666967202a63727970746f2f746c732e436f6e666967293b2063616c6c6261636b2066756e6328636c69656e7448656c6c6f202a63727970746f2f746c732e436c69656e7448656c6c6f496e666f2920282a63727970746f2f746c732e436f6e6669672c206572726f72293b206572726f72537562737472696e6720737472696e673b207665726966792066756e6328636f6e666967202a63727970746f2f746c732e436f6e66696729206572726f727d", "getConfigForClientTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<base64Flag, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<brokenConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<brokenSigner, crypto_package.Signer>(Promoted = true)]
[assembly: GoImplement<changeImplConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<discardConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<go.crypto.tls_internal_test_package.zeroSource, io_package.Reader>]
[assembly: GoImplement<hairpinConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<intSlice, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<messageOnlySigner, crypto_package.Signer>(Promoted = true)]
[assembly: GoImplement<opensslInput, io_package.Reader>]
[assembly: GoImplement<opensslOutputSink, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<readerFunc, io_package.Reader>]
[assembly: GoImplement<recordingConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<replayingConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<serializingClientCache, global::go.crypto.tls_package.ClientSessionCache>(Pointer = true)]
[assembly: GoImplement<slowConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<stringSlice, flag_package.Value>(Pointer = true)]
[assembly: GoImplement<writeCountingConn, net_package.Conn>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(changeImplConn))]
[assembly: GoFieldAccess(typeof(fipsCertificate))]
[assembly: GoFieldAccess(typeof(hairpinConn))]
[assembly: GoFieldAccess(typeof(opensslOutputSink))]
[assembly: GoFieldAccess(typeof(recordingConn))]
[assembly: GoFieldAccess(typeof(testGetClientCertificate_serverResult))]
[assembly: GoFieldAccess(typeof(testQUICConn))]
[assembly: GoFieldAccess(typeof(writeCountingConn))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("crypto/tls/auth_test.go", "auth_test.cs", "ACMcgrjKuMoAFkCCgoKUgpSCgpSClIKClIKUgqam3AAeRoKCgsqCgoKUgIKkgIK2goKUgIKkgILIgoK8ooKCgpSClII=")]
[assembly: GoPositionMap("crypto/tls/bogo_shim_notunix_test.go", "bogo_shim_notunix_test.cs", "AAoSgg==")]
[assembly: GoPositionMap("crypto/tls/bogo_shim_test.go", "bogo_shim_test.cs", "AC9MgpSUgoKClJSCgpSCgoKUlJSUgpSCgpSClIKCgoKCgoKCgoKCgoKCgoKClJSCgoKUgoKCgoKUlIKUuoKCgqaCpoKCyoKCgqaCpoKCgpSCyoKCgqaCpoKClIKClIIAEAaCgoKmypaSgqYACxiElJSCgoKUpoKmuIKCgoKCgoK4goKCgoKCgtyCgoKCgriCpoKUgqaCpoKSgpSClLiCgoKUgoK4lIKCgpSCgrimgoKCgpSCgoKUgqaClIKmgoKmgoK4goK4goKmgoKClIKCpgAHEIKCpoKClKaCgoKmgoKUpoKC3IKmgoKCgoKUgoKUgqbKlIKClIKUgoKClIKmpoKCgqaCpoKUgpSCgoKCgoKCpoKmgqaCpoK4goKClILKgoKClIK4ngAIBJSCgqaCgoKCuAAOBqKClIKU3IKmgoKClKaCgqaUAAkUgqaCgu6CgoKUpoKCpoKC7gARJMSigpSClIKUgoK4lIKCABEW0pSAgoKmgoKCtpSCgpSUgoKAgraCgoCCtuaC3JKCgpSk", "207-228:1;291-303:2;304-316:3;646-660:1;665-667:2", "", "220=NewLRUClientSessionCache/1/1/6;620=Join/1/1/3,Sprintf/1/3/3,Executable/1/1/4,Sprintf/2/3/4,Sprintf/3/3/8;781=Unix/1/1/2,Format/1/1/2", "794:17")]
[assembly: GoPositionMap("crypto/tls/cache_test.go", "cache_test.cs", "ABUagoKCgqaCgpSCgpSCpoCCtoKCgoKktIKCAAsW7oKClMqCgpQ=", "36-59:1")]
[assembly: GoPositionMap("crypto/tls/conn_test.go", "conn_test.cs", "ABEcgorKpuQADiaCgoKUgoKCgpSClIIAFBaCAA0clIKCgqamgqaCgpS4gIKkgIKkgIKkgILKkpSCgpSCgpCS6IKUgoCCgqSUgoKUgoKClIKCpoKCpoKCgqamgpSAgqSm3ICCpICCtoKCyriCgoKClIKUgriClJSClIKCgqaClIKCgqaCgoKCpoKCACUUgoKmpoKClIKUpqaC1IKCgpSClKKCgoKUgqaCgoKmlIKClJiigoKUkoKCgpSCgoKUgoKCpoKAgqSCgIKk", "92-99:1;101-111:2;137-137:1;138-181:2;283-285:1;301-309:1;332-348:1", "", "19=roundUp/2/5/1,roundUp/3/5/2,roundUp/4/5/3,roundUp/5/5/4;87=fromHex/1/3/3,fromHex/2/3/6,fromHex/3/3/9;218=Repeat/1/3/1,Repeat/2/3/2,Repeat/3/3/3", "167:21", "157:62,158:9")]
[assembly: GoPositionMap("crypto/tls/ech_test.go", "ech_test.cs", "ABUcgr6CgpSCgpSC/IKCgpSCgpSCggAJCIIACBKUgoKCgoKClIKUgoKCgpSCgoK4ppKCkpKC3AAOENzu7u6C7oKCggAIEoKCAAgMsoKCgoKUgg==", "64-89:1;69-71:1.1;72-74:1.2;75-87:1.3;78-80:1.3.1;82-86:1.3.2;83-85:1.3.2.1;91-100:2;93-99:2.1;94-98:2.1.1;109-111:3;115-117:4;122-124:5;129-131:6;136-139:7;144-151:8;146-150:8.1;147-149:8.1.1;156-161:9;158-160:9.1;165-175:10")]
[assembly: GoPositionMap("crypto/tls/fips140_test.go", "fips140_test.cs", "ACo+goKClKaCgoKmpoKCgpSCgpTmgoKClIKCgoKCggARDIKCgoKCgoKCgoKCpoKUgtySgoKCppKCgoKmgriCAAoGgoKClKSktpq4lJSkpKTIgpS2pKTIgoKCpqaCAAEUtqSkAAgIgoKUgoKClIKUgpIAChaCpqKmooKClMqC+JSCgoKUgpKClKKCyqKCgoKC3IK4soKCgoKygpSCgoLmgoKUgpSUgoKClJSClIKCtIKCtIKCpKaUkoKCypKCgoKmgu6ClJSCpriCgpSUgoKClKKCgoKUgoKmgpSCgqaCgqaCgqaCgqYAHgSmgsqCgpSClIKCgpSClIKmgoKCgpSCgpSUgoKUpoKU3IKCgpSCgpSUgoKUpoKU7oKU0oKm0oKmgqaCgqaCgoKUgoKCgoKigoKCgpSCuIKCgoKClIKCgoKCsoKCgoKUgriCgpSygqayggAKGoKCgpSmgoKClAAMGqKCgoKClAALGIKUgqaCgoKClIKmgoKUgrSCxLaCgpSCgqaCooK4AAcUggAVKJQAHTiCgoI=", "78-99:1;79-98:1.1;101-106:2;108-113:3;217-244:1;233-235:1.1;237-243:1.2;260-279:1;264-268:1.1;271-278:1.2;292-295:1;303-305:1;306-308:2;312-358:3;338-343:3.1;346-357:3.2;449-474:1;477-501:2;508-511:3;513-516:4;537-548:5;561-572:6;577-580:7;582-585:8;682-686:1", "", "265=defaultCurvePreferences/1/1/5,generateKeyShare/1/1/6;759=NewInt/1/1/1,Unix/1/2/5,Unix/2/2/6", "464:15", "373:66,374:9,376:81,377:9")]
[assembly: GoPositionMap("crypto/tls/handshake_client_test.go", "handshake_client_test.cs", "AEp8goKUpKSkyAAMGoIADBaCgpSCgoKmgpSClKamggApVJzygoKUgpSCgpSCgqaClIKUgoKCjNKUgoKCyoKCpoKCgoKCuIK4goKCgoKCgq7CgsiClJSCgoKCprjmgqaigoKUkqaigoKCgpSCgoKClIKSgriCgpSmgoKUgqSAgoK2toIAChaCppSilIKUgoKClKaCgqaCgqaClJSCgpSmgoKCppSilIKUgoKmgoKUlLiClJSAgoLIgoLcgoK4goKCgoKUkoKCgoKClIKU2KKCgoKCgqamtIKClIKUAAgGggAIBoIACAaCAAgGgqaCuIKCpoK4poK4poK4goKmgtyCgqaC3KaC3KaCuKaCuKaC3KaCgpTcgqaCgpTcguaCgpTKgpS4poKClNymgoKUAAcQpoK4lIK4lIK4poLKpoLKgpSCgpTcgqaCgoKU3IKUAAcQgoKUAAcQpoKCgpTcgoKUAAcQgq7CgoKUgpSUvJQABxCCpoKCgpTupoLKpoKAkoAAMwaCgriC7oKCpoKUAAgSkoKCgpSClIKUkriWkoKUkpSCgoKUpoKCgoK4goKCgriCgoKCpoKClIKUgoKCgoKUpoKClIKCgriCgoKCgoLcgoKUlILK3JS4goKCpoK4goLugqYACBKCgoKCgoK4goKCgpSUgpSCggAHEoKClIKCgpSCgoKUpoKCgpSCgoKUgoKClKaUgoKmgpSCgsqClIKCyoKCgILIgoCCyIKAgsiCgIKkgoIACgqCpIKClIKClIKUspSCgpSClICCtoKUgoKUAAoMgpSCuIKmgqSClIKUgpSylIKClIKUgIK2gpSCgoKCuIKmgoKUAAcQgpSmgua4gpSiyqaCgIKklIKAgrbclO6ClICCAAgOgpSCgsrayoKUgoKmpgALDIKC7oKUgpSmpoKClO6mgoKU7qaCgpTugqaClIKUuOaCuIKCgpSmgoLWABMsgrKUkqaCgIKklIKAgraClIKCgpSClIIACAq4gpSiuKaCgIKklIKAgtrKlO6ClICCyIKAkoAADgaCgoKUgpSClIKUgpSCgpSClKYAEhCCkoKClIKUuJKCgpSClIK4gpSClO6CgpKCgpSClLiCkoKClIKUgriClIKU7oKSgriSgu6CkoK4gpKCgpSClIK4gpSClMqUlIKClIKUpO6CgpQACBKUooKClIKUgoKUgpSCpoK4goCSgAANBpSSgqaClJSCgpSClIKUgoKUgpSClIKmAC4OgrqCuoKUgpSClILcgrqmgtymuoLcpoKCgILagIKkgriClIKUgtyCuoK6gpSClIKUgtyCuoKmgtyCpoK6gtyClrqCgqaClILcgoKmgpa6gpSC3LKClKTCgoKCgoKCgoKCgoKUgoKmgoKCgoKCgoKClAArJJSCgqaCppSygpSigoKmgoKClJQAJhiCgqaCgJKAtoKClIKUooKCgoKmgoKUgpSCgoKUgqaAgraAggALCIKClIKUpoKC2rKCgqaCgqaCgpSClIK4goKUuIKUkoKAgraCgIK2gqaCgpSCooKCpsKCgoKUgqaCgpSClAAJCAAFFIKCgpSClMqCAAcQgoKClMqCAAcQAAcUgoKUuMqC3IKAkoAACAaUgoKmgoKCgoKCgoKUgoKUpoKCloqClLKCgpSCgpSClIKUlIKCgoCClKSCgoKU+soAFyyClIKClIK4goKCooKClIKCgoKmuIKAkpSCgoKCgtaCgIKkgpSAgqSAgqSAgqSAgqSAgqSAgqSCgIKkgIK2uIKAkoC2lIKClIKC7oKCgoKUgoK4gqaCyoKCgoKUgriCpoLcgriCgoKUgpSCAAkQsoKCgoKygoKUpoKClIKUgpSCgpToogAVMrKSgsqCpoKClIKUgoK4psqCACQSggA+bIKUlIKCgqaCgoIADwiUgoKClO6SgpSCgqaC3IKCgoKClAAeVrKClLKCgqaCgoKUgpSCgoIACQyUgpSClJSCgoI=", "300-304:1;346-373:2;390-405:3;628-633:1;799-804:1;844-844:1;845-845:2;879-894:1;896-898:2;899-902:3;903-905:4;906-912:5;923-923:6;931-931:7;954-954:8;958-958:9;966-966:10;1172-1180:1;1189-1205:2;1223-1231:1;1240-1246:2;1262-1268:1;1281-1288:1;1341-1356:1;1372-1380:1;1423-1435:1;1445-1452:1;1485-1487:1;1524-1530:1;1568-1568:1;1569-1569:2;1573-1597:1;1606-1618:2;1608-1617:2.1;1619-1641:3;1620-1640:3.1;1645-1658:4;1648-1657:4.1;1659-1682:5;1661-1681:5.1;1686-1692:6;1688-1691:6.1;1693-1698:7;1694-1697:7.1;1702-1708:8;1704-1707:8.1;1709-1732:9;1711-1731:9.1;1770-1788:10;1795-1795:1;1796-1796:2;1811-1820:1;1821-1833:2;1841-1846:3;1843-1845:3.1;1847-1852:4;1849-1851:4.1;1853-1866:5;1869-1874:6;1871-1873:6.1;1875-1877:7;1878-1882:8;1885-1887:9;1888-1892:10;1889-1891:10.1;1893-1897:11;1900-1902:12;1903-1918:13;1905-1917:13.1;1919-1929:14;1932-1937:15;1934-1936:15.1;1938-1943:16;1940-1942:16.1;1944-1957:17;1960-1965:18;1962-1964:18.1;1966-1969:19;1970-1974:20;1977-1980:21;1981-1986:22;1983-1985:22.1;1987-1991:23;1994-2002:24;1996-1998:24.1;1999-2001:24.2;2003-2007:25;2008-2015:26;2018-2022:27;2023-2031:28;2025-2027:28.1;2028-2030:28.2;2032-2039:29;2049-2066:30;2114-2118:1;2145-2145:1;2146-2146:2;2156-2162:1;2206-2210:1;2240-2253:1;2260-2264:2;2266-2274:3;2369-2369:1;2370-2370:2;2410-2420:1;2487-2491:1;2504-2504:1;2553-2553:1;2554-2554:2;2643-2647:1;2696-2699:1;2706-2721:1;2862-2864:1;2869-2871:2;2878-2880:3;2885-2887:4;2891-2914:5;2895-2899:5.1", "", "232=BEUint16/1/1/1,Sprintf/1/1/1;272=IPv4/1/1/1;998=NewLRUClientSessionCache/1/1/3;1627=Clone/1/1/2;2000=NewLRUClientSessionCache/1/1/2;2996=NewLRUClientSessionCache/1/1/2;3312=NewInt/1/1/1,Invoke/1/2/4,Add/1/2/4,Invoke/2/2/5,Add/2/2/5", "312:17,352:17,386:25,432:25,487:21,1321:21,1383:21,3078:17", "333:57,334:13,2908:55,2909:9")]
[assembly: GoPositionMap("crypto/tls/handshake_messages_test.go", "handshake_messages_test.cs", "ABcoAAQsgoKCgpSmgpSCgrKCgpSCgoKCpoKCgoKm3IKUAAcQlLS2goKm3IKCggAIEoKCgoKClMqCgoKUpoKCpqKCgoKCgoKCgpSUgoKCgqaCgoKCpIKCgpSmgpSClIK0gpSCgpSClIKkgpSCgoKClJS07IKUgpSCgoKCtIKUgqamooKCgoKCgpSClIKUgqaCxoKClIKUgpSClIKCgpSClIKClIKUgqamopSClIKmpqKCgoKCtKaigoKCtKaigoKCgqaigoKmooKCpoKCgqaigoLKgoKClIKCgpSmooKCgpSUgoKCgoK0gpSClIKClKaClIKCxoKCgpS4gpSCgoKmlKaCgoKClIKmgoKmooKCpqKCgoKCgoKUpqKCgpSClIKUgpSCgoLGpqKCgsaCgpSCgoLY9qaCgsqUgoK4goKmgpSCpoKCpoKUgui4gsqUgoL4goKClIKCpoKClIKCABEIgpQAK1yilIKClIKClIKCpoKClIKmgpSC", "56-118:1;646-677:1", "", "541=Intn/1/1/1,randomBytes/1/1/1;553=Intn/1/1/1,randomBytes/1/1/1")]
[assembly: GoPositionMap("crypto/tls/handshake_server_test.go", "handshake_server_test.cs", "AC1CgoKqooKmgoKSgoKUgpSUgoKCgtyClIKUgqbKgpSCpoKCgoKUgviCptSCgoKyyu6C3OaC3KaC3KaC5oLupgAHEIKCgoKClLiCpqYABxCClLiCgoKCpoKUAAcQgpSygoKCpoKCgpSCpoKUgsqUpoKmgriCuAAPIIKCsoKCgpSCgoKUpoKCgoKCgIKkgoKUggAQCKYABhrEgoKUkgAIEoKCsoKCgoKClIKCgpSmgoKCgoKCgIKkgoKUgoKmgu6CgpKCpoKCgriCgpSCgoK4gri4goKUgqaCgoKCAAgIgpTcgpSClKa4goKUgriCgJKAtoKCAAgQpoKClIKClIKCyoKAkoC2gsoACRSCgoK4goKUgriCgoKUgriCgpSCuIKCgpSCACBC2uK4gpSklIKCgpSCgoKCgoKCgqaCooKCgpSmgrSClLSmuKaCpqKCgpSSpqKCgpSCgoKClIKSgriCgpSUgoKUlIKCgoKAgraCppSCgoKCgoK4poKCuIKCgoKClJKCgoKmgoKUlLSCgpSCgpSClKaCpoKmgqaCpoK4goKmgriCpoK4gqaCuKaCuKaCuJSCuJSCuKaCgoKCgpTKgoKmgoKUyoKmgoKUyoIACAaCgpSCgoKCgoKCpsqClIKUgpSmAAgMsoKYooKCgoKCgqbKgpSClIKUpqaCgpQABxCClKaCpoKClAAHEIKmgoKU7oKUpoKmgoKU7oKUpoKssriqoqaCgpKClMquwpSGygAJDLKGtIKykoIADBrugoK4lIKCgpSUlLiC/KKUgpjuAAoKopSChpTcuJTc5oKClMq4gpS4gpSClIKU3IKUuILUgoKUlNzKgpS4goKClIKCgoKUgrjupoLKgoKClKaCgqaCuKa4uIKUyqaCgoKCgpTKgqaigoKCgoKClIKCkoKCgoKUgoCCpIKUgoKCgoIADwqCgqaCgqaCuIKCpoK4goKmgriCkpSCpoLcgpSCgoKCgoKCgoKCgoKmgpTKgpTugpTugpTugpTuggAJBIKUAAcQlJSCooKCgpSUgoKCyoKUgpSUgqaCgqaClAAIBAAPMqaC7oKUpoKCgriClMqCgqamgoK4gpTKgoKClLKCpoKSgoKUgpSygoKUgpSUgoKUgoK4goKC3IKCgqKClIKCgoKm6IKCgoKCgoK4goKCggAVCIIADCSCpoKCgrKCgoKCgoKUgoKmgoKClIIACBCCgpSCAAsIgpSCgKQAZdgBspKCAA8ggoKmgrgACASClIKApAA6gAGykoKCAA0cgoKmgrjasoKCgoKygoKUpoKClIKUgpSCgpSe0oKCgoKCkoKC0oKCgoKSgpSCyoKCgoKU1qSCgoKCkoKUgsqCgoKU1qSClPSCgpSCAAsIgpSS7oKClIKCpu6CgpSCgoKmlKLClIKCyIKCgpaClIKCyIKCgoKCgqiCgoKClIKUgriClJSCyJaClLiCpoKClIK4goLugoKUgoKUgoKUgoKm7oKClIKCpoKCyJaCgoKCooKUgoKClIKUgoLIgoKCloKUgoKCgpSClIK4gpS4lIKmgoKUgriCgu6CgpSCgpSCgpSCgqbugoKUgoKmgoLIloKCgoKUgoLIgoKCloKUgoKCgpSClIK4gpSCgpSUgg==", "47-56:1;229-243:1;291-304:1;344-394:1;356-371:1.1;400-403:1;456-464:1;480-480:1;481-481:2;513-513:1;514-514:2;641-648:1;693-697:1;913-917:1;923-934:2;952-956:1;962-973:2;988-994:1;1026-1031:1;1047-1052:1;1077-1080:1;1096-1098:1;1118-1158:1;1149-1156:1.1;1172-1174:1;1192-1194:1;1230-1235:1;1252-1257:2;1279-1284:1;1318-1325:1;1386-1392:1;1411-1414:1;1415-1424:2;1416-1419:2.1;1420-1423:2.2;1425-1434:3;1426-1429:3.1;1430-1433:3.2;1435-1444:4;1436-1439:4.1;1440-1443:4.2;1445-1457:5;1449-1452:5.1;1453-1456:5.2;1545-1552:1;1673-1677:1;1681-1684:2;1713-1716:1;1773-1781:1;1814-1814:1;1925-1951:2;1959-1959:1;2026-2051:2;2063-2067:1;2101-2127:1;2106-2115:1.1;2131-2140:2;2157-2159:1;2160-2162:2;2168-2203:1;2204-2271:2;2205-2270:2.1;2217-2219:2.1.1;2235-2237:2.1.2;2239-2251:2.1.3;2263-2265:2.1.4;2278-2280:1;2281-2283:2;2334-2336:1;2341-2349:2;2362-2364:3;2368-2380:4;2396-2398:1;2399-2401:2;2452-2454:1;2470-2472:2;2476-2488:3", "", "595=NewLRUClientSessionCache/1/1/3;692=IPv4/1/1/1;1239=PublicKey/1/1/6,Bytes/1/1/6;1449=Clone/1/1/3;1938=testingKey/1/1/9;2234=PublicKey/1/1/9,Bytes/1/1/9;2412=Add/1/1/2;2428=Add/1/1/3;2537=Add/1/2/2,Add/2/2/3;2561=Add/1/2/3,Add/2/2/4;2657=Add/1/2/2,Add/2/2/3;2681=Add/1/2/3,Add/2/2/4", "472:15,700:17,766:17,846:21,2271:17,2311:17,2320:21", "785:57,786:13,2011:59,2012:9,2163:64,2164:9")]
[assembly: GoPositionMap("crypto/tls/handshake_test.go", "handshake_test.cs", "ADNcgoKCgpSWlJSUgoKUpoKCAA4OooKmgoKCpoKCpoKCgoKCgoKClAAkGqKClJSClIKCgpSUgpaigpSUgpSCgoKUlIKYpIKCgpKClIKCgpSCgoKClIKClJTmopSCgqaCgoKU3IKClJSCgpSUgoKCgpS4gqYAChaUooKUgoKmgoKCgoKUpqaigpSCgqaCgpSCgoKUpqKClIKClKaCgoKC1pKCgpSCgoIADhqCgoKClIKClLiUgoKUlIKEkoKSgoKCpoKUlIKClIK0goK2goCSkJKUgvqC7IKCpoKCgqbKgoKCgoK4lIKCpuampoKClIKClIKCgpSCgsqUAAkUgoKCgoKCgoKUgraUlNrmwoKCgqKCgoKCgpSQkoKCgpSCyoKCgoKCgoKUgqaClIKmgoLclJSUlJTalJSUlJSUpJQAEyIAJEAAGy4ACQrugpKCgoKCpsqClIKmgoKmgpSmgoKAgoKCyKaCkpSCgqaCgqaClKaCgoCCgoLIypSSlIKClJSCgqaClKaCgoCCgoLMwoKCgoKUlIKCgoKCgoKCgvaCspSCgoKCgpSCspSCpoKUlIKUgoKmgoCCpJSCgoKC", "61-66:1;69-71:2;378-378:1;379-379:2;412-418:1;459-459:1;498-519:1;506-506:1.1;662-691:1;706-723:1;741-759:1;795-837:1;805-810:1.1", "", "535=allCipherSuites/1/1/5", "414:21,557:21", "596:55,597:13")]
[assembly: GoPositionMap("crypto/tls/key_schedule_test.go", "key_schedule_test.cs", "ABQilIKCgoKCpoKCgoKCgoK4lJSUgIKkgIK2lJSAgqSAgraUlICCpICCpICCtpSAgsySgoKUlIKCgoKUABAGgpaWpoKCgpSC", "86-91:1")]
[assembly: GoPositionMap("crypto/tls/link_test.go", "link_test.cs", "ACQgkoKUlAAwYoKCgrKSgpSCgoKCpoKCgoKUgoKmgoI=", "75-102:1")]
[assembly: GoPositionMap("crypto/tls/policy_test.go", "policy_test.cs", "ACc6goKCpoKUkoKAtoKCgpS4opLWgoLs8oKCgqKCgoKCgpSCgoK4goKUppCSgsqCgoKCgoKClIKmgpSCAAgGgpQACBqyooKYgoIAEAyCgpSUpgALILKSgoLcgoKCgILIgoKAggAPCIKCAAskspKClIKUlIKCgpSUgpSClIIACAyClO6AgqSCgILIgoKygoKClIKC3KaykoKUgoKUlIKClIIAFxiCkoKCgoKCggAJFLKChoKCgpSCgoKUlIKClIKClAAMBoKCggAHGLKCkoKCgoKClJSClICCpICCAAsOgoKUgoKCgpS6grKCgoKCgoKClJSCgoKCgqCAkoKCgpSClIKCgpSCpoKUABMIgoIABBCCgoKSABM6spKCgoKAgqSCgqaCgpSCooKClKaCgoKCgpSUgpSClIIAEQyCtoKCgoKCgoKCgoKUwqaCgoKCuLLkpqaigoKClIKUgoKUgoKC3IKCgoKUgriCgoLCgoKCgpSUgoIADRCCyoKCgpKCgoKCgoKUgoKCgoKAgqSAgqSCgoKUpoKCgoKCgoCCpIKUgIKkgoKUgoKUgpSC3JCSkJKQtoKCgoKUgoKUgoKSgoKQkoKClIKAkpSmooKSgqbmwoKCgoKCggATBoKClIKCgoKCgoKCgpSChAAFGrKSlIKClILKgoKCgpSUgpSC7pKCuIKCAAcQkoKCgoKCgrKCgoKCgpSCgpSCgoKCpoKCgqaCgoKClIKUAA4GgoKClAALEpKCgoKClII=", "40-40:1;69-99:1;91-91:1.1;135-145:1;137-139:1.1;175-180:1;220-245:1;288-305:1;334-334:1;335-337:2;338-342:3;378-397:1;414-416:1;418-421:2;433-443:1;435-435:1.1;444-452:2;504-547:1;521-527:1.1;565-565:1;567-577:2;580-639:3;588-609:3.1;624-637:3.2;649-709:1;713-713:2;714-714:3;715-715:4;730-741:1;733-733:1.1;734-737:1.2;739-739:1.3;747-751:1;797-824:1;829-840:2;845-886:3;852-855:3.1;903-913:1", "", "569=Invoke/2/3/1,verifyServerCertificate/2/2/1;571=Invoke/2/3/1,processCertsFromClient/2/2/1;735=NewLRUClientSessionCache/1/1/2", "529:21,551:25,1071:25", "122:57,123:13")]
[assembly: GoPositionMap("crypto/tls/prf_test.go", "prf_test.cs", "ABAgAAcQgoKCgoKCggAUIoKCgoKUgoKCpoKCgoKCiKaCgoKmgoKmhOw=", "", "", "85=EncodeToString/2/2/1;93=cipherSuiteByID/1/3/3,cipherSuiteByID/2/3/19,cipherSuiteByID/3/3/35")]
[assembly: GoPositionMap("crypto/tls/quic_test.go", "quic_test.cs", "AB4+griSlKaCuJKUAAcQgoKUgpSClIKUmLTIgoKUgpSYtMgACQSigoKCgriCgoKClIKUlIKCgpSUtLS0gILWgoLGpIKCgtiClLSCxrSClKSCyoKClIKUgpSCpoKUgpSClIKUgoKUgpSClILKgoKCkpSClIKCgoKAgqSCpoKCgoKAgqSCpoKCgoKCgIKkgriCgoKSlIKUgoKCgoKUgoKCppSUgILIlIKCgoKCgoKmgoKCgoKClLj4lIKCgoKCgoKmgoKClIKCgoK4goKCgoKCgoCCtoKA3AAICIKCgoKUgpSCgoKCgoKUgqaCgpSC+pKCgoKCloKClICCpIKAgqSClIKUgr6ygoKCgoKCgqKCgpKmgoKSppSCAAsIgoKCgoKCgoKCgoKUlIKCgoKClIK4goKCgoKCgoaispSCAAgGgoKCkpSClIKUgoKAgqSCgIKkgoCCtoCSpICSyIKClIKCgoKCpoKUgpSClIK4goKCgoKSlIKCuIKCgoKSlIKCuIKCgpKClIKClIKCgoKCgIKkgqaCgoKCgpSklICCpIKUgoKUgoKUgriCgpSCuIKCgoKSgpSCgoKUgoKCgoKAgqSCpoKCgoKClIKUlICCpIKUgoKClIKmgg==", "36-38:1;47-49:1;272-284:1;401-403:1;437-451:1;464-471:1;495-497:1;616-622:1;643-645:1;646-648:2;680-682:1", "", "32=QUICClient/1/1/2;44=QUICServer/1/1/2")]
[assembly: GoPositionMap("crypto/tls/ticket_test.go", "ticket_test.cs", "AAkOgg==")]
[assembly: GoPositionMap("crypto/tls/tls_test.go", "tls_test.cs", "AEFsAA4aAB00ABIYAAUUgoKCgoKAgqSCgIIAFwqCgoKUgIK2goKUgIK2nIKClICCAAgIgoCCpICCyIKCgoKUgpTmgoKCgpS4goLkgoKClKaCgoKUuIKCxIKCuIKCpoKCgoKigoKCgpS4gqaAgoKCgrbugqaCuIKClIKmggAJCIKCpoKUlKKCgoKUgoKClKaCgoKClKSCgriCgpSCuIKUgriClIK4gpSClLiasoKUgoKigoKUgoKUgv6CyIKClJSCgpSsAAkOgpSCgoKmpoKClIKCooKCgoKUgoKCgoKUpqaCgoKUpIKCppSCgoKmgoKCgoKUgpQACQaCgpSCgoKCwoKCgoKClIKCgoKClLTYlIKCgoKmgrTYgpSClJSCgpSSgqa02IKUgpQACQSClIKClIKUgqaCgpSCAAoIgpTKgoKCgqaCgpSCgoKUgpSCuOaCgpSCgoKigoKCgoKUgoKCgoKUpoKClJS4goKCpoKClJSCkoKmgoKygoKmgrKCgqaCgqaCgpTEgoKUlKKCgpSUgoKClKSCgpSCpoLugqailIKCgpSClKSCpoKmgoKUgpSmlKCSoKSCtILG7IKClIKClIKUgqYACQSCgpSSgoKUlIKCgpSkgoKUgoKmpoKgpIKCgoKUkoKmgqaClJSCgpSUgqaCpoKmgqaCpoKmgqaCpoKmgriUgoKCgoKCgoKClIK4goKUgoKmpAAKDti0tLS0tLS0tLS0tLS0tNi0yIKUgoK4goKCACMYgoKUpoKClKaigpSYtJKCgoKmlIKCgoKClILKgoKCgpSCgoKCgpSCgoKUgoKmlJSCgpKCgoKUggAnGIKClIKCgoKCgpSCgoKCuKaigpSUkoKCppSCgoKClLiCgpSClIKCgqaClIKUgpSClJSUgoKCgoKClILugoKCggARCIKCgpSClIKCgpSigqaCpoKmgqaCpoKmgqaCpoKCgqaCgoKCgoKCuIKCgoKCgpSCpoKUgriCgqaCyoKClIKmgpSClIKUgpSClIKUgpSClILKsoKUgpS0tKTiAA0YgoKClKKCprCSsKT4ooKmgqawkrAABhCiuLiClIKCgoK49IKUuMrKygCIAZoCgoKUtLQAEgqCgoKClKaCpoKCgpSmgriCgoKmgoKmpoKCgoKmgoKCpoKCpoK4gqaCgoKCpoKUgqaCuICCtoKUgriCgoKCgpSCyoaigoKCgqaCgoKmgoKCyoKCpIKCgqaCgoKmgoKCpoKCgqaCgoKmlIKUlJSClLiCgoKmgoKClIKUgsqCgJKkgJLMogABIqT8lNqigsiCgqaAgra6gILIgqaAkoAAEwaCACVYgoKUgpSyopSClIKCgoKCgoKClIKClIKClIKClIKCpoKCgqaCpoKCpoKUgpSCpoKCgoKUgqaClIKUgpSCAB8MlIKClJSCAAgiAAcQAAgSAAcQAAgSAAcQAAcQpgAIEgAIEgAHEAAIEgAHEKYABxAABxAABxAABxAABxAABxAABxDugoKyooKUgpSUgoKUkoKGgpSUgoKUgoKUgpSClIKClIKmgpSCABAOgoKClIKClIK4koKUlKKCgoKUgqaigoKClIKmooKClIIACQqClJKCuIKCgoKUgriCgoKUAAsYkoKmgoLcggAQCJSCgoKU3JKClIKClIKSgpSCgqaCgoKSgoKSlIKClIKClKamgoKmlIKSlJSCgoKCgoKCgoKCgoKCgoKCuLiygoKUgpSClIKUgpSClIK4lKaCgpSCuKaCgJKAkoDmgoKCgoKCgsjagoKCpoK4yNqCgoKmggAIDoLmgqaCgoKC", "185-191:1;199-201:1;206-212:2;233-242:1;294-306:1;368-375:1;379-387:2;431-446:1;492-513:1;625-641:1;666-669:2;673-677:3;680-684:4;703-735:1;737-766:2;770-770:3;771-771:4;807-831:1;834-834:2;861-864:1;865-868:2;869-872:3;873-876:4;877-880:5;881-884:6;885-888:7;889-892:8;893-896:9;897-900:10;1029-1049:1;1082-1089:1;1083-1085:1.1;1086-1088:1.2;1128-1144:1;1179-1186:1;1180-1182:1.1;1183-1185:1.2;1212-1291:1;1293-1329:2;1344-1386:3;1367-1367:3.1;1368-1368:3.2;1370-1385:3.3;1383-1383:3.3.1;1384-1384:3.3.2;1616-1628:1;1726-1789:2;1869-1869:1;1870-1870:2;1926-2006:1;1942-1945:1.1;1946-1949:1.2;1950-1953:1.3;1954-1957:1.4;2035-2037:1;2043-2045:2;2052-2054:3;2060-2062:4;2069-2071:5;2077-2079:6;2085-2087:7;2088-2090:8;2097-2099:9;2106-2108:10;2114-2116:11;2123-2125:12;2131-2133:13;2134-2136:14;2142-2144:15;2150-2152:16;2158-2160:17;2166-2168:18;2174-2176:19;2182-2184:20;2190-2192:21;2201-2253:22;2214-2223:22.1;2216-2218:22.1.1;2277-2286:1;2287-2296:2;2297-2305:3;2311-2315:1;2394-2415:1;2397-2412:1.1;2400-2402:1.1.1;2403-2406:1.1.2;2408-2410:1.1.3;2425-2427:2;2454-2477:3;2481-2483:4;2497-2497:1;2498-2498:2;2499-2499:3", "", "710=NewLRUClientSessionCache/1/1/2;1648=NewLRUClientSessionCache/1/1/10;2675=NewInt/1/1/1;2754=NewInt/1/1/1;2805=NewInt/1/1/1,Now/1/2/3,Add/1/2/3,Now/2/2/4,Add/2/2/4;2890=Bytes/1/1/1;2932=Bytes/1/1/1", "392:17,445:17,541:17,583:17,589:21,646:17,858:21,883:21,894:21,988:21,1016:17", "242:54,243:9,268:55,269:9")]
// </GoSourcePositionMaps>

namespace go.crypto;

using static go.crypto.tls_package;
using static go.crypto.tls_internal_test_package;
using crypto = go.crypto_package;
using exec = go.os.exec_package;
using io = go.io_package;
using net = go.net_package;
using reflect = go.reflect_package;
using testing = go.testing_package;
using time = go.time_package;

[GoPackage("tls")]
public static partial class tls_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("outcome")] partial struct TestPolicyResumption_outcome {}
    [GoLocalName("serverResult")] partial struct testGetClientCertificate_serverResult {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸcrypto() => builtin.initPackage(typeof(crypto_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸecdh() => builtin.initPackage(typeof(go.crypto.ecdh_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸecdsa() => builtin.initPackage(typeof(go.crypto.ecdsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸed25519() => builtin.initPackage(typeof(go.crypto.ed25519_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸelliptic() => builtin.initPackage(typeof(go.crypto.elliptic_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸfips140() => builtin.initPackage(typeof(go.crypto.fips140_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸhpke() => builtin.initPackage(typeof(go.crypto.hpke_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸboring() => builtin.initPackage(typeof(go.crypto.@internal.boring_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸcryptotest() => builtin.initPackage(typeof(go.crypto.@internal.cryptotest_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140() => builtin.initPackage(typeof(go.crypto.@internal.fips140_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸinternalꓸfips140ꓸtls13() => builtin.initPackage(typeof(go.crypto.@internal.fips140.tls13_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(go.crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrsa() => builtin.initPackage(typeof(go.crypto.rsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha256() => builtin.initPackage(typeof(go.crypto.sha256_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtlsꓸinternalꓸfips140tls() => builtin.initPackage(typeof(go.crypto.tls.@internal.fips140tls_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(go.crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509ꓸpkix() => builtin.initPackage(typeof(go.crypto.x509.pkix_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸasn1() => builtin.initPackage(typeof(encoding.asn1_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸpem() => builtin.initPackage(typeof(encoding.pem_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸhtmlꓸtemplate() => builtin.initPackage(typeof(html.template_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸobscuretestdata() => builtin.initPackage(typeof(go.@internal.obscuretestdata_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(go.@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸquick() => builtin.initPackage(typeof(go.testing.quick_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸvendorꓸgolang_orgꓸxꓸcryptoꓸcryptobyte() => builtin.initPackage(typeof(vendor.golang.org.x.crypto.cryptobyte_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.crypto.tls_package.SessionState)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛSessionState;
[GoMethodHost(typeof(tls_internal_test_package.base64Flag)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛbase64Flag;
[GoMethodHost(typeof(tls_internal_test_package.brokenConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛbrokenConn;
[GoMethodHost(typeof(tls_internal_test_package.brokenSigner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛbrokenSigner;
[GoMethodHost(typeof(global::go.crypto.tls_package.certificateMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛcertificateMsg;
[GoMethodHost(typeof(global::go.crypto.tls_package.certificateMsgTLS13)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛcertificateMsgTLS13;
[GoMethodHost(typeof(global::go.crypto.tls_package.certificateRequestMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛcertificateRequestMsg;
[GoMethodHost(typeof(global::go.crypto.tls_package.certificateRequestMsgTLS13)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛcertificateRequestMsgTLS13;
[GoMethodHost(typeof(global::go.crypto.tls_package.certificateStatusMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛcertificateStatusMsg;
[GoMethodHost(typeof(global::go.crypto.tls_package.certificateVerifyMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛcertificateVerifyMsg;
[GoMethodHost(typeof(tls_internal_test_package.changeImplConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛchangeImplConn;
[GoMethodHost(typeof(global::go.crypto.tls_package.clientHelloMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛclientHelloMsg;
[GoMethodHost(typeof(global::go.crypto.tls_package.clientKeyExchangeMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛclientKeyExchangeMsg;
[GoMethodHost(typeof(tls_internal_test_package.clientTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛclientTest;
[GoMethodHost(typeof(tls_internal_test_package.discardConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛdiscardConn;
[GoMethodHost(typeof(global::go.crypto.tls_package.encryptedExtensionsMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛencryptedExtensionsMsg;
[GoMethodHost(typeof(global::go.crypto.tls_package.endOfEarlyDataMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛendOfEarlyDataMsg;
[GoMethodHost(typeof(global::go.crypto.tls_package.finishedMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛfinishedMsg;
[GoMethodHost(typeof(tls_internal_test_package.hairpinConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛhairpinConn;
[GoMethodHost(typeof(tls_internal_test_package.intSlice)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛintSlice;
[GoMethodHost(typeof(global::go.crypto.tls_package.keyUpdateMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛkeyUpdateMsg;
[GoMethodHost(typeof(tls_internal_test_package.messageOnlySigner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛmessageOnlySigner;
[GoMethodHost(typeof(global::go.crypto.tls_package.newSessionTicketMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛnewSessionTicketMsg;
[GoMethodHost(typeof(global::go.crypto.tls_package.newSessionTicketMsgTLS13)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛnewSessionTicketMsgTLS13;
[GoMethodHost(typeof(tls_internal_test_package.opensslInput)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛopensslInput;
[GoMethodHost(typeof(tls_internal_test_package.opensslOutputSink)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛopensslOutputSink;
[GoMethodHost(typeof(tls_internal_test_package.policyPeers)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛpolicyPeers;
[GoMethodHost(typeof(tls_internal_test_package.readerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛreaderFunc;
[GoMethodHost(typeof(tls_internal_test_package.recordingConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛrecordingConn;
[GoMethodHost(typeof(tls_internal_test_package.replayingConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛreplayingConn;
[GoMethodHost(typeof(tls_internal_test_package.serializingClientCache)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛserializingClientCache;
[GoMethodHost(typeof(global::go.crypto.tls_package.serverHelloMsg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛserverHelloMsg;
[GoMethodHost(typeof(tls_internal_test_package.serverTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛserverTest;
[GoMethodHost(typeof(tls_internal_test_package.slowConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛslowConn;
[GoMethodHost(typeof(tls_internal_test_package.stringSlice)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛstringSlice;
[GoMethodHost(typeof(tls_internal_test_package.testQUICConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛtestQUICConn;
[GoMethodHost(typeof(tls_internal_test_package.writeCountingConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛwriteCountingConn;
[GoMethodHost(typeof(tls_internal_test_package.zeroSource)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tls_internal_testᴛzeroSource;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class tls_internal_testᴛSessionState {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static reflect.Value Generate(this ref global::go.crypto.tls_package.SessionState _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) marshal(this ж<global::go.crypto.tls_package.SessionState> Ꮡs) => tls_internal_test_package.marshal⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool unmarshal(this ref global::go.crypto.tls_package.SessionState s, slice<byte> b) => tls_internal_test_package.unmarshal⁔(ref s, b);
}
partial class tls_internal_testᴛbase64Flag {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref base64Flag f) => tls_internal_test_package.String⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref base64Flag f, @string s) => tls_internal_test_package.Set⁔(ref f, s);
}
partial class tls_internal_testᴛbrokenConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this brokenConn recvᴛ) => tls_internal_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this brokenConn recvᴛ) => tls_internal_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this brokenConn recvᴛ, slice<byte> b) => tls_internal_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this brokenConn recvᴛ) => tls_internal_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this brokenConn recvᴛ, time.Time t) => tls_internal_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this brokenConn recvᴛ, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this brokenConn recvᴛ, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref brokenConn b, slice<byte> data) => tls_internal_test_package.Write⁔(ref b, data);
}
partial class tls_internal_testᴛbrokenSigner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> signature, error err) Sign(this brokenSigner s, io.Reader rand, slice<byte> digest, crypto.SignerOpts opts) => tls_internal_test_package.Sign⁔(s, rand, digest, opts);
}
partial class tls_internal_testᴛcertificateMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.certificateMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛcertificateMsgTLS13 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.certificateMsgTLS13 _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛcertificateRequestMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.certificateRequestMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛcertificateRequestMsgTLS13 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.certificateRequestMsgTLS13 _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛcertificateStatusMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.certificateStatusMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛcertificateVerifyMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.certificateVerifyMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛchangeImplConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this changeImplConn recvᴛ) => tls_internal_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this changeImplConn recvᴛ, slice<byte> b) => tls_internal_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this changeImplConn recvᴛ) => tls_internal_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this changeImplConn recvᴛ, time.Time t) => tls_internal_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this changeImplConn recvᴛ, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this changeImplConn recvᴛ, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref changeImplConn w, slice<byte> p) => tls_internal_test_package.Write⁔(ref w, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref changeImplConn w) => tls_internal_test_package.Close⁔(ref w);
}
partial class tls_internal_testᴛclientHelloMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.clientHelloMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛclientKeyExchangeMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.clientKeyExchangeMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛclientTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<recordingConn> conn, ж<exec.Cmd> child, opensslInput stdin, ж<opensslOutputSink> stdout, error err) connFromCommand(this ж<clientTest> Ꮡtest) => tls_internal_test_package.connFromCommand⁔(Ꮡtest);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string dataPath(this ref clientTest test) => tls_internal_test_package.dataPath⁔(ref test);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<slice<byte>> flows, error err) loadData(this ж<clientTest> Ꮡtest) => tls_internal_test_package.loadData⁔(Ꮡtest);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void run(this ж<clientTest> Ꮡtest, ж<testing.T> Ꮡt, bool write) => tls_internal_test_package.run⁔(Ꮡtest, Ꮡt, write);
}
partial class tls_internal_testᴛdiscardConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this discardConn recvᴛ) => tls_internal_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this discardConn recvᴛ) => tls_internal_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this discardConn recvᴛ, slice<byte> b) => tls_internal_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this discardConn recvᴛ) => tls_internal_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this discardConn recvᴛ, time.Time t) => tls_internal_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this discardConn recvᴛ, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this discardConn recvᴛ, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref discardConn dc, slice<byte> data) => tls_internal_test_package.Write⁔(ref dc, data);
}
partial class tls_internal_testᴛencryptedExtensionsMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.encryptedExtensionsMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛendOfEarlyDataMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.endOfEarlyDataMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛfinishedMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.finishedMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛhairpinConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this hairpinConn recvᴛ) => tls_internal_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this hairpinConn recvᴛ, slice<byte> b) => tls_internal_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this hairpinConn recvᴛ) => tls_internal_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this hairpinConn recvᴛ, time.Time t) => tls_internal_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this hairpinConn recvᴛ, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this hairpinConn recvᴛ, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this hairpinConn recvᴛ, slice<byte> b) => tls_internal_test_package.Write⁔(recvᴛ, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref hairpinConn conn) => tls_internal_test_package.Close⁔(ref conn);
}
partial class tls_internal_testᴛintSlice {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref intSlice sf) => tls_internal_test_package.String⁔(ref sf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref intSlice sf, @string s) => tls_internal_test_package.Set⁔(ref sf, s);
}
partial class tls_internal_testᴛkeyUpdateMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.keyUpdateMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛmessageOnlySigner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static cryptoꓸPublicKey Public(this messageOnlySigner s) => tls_internal_test_package.Public⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> signature, error err) Sign(this messageOnlySigner s, io.Reader rand, slice<byte> msg, crypto.SignerOpts opts) => tls_internal_test_package.Sign⁔(s, rand, msg, opts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> signature, error err) SignMessage(this messageOnlySigner s, io.Reader rand, slice<byte> msg, crypto.SignerOpts opts) => tls_internal_test_package.SignMessage⁔(s, rand, msg, opts);
}
partial class tls_internal_testᴛnewSessionTicketMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.newSessionTicketMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛnewSessionTicketMsgTLS13 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.newSessionTicketMsgTLS13 _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛopensslInput {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this opensslInput i, slice<byte> buf) => tls_internal_test_package.Read⁔(i, buf);
}
partial class tls_internal_testᴛopensslOutputSink {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ref opensslOutputSink o, slice<byte> data) => tls_internal_test_package.Write⁔(ref o, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref opensslOutputSink o) => tls_internal_test_package.String⁔(ref o);
}
partial class tls_internal_testᴛpolicyPeers {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<global::go.crypto.tls_package.Config> clientConfig, ж<global::go.crypto.tls_package.Config> serverConfig) configs(this policyPeers p, uint16 version) => tls_internal_test_package.configs⁔(p, version);
}
partial class tls_internal_testᴛreaderFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this readerFunc f, slice<byte> b) => tls_internal_test_package.Read⁔(f, b);
}
partial class tls_internal_testᴛrecordingConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this recordingConn recvᴛ) => tls_internal_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this recordingConn recvᴛ) => tls_internal_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this recordingConn recvᴛ) => tls_internal_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this recordingConn recvᴛ, time.Time t) => tls_internal_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this recordingConn recvᴛ, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this recordingConn recvᴛ, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ж<recordingConn> Ꮡr, slice<byte> b) => tls_internal_test_package.Read⁔(Ꮡr, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ж<recordingConn> Ꮡr, slice<byte> b) => tls_internal_test_package.Write⁔(Ꮡr, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) WriteTo(this ref recordingConn r, io.Writer w) => tls_internal_test_package.WriteTo⁔(ref r, w);
}
partial class tls_internal_testᴛreplayingConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ж<replayingConn> Ꮡr, slice<byte> b) => tls_internal_test_package.Read⁔(Ꮡr, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ж<replayingConn> Ꮡr, slice<byte> b) => tls_internal_test_package.Write⁔(Ꮡr, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<replayingConn> Ꮡr) => tls_internal_test_package.Close⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this ref replayingConn r) => tls_internal_test_package.LocalAddr⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this ref replayingConn r) => tls_internal_test_package.RemoteAddr⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this ref replayingConn r, time.Time t) => tls_internal_test_package.SetDeadline⁔(ref r, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this ref replayingConn r, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(ref r, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this ref replayingConn r, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(ref r, t);
}
partial class tls_internal_testᴛserializingClientCache {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<global::go.crypto.tls_package.ClientSessionState> session, bool ok) Get(this ref serializingClientCache c, @string sessionKey) => tls_internal_test_package.Get⁔(ref c, sessionKey);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Put(this ref serializingClientCache c, @string sessionKey, ж<global::go.crypto.tls_package.ClientSessionState> Ꮡcs) => tls_internal_test_package.Put⁔(ref c, sessionKey, Ꮡcs);
}
partial class tls_internal_testᴛserverHelloMsg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this ref global::go.crypto.tls_package.serverHelloMsg _, ж<global::go.math.rand_package.Rand> Ꮡrand, nint size) => tls_internal_test_package.Generate⁔(ref _, Ꮡrand, size);
}
partial class tls_internal_testᴛserverTest {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (ж<recordingConn> conn, ж<exec.Cmd> child, error err) connFromCommand(this ж<serverTest> Ꮡtest) => tls_internal_test_package.connFromCommand⁔(Ꮡtest);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string dataPath(this ref serverTest test) => tls_internal_test_package.dataPath⁔(ref test);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<slice<byte>> flows, error err) loadData(this ж<serverTest> Ꮡtest) => tls_internal_test_package.loadData⁔(Ꮡtest);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void run(this ж<serverTest> Ꮡtest, ж<testing.T> Ꮡt, bool write) => tls_internal_test_package.run⁔(Ꮡtest, Ꮡt, write);
}
partial class tls_internal_testᴛslowConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this slowConn recvᴛ) => tls_internal_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this slowConn recvᴛ) => tls_internal_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this slowConn recvᴛ, slice<byte> b) => tls_internal_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this slowConn recvᴛ) => tls_internal_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this slowConn recvᴛ, time.Time t) => tls_internal_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this slowConn recvᴛ, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this slowConn recvᴛ, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref slowConn c, slice<byte> p) => tls_internal_test_package.Write⁔(ref c, p);
}
partial class tls_internal_testᴛstringSlice {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref stringSlice saf) => tls_internal_test_package.String⁔(ref saf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref stringSlice saf, @string s) => tls_internal_test_package.Set⁔(ref saf, s);
}
partial class tls_internal_testᴛtestQUICConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setReadSecret(this ref testQUICConn q, global::go.crypto.tls_package.QUICEncryptionLevel level, uint16 suite, slice<byte> secret) => tls_internal_test_package.setReadSecret⁔(ref q, level, suite, secret);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setWriteSecret(this ref testQUICConn q, global::go.crypto.tls_package.QUICEncryptionLevel level, uint16 suite, slice<byte> secret) => tls_internal_test_package.setWriteSecret⁔(ref q, level, suite, secret);
}
partial class tls_internal_testᴛwriteCountingConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this writeCountingConn recvᴛ) => tls_internal_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this writeCountingConn recvᴛ) => tls_internal_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this writeCountingConn recvᴛ, slice<byte> b) => tls_internal_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this writeCountingConn recvᴛ) => tls_internal_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this writeCountingConn recvᴛ, time.Time t) => tls_internal_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this writeCountingConn recvᴛ, time.Time t) => tls_internal_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this writeCountingConn recvᴛ, time.Time t) => tls_internal_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref writeCountingConn wcc, slice<byte> data) => tls_internal_test_package.Write⁔(ref wcc, data);
}
partial class tls_internal_testᴛzeroSource {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this zeroSource _, slice<byte> b) => tls_internal_test_package.Read⁔(_, b);
}
// </MethodForwarders>
