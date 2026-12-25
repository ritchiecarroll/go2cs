package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

type Person struct {
	Name string   `json:"name" xml:"name" form:"name" query:"name"`
	Pass string   `json:"pass" xml:"pass" form:"pass" query:"pass"`
	Tags []string `query:"tags"`
}

func main() {
	app := fiber.New(fiber.Config{DisableStartupMessage: true, ErrorHandler: func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		var e *fiber.Error
		if errors.As(err, &e) {
			code = e.Code
		}
		return c.Status(code).SendString("error: " + err.Error())
	}})
	app.Use(recover.New(), cors.New(), requestid.New(requestid.Config{Generator: func() string { return "id-1" }}))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("Hello, World!") })
	app.Get("/api/*", func(c *fiber.Ctx) error { return c.SendString("path " + c.Params("*")) })
	app.Get("/flights/:from-:to", func(c *fiber.Ctx) error { return c.SendString("From: " + c.Params("from") + ", To: " + c.Params("to")) })
	app.Get("/user/:name/:age<int>?", func(c *fiber.Ctx) error {
		n, err := c.ParamsInt("age", 9)
		return c.JSON(fiber.Map{"name": c.Params("name"), "age": n, "err": err})
	})
	app.Get("/q", func(c *fiber.Ctx) error {
		p := new(Person)
		if err := c.QueryParser(p); err != nil {
			return err
		}
		return c.JSON(p)
	})
	app.Post("/body", func(c *fiber.Ctx) error {
		p := new(Person)
		if err := c.BodyParser(p); err != nil {
			return err
		}
		return c.XML(p)
	})
	app.Post("/upload", func(c *fiber.Ctx) error {
		f, err := c.FormFile("doc")
		if err != nil {
			return err
		}
		return c.SendString(fmt.Sprint(f.Filename, " ", f.Size, " ", c.FormValue("k")))
	})
	app.Get("/teapot", func(c *fiber.Ctx) error { return fiber.NewError(418, "short") })
	app.Get("/panic", func(c *fiber.Ctx) error { panic("I'm an error") })
	app.Get("/redirect", func(c *fiber.Ctx) error { return c.Redirect("/", 301) })
	app.Get("/cookie", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{Name: "a", Value: "b", HTTPOnly: true})
		return c.SendStatus(204)
	})
	g := app.Group("/admin", basicauth.New(basicauth.Config{Users: map[string]string{"john": "doe"}}))
	g.Get("/x", func(c *fiber.Ctx) error { return c.SendString("admin " + c.Locals("username").(string)) }).Name("adminx")
	app.Use(func(c *fiber.Ctx) error { return c.Status(404).SendString("Sorry can't find that!") })
	do := func(method, path, ctype, body, auth string) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		if auth != "" {
			req.SetBasicAuth("john", auth)
		}
		resp, err := app.Test(req, -1)
		if err != nil {
			fmt.Println(err)
			return
		}
		b, _ := io.ReadAll(resp.Body)
		fmt.Printf("%s %s -> %d %q %s %q %q\n", method, path, resp.StatusCode, b, resp.Header.Get("X-Request-Id"), resp.Header.Get("Location"), resp.Header.Get("Set-Cookie"))
	}
	do("GET", "/", "", "", "")
	do("GET", "/api/a/b", "", "", "")
	do("GET", "/flights/LAX-SFO", "", "", "")
	do("GET", "/user/ann/7", "", "", "")
	do("GET", "/user/ann", "", "", "")
	do("GET", "/user/ann/x", "", "", "")
	do("GET", "/q?name=john&pass=doe&tags=a&tags=b", "", "", "")
	do("POST", "/body", "application/json", `{"name":"j","pass":"p"}`, "")
	do("POST", "/body", "application/x-www-form-urlencoded", "name=j&pass=q%20r", "")
	do("POST", "/body", "application/json", `{"name":`, "")
	do("POST", "/body", "text/plain", "x", "")
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("doc", "f.txt")
	fw.Write([]byte("hello"))
	w.WriteField("k", "v")
	w.Close()
	do("POST", "/upload", w.FormDataContentType(), buf.String(), "")
	do("GET", "/teapot", "", "", "")
	do("GET", "/panic", "", "", "")
	do("GET", "/redirect", "", "", "")
	do("GET", "/cookie", "", "", "")
	do("GET", "/admin/x", "", "", "")
	do("GET", "/admin/x", "", "", "doe")
	do("GET", "/none", "", "", "")
	do("DELETE", "/", "", "", "")
	for _, r := range app.GetRoutes(true) {
		if r.Method == "GET" {
			fmt.Println(r.Method, r.Path, r.Name, r.Params)
		}
	}
}
