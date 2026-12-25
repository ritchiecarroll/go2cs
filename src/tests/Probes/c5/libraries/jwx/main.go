package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwe"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"golang.org/x/oauth2"
)

func main() {
	at := time.Unix(1700000000, 0).UTC()
	clock := jwt.WithClock(jwt.ClockFunc(func() time.Time { return at }))
	tok, err := jwt.NewBuilder().Issuer("me").Subject("s").Audience([]string{"a", "b"}).IssuedAt(at).Expiration(at.Add(time.Hour)).Claim("x", map[string]any{"n": 1.5}).Build()
	j, _ := json.Marshal(tok)
	fmt.Println(string(j), err)
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.HS256, []byte("secret")))
	fmt.Println(string(signed), err)
	v, err := jwt.Parse(signed, jwt.WithKey(jwa.HS256, []byte("secret")), clock, jwt.WithIssuer("me"), jwt.WithAudience("b"))
	x, _ := v.Get("x")
	fmt.Println(v.Expiration().UTC(), x, err)
	_, err = jwt.Parse(signed, jwt.WithKey(jwa.HS256, []byte("wrong")), clock)
	fmt.Println(err)
	_, err = jwt.Parse(signed, jwt.WithKey(jwa.HS256, []byte("secret")), jwt.WithClock(jwt.ClockFunc(func() time.Time { return at.Add(2 * time.Hour) })))
	fmt.Println(err, errors.Is(err, jwt.ErrTokenExpired()))
	fmt.Println(jwt.Validate(tok, clock, jwt.WithIssuer("other")))
	rk, _ := rsa.GenerateKey(rand.Reader, 2048)
	ek, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	_, dk, _ := ed25519.GenerateKey(rand.Reader)
	set := jwk.NewSet()
	for _, k := range []struct {
		alg jwa.SignatureAlgorithm
		key any
	}{{jwa.RS256, rk}, {jwa.PS512, rk}, {jwa.ES256, ek}, {jwa.EdDSA, dk}} {
		priv, err := jwk.FromRaw(k.key)
		priv.Set(jwk.KeyIDKey, k.alg.String())
		priv.Set(jwk.AlgorithmKey, k.alg)
		pub, _ := priv.PublicKey()
		set.AddKey(pub)
		s, err2 := jws.Sign([]byte("payload"), jws.WithKey(k.alg, priv))
		p, err3 := jws.Verify(s, jws.WithKeySet(set))
		m := map[string]any{}
		b, _ := json.Marshal(pub)
		json.Unmarshal(b, &m)
		names := []string{}
		for n := range m {
			names = append(names, n)
		}
		sort.Strings(names)
		fmt.Println(k.alg, string(p), err, err2, err3, names, priv.KeyType())
	}
	enc, err := jwe.Encrypt([]byte("hidden"), jwe.WithKey(jwa.RSA_OAEP_256, rk.Public()), jwe.WithContentEncryption(jwa.A256GCM))
	dec, err2 := jwe.Decrypt(enc, jwe.WithKey(jwa.RSA_OAEP_256, rk))
	fmt.Println(string(dec), err, err2)
	enc, err = jwe.Encrypt([]byte("hidden2"), jwe.WithKey(jwa.ECDH_ES_A128KW, ek.Public()), jwe.WithContentEncryption(jwa.A128CBC_HS256))
	dec, err2 = jwe.Decrypt(enc, jwe.WithKey(jwa.ECDH_ES_A128KW, ek))
	fmt.Println(string(dec), err, err2)
	k, err := jwk.ParseKey([]byte(`{"kty":"oct","k":"AyM1SysPpbyDfgZld3umj1qzKObwVMkoqQ-EstJQLr_T-1qS0gZH75aKtMN3Yj0iPS4hcgUuTwjAzZr1Z9CAow","kid":"o"}`))
	tp, err2 := k.Thumbprint(5)
	fmt.Printf("%x %v %v\n", tp, err, err2)

	mux := http.NewServeMux()
	mux.HandleFunc("/chat.postMessage", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		fmt.Println(r.Form.Get("channel"), r.Form.Get("text"), r.Form.Get("blocks"), r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("channel") == "bad" {
			fmt.Fprint(w, `{"ok":false,"error":"channel_not_found"}`)
			return
		}
		fmt.Fprint(w, `{"ok":true,"channel":"C1","ts":"1.2"}`)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"access_token":"at-%s","token_type":"bearer","refresh_token":"rt","expires_in":3600,"id":"%s"}`, r.Form.Get("code"), r.Form.Get("code_verifier"))
	})
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.Header.Get("Authorization")) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	api := slack.New("tok", slack.OptionAPIURL(srv.URL+"/"))
	btn := slack.NewButtonBlockElement("act", "val", slack.NewTextBlockObject("plain_text", "Go", true, false))
	ch, ts, err := api.PostMessage("C1", slack.MsgOptionText("hi <there>", true), slack.MsgOptionBlocks(slack.NewHeaderBlock(slack.NewTextBlockObject("plain_text", "H", false, false)), slack.NewDividerBlock(), slack.NewSectionBlock(slack.NewTextBlockObject("mrkdwn", "*b*", false, false), nil, slack.NewAccessory(btn))))
	fmt.Println(ch, ts, err)
	_, _, err = api.PostMessage("bad", slack.MsgOptionText("x", false))
	fmt.Println(err)
	ev, err := slackevents.ParseEvent(json.RawMessage(`{"token":"t","type":"event_callback","event":{"type":"app_mention","user":"U1","text":"<@U0> hi","ts":"1.1","channel":"C1"}}`), slackevents.OptionNoVerifyToken())
	if m, ok := ev.InnerEvent.Data.(*slackevents.AppMentionEvent); ok {
		fmt.Println(m.User, m.Text, ev.Type, err)
	}
	var blocks slack.Blocks
	err = json.Unmarshal([]byte(`[{"type":"section","text":{"type":"mrkdwn","text":"t"}},{"type":"actions","elements":[{"type":"button","action_id":"a","text":{"type":"plain_text","text":"b"}}]},{"type":"divider"}]`), &blocks)
	for _, b := range blocks.BlockSet {
		fmt.Printf("%T %s ", b, b.BlockType())
	}
	fmt.Println(err)

	conf := &oauth2.Config{ClientID: "id", ClientSecret: "sec", Scopes: []string{"a", "b"}, RedirectURL: "http://cb", Endpoint: oauth2.Endpoint{AuthURL: "http://auth/x", TokenURL: srv.URL + "/token"}}
	ver := "verifier-verifier-verifier-verifier-verifier"
	fmt.Println(conf.AuthCodeURL("st", oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(ver)))
	ot, err := conf.Exchange(oauth2.NoContext, "CODE", oauth2.VerifierOption(ver))
	fmt.Println(ot.AccessToken, ot.RefreshToken, ot.Valid(), ot.Extra("id"), err)
	r, err := conf.Client(oauth2.NoContext, ot).Get(srv.URL + "/me")
	b := make([]byte, 100)
	n, _ := r.Body.Read(b)
	fmt.Println(string(b[:n]), err)
}
