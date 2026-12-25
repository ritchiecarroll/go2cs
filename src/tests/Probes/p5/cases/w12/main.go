package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"time"

	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/raft"
	"golang.org/x/crypto/ssh"
)

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", strings.SplitN(fmt.Sprint(r), "\n", 2)[0])
		}
	}()
	f()
}

type fsm struct {
	mu sync.Mutex
	l  []string
}

func (f *fsm) Apply(l *raft.Log) any {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.l = append(f.l, string(l.Data))
	return len(f.l)
}
func (f *fsm) Snapshot() (raft.FSMSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return snap(strings.Join(f.l, ",")), nil
}
func (f *fsm) Restore(r io.ReadCloser) error {
	b, err := io.ReadAll(r)
	f.mu.Lock()
	f.l = strings.Split(string(b), ",")
	f.mu.Unlock()
	return err
}

type snap string

func (s snap) Persist(k raft.SnapshotSink) error { io.WriteString(k, string(s)); return k.Close() }
func (snap) Release()                            {}

func main() {
	try("ssh", func() {
		_, hk, _ := ed25519.GenerateKey(rand.Reader)
		signer, err := ssh.NewSignerFromKey(hk)
		fmt.Println(err)
		_, ck, _ := ed25519.GenerateKey(rand.Reader)
		cs, _ := ssh.NewSignerFromKey(ck)
		cfg := &ssh.ServerConfig{PublicKeyCallback: func(c ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			if bytes.Equal(k.Marshal(), cs.PublicKey().Marshal()) {
				return &ssh.Permissions{Extensions: map[string]string{"u": c.User()}}, nil
			}
			return nil, fmt.Errorf("no")
		}}
		cfg.AddHostKey(signer)
		l, err := net.Listen("tcp", "127.0.0.1:0")
		fmt.Println(err)
		go func() {
			c, _ := l.Accept()
			sc, chs, reqs, err := ssh.NewServerConn(c, cfg)
			if err != nil {
				fmt.Println("srv", err)
				return
			}
			go ssh.DiscardRequests(reqs)
			for nc := range chs {
				ch, rq, _ := nc.Accept()
				go func() {
					for r := range rq {
						if r.Type == "exec" {
							r.Reply(true, nil)
							in, _ := io.ReadAll(ch)
							fmt.Fprintf(ch, "%s ran %q with %d", sc.Permissions.Extensions["u"], r.Payload[4:], len(in))
							fmt.Fprint(ch.Stderr(), "err")
							ch.SendRequest("exit-status", false, []byte{0, 0, 0, 3})
							ch.Close()
							return
						}
						r.Reply(false, nil)
					}
				}()
			}
		}()
		cl, err := ssh.Dial("tcp", l.Addr().String(), &ssh.ClientConfig{User: "bob", Auth: []ssh.AuthMethod{ssh.PublicKeys(cs)}, HostKeyCallback: ssh.FixedHostKey(signer.PublicKey())})
		if err != nil {
			fmt.Println(err)
			return
		}
		s, err := cl.NewSession()
		var o, e bytes.Buffer
		s.Stdout, s.Stderr, s.Stdin = &o, &e, bytes.NewReader(make([]byte, 300000))
		fmt.Println(err, s.Run("ls -l"))
		fmt.Println(o.String(), e.String())
		cl.Close()
	})
	try("raft", func() {
		var rs []*raft.Raft
		var fs []*fsm
		var ts []*raft.InmemTransport
		var sv []raft.Server
		for i := 0; i < 3; i++ {
			a, t := raft.NewInmemTransport("")
			ts = append(ts, t)
			sv = append(sv, raft.Server{ID: raft.ServerID(fmt.Sprint("n", i)), Address: a})
		}
		for i := range ts {
			for j := range ts {
				ts[i].Connect(sv[j].Address, ts[j])
			}
			c := raft.DefaultConfig()
			c.LocalID = sv[i].ID
			c.Logger = hclog.NewNullLogger()
			c.HeartbeatTimeout, c.ElectionTimeout, c.LeaderLeaseTimeout, c.CommitTimeout = 300*time.Millisecond, 300*time.Millisecond, 200*time.Millisecond, 5*time.Millisecond
			st := raft.NewInmemStore()
			f := &fsm{}
			r, err := raft.NewRaft(c, f, st, st, raft.NewInmemSnapshotStore(), ts[i])
			fmt.Println(err)
			rs, fs = append(rs, r), append(fs, f)
		}
		fmt.Println(rs[0].BootstrapCluster(raft.Configuration{Servers: sv}).Error())
		var ld *raft.Raft
		for d := time.Now().Add(20 * time.Second); ld == nil && time.Now().Before(d); time.Sleep(20 * time.Millisecond) {
			for _, r := range rs {
				if r.State() == raft.Leader {
					ld = r
				}
			}
		}
		for i := 0; i < 20; i++ {
			f := ld.Apply([]byte(fmt.Sprint(i)), 5*time.Second)
			if f.Error() != nil || f.Response() != i+1 {
				fmt.Println("apply", i, f.Error(), f.Response())
			}
		}
		fmt.Println(ld.Snapshot().Error(), ld.Barrier(time.Second).Error())
		time.Sleep(300 * time.Millisecond)
		for _, f := range fs {
			f.mu.Lock()
			fmt.Println(f.l)
			f.mu.Unlock()
		}
		for _, r := range rs {
			fmt.Println(r.Shutdown().Error())
		}
	})
	try("casbin", func() {
		m, err := model.NewModelFromString("[request_definition]\nr = sub, obj, act\n[policy_definition]\np = sub, obj, act\n[role_definition]\ng = _, _\n[policy_effect]\ne = some(where (p.eft == allow))\n[matchers]\nm = g(r.sub, p.sub) && keyMatch(r.obj, p.obj) && regexMatch(r.act, p.act)\n")
		fmt.Println(err)
		e, err := casbin.NewEnforcer(m)
		fmt.Println(err)
		e.AddPolicy("admin", "/x/*", "(GET|PUT)")
		e.AddGroupingPolicy("al", "admin")
		for _, q := range [][]any{{"al", "/x/1", "GET"}, {"al", "/x/1", "DELETE"}, {"bo", "/x/1", "GET"}} {
			fmt.Println(e.Enforce(q...))
		}
		rl, err := e.GetImplicitPermissionsForUser("al")
		fmt.Println(rl, err)
	})
	try("jose", func() {
		k, _ := rsa.GenerateKey(rand.Reader, 2048)
		en, err := jose.NewEncrypter(jose.A128GCM, jose.Recipient{Algorithm: jose.RSA_OAEP, Key: &k.PublicKey}, nil)
		fmt.Println(err)
		o, err := en.Encrypt([]byte("secret"))
		s, _ := o.CompactSerialize()
		p, err2 := jose.ParseEncrypted(s, []jose.KeyAlgorithm{jose.RSA_OAEP}, []jose.ContentEncryption{jose.A128GCM})
		d, err3 := p.Decrypt(k)
		fmt.Println(err, err2, string(d), err3)
		sg, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.HS256, Key: []byte("0123456789abcdef0123456789abcdef")}, (&jose.SignerOptions{}).WithType("JWT"))
		t, err2 := jwt.Signed(sg).Claims(jwt.Claims{Subject: "s", Issuer: "i", Audience: jwt.Audience{"a"}, Expiry: jwt.NewNumericDate(time.Unix(2000000000, 0))}).Claims(map[string]any{"x": 1.5}).Serialize()
		fmt.Println(err, err2, t)
		q, err := jwt.ParseSigned(t, []jose.SignatureAlgorithm{jose.HS256})
		var c jwt.Claims
		var x map[string]any
		fmt.Println(err, q.Claims([]byte("0123456789abcdef0123456789abcdef"), &c, &x), c.Subject, x["x"], c.Validate(jwt.Expected{Issuer: "z", Time: time.Unix(1, 0)}))
		b, err := (&jose.JSONWebKey{Key: ed25519.PublicKey(make([]byte, 32)), KeyID: "kid"}).MarshalJSON()
		fmt.Println(string(b), err)
	})
	try("s3", func() {
		store := map[string]string{}
		var mu sync.Mutex
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			b, _ := io.ReadAll(r.Body)
			switch {
			case r.Method == "PUT":
				store[r.URL.Path] = string(b)
				w.Header().Set("ETag", `"e"`)
			case r.Method == "GET" && r.URL.Query().Get("list-type") == "2":
				var ks []string
				for k, v := range store {
					ks = append(ks, fmt.Sprintf("<Contents><Key>%s</Key><Size>%d</Size></Contents>", strings.TrimPrefix(k, "/b/"), len(v)))
				}
				sort.Strings(ks)
				fmt.Fprintf(w, `<?xml version="1.0"?><ListBucketResult><Name>b</Name><IsTruncated>false</IsTruncated><KeyCount>%d</KeyCount>%s</ListBucketResult>`, len(ks), strings.Join(ks, ""))
			case r.Method == "GET":
				if v, ok := store[r.URL.Path]; ok {
					w.Header().Set("X-Amz-Meta-M", "meta")
					io.WriteString(w, v)
				} else {
					w.WriteHeader(404)
					io.WriteString(w, `<Error><Code>NoSuchKey</Code><Message>none</Message></Error>`)
				}
			}
			fmt.Println(r.Method, r.URL.Path, strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=ak/"))
		}))
		defer srv.Close()
		c := s3.New(s3.Options{Region: "us-east-1", BaseEndpoint: aws.String(srv.URL), UsePathStyle: true, Credentials: credentials.NewStaticCredentialsProvider("ak", "sk", ""), RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired})
		ctx := context.Background()
		_, err := c.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String("b"), Key: aws.String("k/1 é"), Body: strings.NewReader("body")})
		fmt.Println(err)
		g, err := c.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String("b"), Key: aws.String("k/1 é")})
		if err != nil {
			fmt.Println(err)
			return
		}
		b, _ := io.ReadAll(g.Body)
		fmt.Println(string(b), g.Metadata)
		ls, err := c.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String("b")})
		fmt.Println(err, *ls.KeyCount, *ls.Contents[0].Key, *ls.Contents[0].Size)
		_, err = c.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String("b"), Key: aws.String("no")})
		fmt.Printf("%v\n", err)
	})
}
