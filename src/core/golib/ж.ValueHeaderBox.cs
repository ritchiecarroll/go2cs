// ж.ValueHeaderBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.ComponentModel;
using go.golib;

namespace go
{
    /// <summary>
    /// A <c>reflect.Value</c> read through an interface header of the program's own, <c>(*iface)(unsafe.Pointer(&amp;v)).ptr</c>,
    /// emitted as <c>Ꮡv.Reinterpret&lt;Value, iface&gt;().ptr</c>. Go's Value begins with its type word and its data word, so
    /// segmentio/encoding's json takes the address of a map's key and value from it.
    /// </summary>
    /// <remarks>
    /// The Value here holds its storage as a box, not as a word, so the header is built from the Value on each read. A store
    /// into it would not reach the Value, and is refused by name where it can be seen.
    /// </remarks>
    internal sealed class ValueHeaderBox<T, TDst> : HeaderViewBox<TDst>
    {
        internal static readonly bool Applies = typeof(IReflectValueWords).IsAssignableFrom(typeof(T)) && InterfaceHeaderBox<TDst>.IsBare;

        private readonly ж<T> m_source;
        private TDst m_handedOut = default!;
        private object? m_type;   // the sources the header was built from
        private object? m_data;

        internal ValueHeaderBox(ж<T> source)
        {
            m_source = source;
            AllocationCounter.Count();
        }

        // An addressable Value's data word is its storage's address. Any other holds what an interface would.
        protected override bool IsCurrent()
        {
            (object? type, object? storage, object? held) = ((IReflectValueWords)m_source.Value!).HeaderSources;
            return ReferenceEquals(type, m_type) && ReferenceEquals(storage ?? held, m_data) && !IsStored;
        }

        protected override void Build()
        {
            if (IsStored)
                throw Refusal();

            (object? type, object? storage, object? held) = ((IReflectValueWords)m_source.Value!).HeaderSources;
            object? data = storage ?? (held is null ? null : InterfaceHeaders.WordSourcesOf(held, typeof(TDst), typeof(object)).Data);

            m_value = m_handedOut = InterfaceHeaderBox<TDst>.HeaderOf(type, data);
            (m_type, m_data) = (type, storage ?? held);
        }

        public override bool IsNull => false;

        public override object? PinnableStorage => null;

        /// <inheritdoc/>
        public override PointerStorage StorageKind => PointerStorage.None;

        public override nuint PointerOrderToken => m_source.PointerOrderToken;

        /// <inheritdoc/>
        public override object ReferentObject => m_source.ReferentObject;

        internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

        public override bool Equals(ж<TDst>? other) =>
            other is ValueHeaderBox<T, TDst> header && (ReferenceEquals(header.m_source, m_source) || header.PointerOrderToken == PointerOrderToken);

        public override int GetHashCode() => PointerOrderToken.GetHashCode();

        public override void OnHeaderStore() => throw Refusal();

        internal override void OnHeaderFieldStore() => throw Refusal();

        private bool IsStored => !EqualityComparer<TDst>.Default.Equals(m_value, m_handedOut);

        private static PanicException Refusal() =>
            new($"interface header not stored: a {typeof(TDst).Name} built over a reflect.Value reads its two words, and a store into it does not change the Value (use the Value's own methods)");
    }
}

namespace go.golib
{
    /// <summary>What <c>reflect.Value</c> gives a header view of itself (<c>ValueHeaderBox</c>).</summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public interface IReflectValueWords
    {
        /// <summary>The Value's type descriptor, the box of its storage where it is addressable, and the value it holds.</summary>
        (object? Type, object? Storage, object? Held) HeaderSources { get; }
    }
}
