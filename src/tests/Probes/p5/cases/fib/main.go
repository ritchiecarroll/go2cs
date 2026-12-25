package main

import (
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/etag"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

type item struct {
	ID   int    `json:"id" xml:"id" form:"id" query:"id"`
	Name string `json:"name" xml:"name" form:"name" query:"name"`
}

func main() {
	app := fiber.New(fiber.Config{DisableStartupMessage: true, AppName: "try", ErrorHandler: func(c *fiber.Ctx, err error) error {
		code := 500
		var e *fiber.Error
		if errors.As(err, &e) {
			code = e.Code
		}
		return c.Status(code).JSON(fiber.Map{"error": err.Error()})
	}})
	app.Use(recover.New(), requestid.New(requestid.Config{Generator: func() string { return "rid" }}), cors.New())
	app.Use("/z", compress.New(compress.Config{Level: compress.LevelBestSpeed}), etag.New())
	app.Get("/hello/:name?", func(c *fiber.Ctx) error { return c.SendString("hello " + c.Params("name", "you")) })
	app.Get("/z/text", func(c *fiber.Ctx) error { return c.SendString(strings.Repeat("abc ", 500)) })
	app.Get("/panic", func(c *fiber.Ctx) error { panic("oops") })
	api := app.Group("/api", basicauth.New(basicauth.Config{Users: map[string]string{"ann": "pw"}}))
	api.Post("/items", func(c *fiber.Ctx) error {
		var it item
		if err := c.BodyParser(&it); err != nil {
			return fiber.NewError(400, err.Error())
		}
		return c.Status(201).JSON(it)
	})
	app.Get("/q", func(c *fiber.Ctx) error {
		var it item
		if err := c.QueryParser(&it); err != nil {
			return err
		}
		return c.JSON(it)
	})
	app.Get("/n/:id<int;min(5)>", func(c *fiber.Ctx) error { n, err := c.ParamsInt("id"); return c.JSON([]any{n, err}) })
	app.Get("/lim", limiter.New(limiter.Config{Max: 2, Expiration: time.Minute}), func(c *fiber.Ctx) error { return c.SendString("ok") })
	do := func(method, path, body string, h ...string) {
		rq := httptest.NewRequest(method, path, strings.NewReader(body))
		for i := 0; i+1 < len(h); i += 2 {
			rq.Header.Set(h[i], h[i+1])
		}
		rs, err := app.Test(rq, -1)
		if err != nil {
			fmt.Println(path, err)
			return
		}
		b, _ := io.ReadAll(rs.Body)
		s := string(b)
		if e := rs.Header.Get("Content-Encoding"); e != "" {
			s = fmt.Sprint(e, " ", len(b))
		}
		fmt.Println(method, path, rs.StatusCode, rs.Header.Get("Content-Type"), rs.Header.Get("X-Request-Id"), rs.Header.Get("Etag"), s)
	}
	do("GET", "/hello", "")
	do("GET", "/hello/bob", "")
	do("GET", "/z/text", "", "Accept-Encoding", "br")
	do("GET", "/z/text", "", "Accept-Encoding", "gzip")
	do("GET", "/z/text", "", "Accept-Encoding", "deflate")
	do("GET", "/panic", "")
	do("POST", "/api/items", `{"id":3,"name":"x"}`, "Content-Type", "application/json")
	do("POST", "/api/items", `{"id":3,"name":"x"}`, "Content-Type", "application/json", "Authorization", "Basic YW5uOnB3")
	do("POST", "/api/items", `id=4&name=form`, "Content-Type", "application/x-www-form-urlencoded", "Authorization", "Basic YW5uOnB3")
	do("POST", "/api/items", `<item><id>5</id><name>xml</name></item>`, "Content-Type", "application/xml", "Authorization", "Basic YW5uOnB3")
	do("GET", "/q?id=7&name=q", "")
	do("GET", "/n/9", "")
	do("GET", "/n/2", "")
	for i := 0; i < 3; i++ {
		do("GET", "/lim", "")
	}
	do("GET", "/none", "")
	fmt.Println(len(app.GetRoutes(true)), app.Shutdown())
}
