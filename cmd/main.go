package main

import (
	"embed"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"golang.org/x/time/rate"

	"github.com/shortcuts/codes/internal/markdown"
	"github.com/shortcuts/codes/internal/template"
)

const siteURL = "https://shrtcts.fr"

type route struct {
	path        string
	filename    string
	title       string
	description string
}

var routes = []route{
	{
		path:        "",
		filename:    "home.md",
		title:       "Clément Vannicatte · senior software engineer @ Algolia",
		description: "Clément Vannicatte, senior software engineer at Algolia. Distributed systems, data-intensive applications and developer tools.",
	},
	{
		path:        "resume",
		filename:    "resume.md",
		title:       "Resume · Clément Vannicatte, senior software engineer",
		description: "Resume of Clément Vannicatte, senior software engineer at Algolia. Distributed systems, data-intensive applications and developer tools.",
	},
	{
		path:        "dotfiles",
		filename:    "dotfiles.md",
		title:       "macOS dotfiles: Neovim, fish, AeroSpace and Claude Code",
		description: "My macOS dotfiles for two Macs: Neovim, the fish shell, AeroSpace, mise and Claude Code, installed by one script on Apple silicon or Intel.",
	},
}

//go:embed views/*.md views/*.html scripts/*.js css/*.css fonts/*.woff2 img/*.png img/*.jpg img/favicon.ico img/site.webmanifest
var views embed.FS

type server struct {
	isLocal      bool
	lastModified string
	logger       *zap.Logger
	parser       markdown.MarkdownParser
	router       *echo.Echo
}

func (s *server) close() {
	if err := s.router.Close(); err != nil {
		s.logger.Error("error while closing router", zap.Error(err))
	}
}

func newServer() *server {
	server := &server{
		isLocal:      os.Getenv("DEV") != "",
		lastModified: time.Now().Format(time.RFC1123),
	}

	server.router = echo.New()

	server.router.Use(
		middleware.Recover(),
		middleware.Secure(),
		middleware.Gzip(),
		middleware.RemoveTrailingSlash(),
		middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(
			rate.Limit(20),
		)),
	)

	var err error

	if server.isLocal {
		server.logger, err = zap.NewDevelopment()
	} else {
		server.logger, err = zap.NewProduction()
	}

	if err != nil {
		panic(fmt.Sprintf("unable to create logger: %s", err))
	}

	server.router.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Status == http.StatusNotFound || v.Status == http.StatusTooManyRequests {
				return nil
			}

			if strings.Contains(v.URI, "assets") {
				return nil
			}

			server.logger.Info("request", zap.String("URI", v.URI), zap.Int("status", v.Status))

			return nil
		},
	}))

	server.router.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if strings.HasPrefix(c.Request().URL.Path, "/assets/") {
				// shortcut: asset names carry no content hash, so keep the cache short; hash names to cache for a year.
				c.Response().Header().Set("Cache-Control", "public, max-age=3600")
			}

			return next(c)
		}
	})

	server.router.StaticFS("/assets", views)

	// /links moved into the footer of every page; keep old links working.
	server.router.GET("/links", func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/#links")
	})

	server.router.GET("/robots.txt", func(c echo.Context) error {
		return c.String(http.StatusOK, "User-agent: *\nAllow: /\n\nSitemap: "+siteURL+"/sitemap.xml\n")
	})

	server.router.GET("/sitemap.xml", func(c echo.Context) error {
		var b strings.Builder

		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")

		for _, r := range routes {
			b.WriteString("  <url><loc>" + siteURL + "/" + r.path + "</loc></url>\n")
		}

		b.WriteString("</urlset>\n")

		return c.Blob(http.StatusOK, "application/xml; charset=utf-8", []byte(b.String()))
	})

	server.router.Renderer = template.NewTemplate(&views)

	server.parser = markdown.NewParser(views)

	content, err := server.parser.ToHTML("views/404.md")
	if err != nil {
		panic(err)
	}

	server.router.RouteNotFound("*", func(c echo.Context) error {
		return c.Render(http.StatusNotFound, "layout", map[string]any{
			"Content": content,
			"Title":   "Not found · Clément Vannicatte",
			"Path":    "",
			"NoIndex": true,
		})
	})

	return server
}

func (s *server) registerRoute(route route) error {
	content, err := s.parser.ToHTML(fmt.Sprintf("views/%s", route.filename))
	if err != nil {
		return err
	}

	s.router.GET(fmt.Sprintf("/%s", route.path), func(c echo.Context) error {
		c.Response().Header().Add("Last-Modified", s.lastModified)
		return c.Render(http.StatusOK, "layout", map[string]any{
			"Content":     content,
			"Title":       route.title,
			"Description": route.description,
			"Canonical":   siteURL + "/" + route.path,
			"Path":        "/" + route.path,
		})
	})

	return nil
}

func main() {
	s := newServer()
	defer s.close()

	for _, route := range routes {
		if err := s.registerRoute(route); err != nil {
			s.logger.Fatal(fmt.Sprintf("unable to register route %s: %s", route.path, err.Error()))
		}
	}

	baseRoute := ""

	if s.isLocal {
		baseRoute = "localhost"
	}

	err := s.router.StartServer(&http.Server{
		Addr:              baseRoute + ":1313",
		Handler:           s.router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	})
	if err != nil {
		s.logger.Fatal(err.Error())
	}
}
