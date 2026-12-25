package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/go-resty/resty/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"github.com/gorilla/websocket"
	"github.com/julienschmidt/httprouter"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/rs/cors"
)

type user struct {
	ID    int      `json:"id" form:"id" validate:"required,gt=0"`
	Name  string   `json:"name" form:"name" validate:"required,min=2,max=10" binding:"required,min=2"`
	Email string   `json:"email,omitempty" validate:"omitempty,email"`
	Tags  []string `json:"tags,omitempty" validate:"dive,alphanum"`
}

type claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func show(label string, resp *http.Response, err error) {
	if err != nil {
		fmt.Println(label, "error", err)
		return
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(label, resp.StatusCode, resp.Header.Get("Content-Type"), strings.TrimSpace(string(b)))
}

func echoPart() {
	e := echo.New()
	e.HideBanner = true
	e.Logger.SetOutput(io.Discard)
	e.Use(echomw.Recover(), echomw.RequestID(), echomw.CORSWithConfig(echomw.CORSConfig{AllowOrigins: []string{"https://a.example"}}))
	e.GET("/accounts/:id", func(c echo.Context) error {
		var u struct {
			ID   int    `param:"id"`
			Sort string `query:"sort"`
		}
		if err := c.Bind(&u); err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{"id": u.ID, "sort": u.Sort})
	})
	e.POST("/accounts", func(c echo.Context) error {
		var u user
		if err := c.Bind(&u); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "bad body").SetInternal(err)
		}
		return c.JSON(http.StatusCreated, u)
	})
	e.GET("/panic", func(c echo.Context) error { panic("boom") })
	g := e.Group("/admin", func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().Header.Get("X-Key") != "k" {
				return echo.ErrUnauthorized
			}
			return next(c)
		}
	})
	g.GET("/x*", func(c echo.Context) error { return c.String(200, "admin "+c.Param("*")) })
	s := httptest.NewServer(e)
	defer s.Close()
	r, err := http.Get(s.URL + "/accounts/42?sort=asc")
	show("echo get", r, err)
	r, err = http.Get(s.URL + "/accounts/nan")
	show("echo bad", r, err)
	r, err = http.Post(s.URL+"/accounts", "application/json", strings.NewReader(`{"id":3,"name":"Ann","tags":["a"]}`))
	show("echo post", r, err)
	r, err = http.Post(s.URL+"/accounts", "application/json", strings.NewReader(`{"id":`))
	show("echo post bad", r, err)
	r, err = http.Get(s.URL + "/panic")
	show("echo panic", r, err)
	r, err = http.Get(s.URL + "/admin/xyz")
	show("echo admin", r, err)
	req, _ := http.NewRequest("GET", s.URL+"/admin/xyz", nil)
	req.Header.Set("X-Key", "k")
	req.Header.Set("Origin", "https://a.example")
	r, err = http.DefaultClient.Do(req)
	show("echo admin key", r, err)
	fmt.Println(r.Header.Get("Access-Control-Allow-Origin"), len(r.Header.Get("X-Request-Id")))
}

func ginPart() {
	gin.SetMode(gin.ReleaseMode)
	e := gin.New()
	e.Use(gin.RecoveryWithWriter(io.Discard))
	e.GET("/u/:name/*rest", func(c *gin.Context) { c.JSON(200, gin.H{"name": c.Param("name"), "rest": c.Param("rest")}) })
	e.POST("/u", func(c *gin.Context) {
		var u user
		if err := c.ShouldBind(&u); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.XML(200, u)
	})
	e.GET("/panic", func(c *gin.Context) { var m map[string]int; m["a"]++ })
	s := httptest.NewServer(e)
	defer s.Close()
	r, err := http.Get(s.URL + "/u/bob/a/b")
	show("gin get", r, err)
	r, err = http.Post(s.URL+"/u", "application/json", strings.NewReader(`{"id":1,"name":"x"}`))
	show("gin invalid", r, err)
	r, err = http.Post(s.URL+"/u", "application/x-www-form-urlencoded", strings.NewReader("id=5&name=Eve"))
	show("gin form", r, err)
	r, err = http.Get(s.URL + "/panic")
	show("gin panic", r, err)
}

func routers() {
	c := chi.NewRouter()
	c.Use(chimw.StripSlashes, chimw.Timeout(time.Second), cors.Default().Handler)
	c.Route("/articles", func(r chi.Router) {
		r.Get("/{id:[0-9]+}", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "article %s %s", chi.URLParam(r, "id"), chi.RouteContext(r.Context()).RoutePattern())
		})
		r.With(chimw.NoCache).Get("/", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "list") })
	})
	var routes []string
	chi.Walk(c, func(method, route string, _ http.Handler, mws ...func(http.Handler) http.Handler) error {
		routes = append(routes, fmt.Sprint(method, " ", route, " ", len(mws)))
		return nil
	})
	sort.Strings(routes)
	fmt.Println(routes)
	s := httptest.NewServer(c)
	defer s.Close()
	r, err := http.Get(s.URL + "/articles/12/")
	show("chi", r, err)
	r, err = http.Get(s.URL + "/articles/x")
	show("chi 404", r, err)

	store := sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	m := mux.NewRouter()
	m.HandleFunc("/p/{key}/{n:[0-9]+}", func(w http.ResponseWriter, r *http.Request) {
		sess, _ := store.Get(r, "s")
		n, _ := sess.Values["n"].(int)
		sess.Values["n"] = n + 1
		if err := sess.Save(r, w); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Fprint(w, mux.Vars(r), " ", n)
	}).Methods("GET").Name("p")
	u, err := m.Get("p").URL("key", "k1", "n", "7")
	fmt.Println(u, err)
	up := websocket.Upgrader{}
	m.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			t, p, err := conn.ReadMessage()
			if err != nil {
				return
			}
			conn.WriteMessage(t, []byte(strings.ToUpper(string(p))))
		}
	})
	ms := httptest.NewServer(m)
	defer ms.Close()
	r, err = http.Get(ms.URL + "/p/k1/7")
	cookies := r.Cookies()
	show("mux", r, err)
	req, _ := http.NewRequest("GET", ms.URL+"/p/k1/7", nil)
	req.AddCookie(cookies[0])
	r, err = http.DefaultClient.Do(req)
	show("mux again", r, err)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(ms.URL, "http")+"/ws", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	conn.WriteMessage(websocket.TextMessage, []byte("hello"))
	_, p, err := conn.ReadMessage()
	fmt.Println(string(p), err)
	conn.WriteJSON(user{ID: 1, Name: "ws"})
	var got map[string]any
	fmt.Println(conn.ReadJSON(&got), got)
	conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"), time.Now().Add(time.Second))
	_, _, err = conn.ReadMessage()
	var ce *websocket.CloseError
	fmt.Println(errors.As(err, &ce), websocket.IsCloseError(err, websocket.CloseNormalClosure))

	h := httprouter.New()
	h.GET("/f/*path", func(w http.ResponseWriter, _ *http.Request, ps httprouter.Params) { fmt.Fprint(w, ps) })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/f/a/b", nil))
	fmt.Println(rec.Code, rec.Body)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/f/a/b", nil))
	fmt.Println(rec.Code, rec.Header().Get("Allow"))
}

func tools() {
	v := validator.New()
	err := v.Struct(user{ID: 0, Name: "x", Email: "nope", Tags: []string{"ok", "no way"}})
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			fmt.Println(fe.Namespace(), fe.Tag(), fe.Param(), fe.Kind(), fe.Value())
		}
	}
	key := []byte("secret")
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{"admin", jwt.RegisteredClaims{Subject: "ann", ExpiresAt: jwt.NewNumericDate(time.Unix(4e9, 0))}})
	signed, err := tok.SignedString(key)
	fmt.Println(signed, err)
	var c claims
	parsed, err := jwt.ParseWithClaims(signed, &c, func(t *jwt.Token) (any, error) { return key, nil })
	fmt.Println(parsed.Valid, err, c.Role, c.Subject)
	_, err = jwt.ParseWithClaims(signed+"x", &claims{}, func(t *jwt.Token) (any, error) { return key, nil })
	fmt.Println(errors.Is(err, jwt.ErrTokenSignatureInvalid), err)

	tries := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tries++
		if tries < 3 {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"q": r.URL.Query().Get("q"), "h": r.Header.Get("X-A"), "tries": tries})
	}))
	defer s.Close()
	var out struct {
		Q, H  string
		Tries int
	}
	rc := resty.New().SetRetryCount(3).SetRetryWaitTime(time.Millisecond).AddRetryCondition(func(r *resty.Response, _ error) bool { return r.StatusCode() >= 500 })
	resp, err := rc.R().SetContext(context.Background()).SetQueryParam("q", "a b").SetHeader("X-A", "1").SetResult(&out).Get(s.URL)
	fmt.Println(resp.StatusCode(), err, out)
}

func main() {
	echoPart()
	ginPart()
	routers()
	tools()
}
