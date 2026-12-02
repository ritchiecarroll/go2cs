// ConstraintProxyTypedNilTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go2cs.Templates.InterfaceImpl;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A constraint proxy holds a nil pointer as the pointer type's canonical typed nil (<c>ж&lt;T&gt;.NilBox</c>), as the
/// ordinary pointer adapter does, so the proxy keeps Go's dynamic type <c>*T</c> for a nil pointer type argument.
/// </summary>
/// <remarks>
/// A pointer type argument is projected through the constraint proxy (<c>ret&lt;Pжnamer2ᴾ&gt;(np)</c>), and both proxy
/// templates stored the box as given, so a nil <c>*P</c> became a proxy over a NULL box. golib's interface assert keeps the
/// adapter view for a null box, so <c>any(v).(namer)</c> on it read as Go's nil interface: the TypeParamInterfaceConversion
/// row's <c>ret[*P](nil)</c> panicked "interface conversion: interface is nil, not main.namer" where Go returns a non-nil
/// interface holding <c>(*P)(nil)</c>. golib's own <c>nil</c> converts to the same NilBox and <c>==</c> reads it as nil, so the
/// coalesce changes nothing a Go comparison can see. These tests render the two templates and read the constructor.
/// </remarks>
[TestClass]
public class ConstraintProxyTypedNilTests
{
    [TestMethod]
    public void ConstraintProxyHoldsANilPointerAsItsTypedNil()
    {
        string source = new ConstraintProxyImplTemplate
        {
            PackageNamespace = "go",
            PackageName = "main",
            ProxyName = "Pжnamer2ᴾ",
            InterfaceRef = "global::go.main_package.namer2",
            ElementName = "global::go.main_package.P",
            AdapterScope = "internal",
            MethodsImplementation = ""
        }
        .Generate();

        StringAssert.Contains(source, "public Pжnamer2ᴾ(ж<global::go.main_package.P> box) => m_box = box ?? ж<global::go.main_package.P>.NilBox;");
    }

    [TestMethod]
    public void GenericConstraintProxyHoldsANilPointerAsItsTypedNil()
    {
        string source = new GenericConstraintProxyImplTemplate
        {
            PackageNamespace = "go.example",
            PackageName = "lib",
            ProxyName = "жLesser",
            InterfaceRef = "global::go.example.lib_package.Lesser<жLesser<E>>",
            InterfaceName = "Lesser",
            AdapterScope = "public",
            SlotDeclarations = "",
            MethodsImplementation = ""
        }
        .Generate();

        StringAssert.Contains(source, "public жLesser(ж<E> box) => m_box = box ?? ж<E>.NilBox;");
    }
}
