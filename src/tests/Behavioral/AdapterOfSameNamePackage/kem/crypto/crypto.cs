namespace go.AdapterOfSameNamePackage.kem;

using mlkem = crypto.mlkem_package;
using crypto;

partial class crypto_package {

partial interface Encapsulator {
    slice<byte> Bytes();
    (slice<byte> sharedKey, slice<byte> ciphertext) Encapsulate();
}

public static Encapsulator New(ж<mlkem.EncapsulationKey768> k) { return new mlkem_EncapsulationKey768жEncapsulator(k); }

} // end crypto_package
