namespace go;

using Δio = io_package;

partial class main_package {

internal static Δio.Reader foreignAsReader(Δio.ReadWriteCloser rwc) { return rwc; }

internal static Δio.Reader localAsReader(localRC rc) { return rc; }

internal static Δio.Reader deepAsReader(deepRC d) { return d; }

internal static Δio.Closer deepAsCloser(deepRC d) { return d; }

internal static Δio.Reader lookalikeAsReader(lookalike l) { return lookalikeᴠReader.ᐧFrom(l); }

} // end main_package
