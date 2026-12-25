package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type User struct {
	Name  string `json:"name" xml:"name" form:"name" query:"name"`
	Email string `json:"email" xml:"email" form:"email" query:"email"`
}

func main() {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.BodyLimit("1K"))
	e.GET("/", func(c echo.Context) error { return c.String(http.StatusOK, "Hello, World!") })
	e.GET("/people/:id", func(c echo.Context) error { return c.String(http.StatusOK, c.Param("id")) })
	e.GET("/show", func(c echo.Context) error {
		return c.String(http.StatusOK, "team:"+c.QueryParam("team")+", member:"+c.QueryParam("member"))
	})
	e.POST("/users", func(c echo.Context) error {
		u := new(User)
		if err := c.Bind(u); err != nil {
			return err
		}
		if c.QueryParam("xml") != "" {
			return c.XML(http.StatusCreated, u)
		}
		return c.JSON(http.StatusCreated, u)
	})
	e.GET("/fail", func(c echo.Context) error { return errors.New("inner") })
	e.GET("/teapot", func(c echo.Context) error { return echo.NewHTTPError(http.StatusTeapot, "short and stout") })
	e.GET("/panic", func(c echo.Context) error { panic("oops") })
	g := e.Group("/admin")
	g.Use(middleware.BasicAuth(func(username, password string, c echo.Context) (bool, error) {
		return username == "joe" && password == "secret", nil
	}))
	g.GET("/files/*", func(c echo.Context) error { return c.HTML(200, "<b>"+c.Param("*")+"</b>") })
	e.Logger.SetOutput(io.Discard)

	server := httptest.NewServer(e)
	defer server.Close()
	do := func(method, path, ctype, body string) {
		req, _ := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		if strings.Contains(path, "ok") {
			req.SetBasicAuth("joe", "secret")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Println(err)
			return
		}
		b, _ := io.ReadAll(resp.Body)
		fmt.Printf("%s %s -> %d %s %q\n", method, path, resp.StatusCode, resp.Header.Get("Content-Type"), b)
	}
	do("GET", "/", "", "")
	do("GET", "/people/Joe", "", "")
	do("GET", "/show?team=x-men&member=wolverine", "", "")
	do("POST", "/users", "application/json", `{"name":"Joe","email":"joe@x"}`)
	do("POST", "/users?xml=1", "application/x-www-form-urlencoded", "name=Ann&email=ann%40x")
	do("POST", "/users", "application/json", `{"name":1}`)
	do("POST", "/users", "application/json", `{"name":`)
	do("POST", "/users", "text/plain", "x")
	do("POST", "/users", "application/json", strings.Repeat("x", 2000))
	do("GET", "/fail", "", "")
	do("GET", "/teapot", "", "")
	do("GET", "/panic", "", "")
	do("DELETE", "/", "", "")
	do("GET", "/admin/files/a/b", "", "")
	do("GET", "/admin/files/ok/b", "", "")
	fmt.Println(len(e.Routes()))
}
