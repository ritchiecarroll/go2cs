namespace go.github.com.golang_jwt.jwt.v5;

partial class jwt_package {

partial struct RegisteredClaims {
    public @string Issuer; /*`json:"iss,omitempty"`*/
    public @string Subject; /*`json:"sub,omitempty"`*/
    public ClaimStrings Audience; /*`json:"aud,omitempty"`*/
    public ж<NumericDate> ExpiresAt; /*`json:"exp,omitempty"`*/
    public ж<NumericDate> NotBefore; /*`json:"nbf,omitempty"`*/
    public ж<NumericDate> IssuedAt; /*`json:"iat,omitempty"`*/
    public @string ID; /*`json:"jti,omitempty"`*/
}

internal static (ж<NumericDate>, error) GetExpirationTime⁔(/*this*/ RegisteredClaims c) {
    return (c.ExpiresAt, default);
}

internal static (ж<NumericDate>, error) GetNotBefore⁔(/*this*/ RegisteredClaims c) {
    return (c.NotBefore, default);
}

internal static (ж<NumericDate>, error) GetIssuedAt⁔(/*this*/ RegisteredClaims c) {
    return (c.IssuedAt, default);
}

internal static (ClaimStrings, error) GetAudience⁔(/*this*/ RegisteredClaims c) {
    return (c.Audience, default);
}

internal static (@string, error) GetIssuer⁔(/*this*/ RegisteredClaims c) {
    return (c.Issuer, default);
}

internal static (@string, error) GetSubject⁔(/*this*/ RegisteredClaims c) {
    return (c.Subject, default);
}

} // end jwt_package
