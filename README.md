# `templateManager` Echo Integration

This is the package for the [`templateManager`](https://github.com/paul-norman/go-template-manager) renderer integration for the [Echo](https://echo.labstack.com) framework.

For all options, please see the main repository.

Requires Echo v5 and Go 1.26 (or later).

```
go get github.com/paul-norman/go-template-manager-echo
```

## Basic Usage

```go
package main

import (
	"log"
	"net/http"

	TM "github.com/paul-norman/go-template-manager-echo"
	"github.com/labstack/echo/v5"
)

func main() {
	renderer := TM.Init("templates", ".html")
	renderer.ExcludeDirectories([]string{"layouts", "partials"}).
			Reload(true).
			Debug(true)
	if err := renderer.Parse(); err != nil {
		log.Fatal(err)
	}

	e := echo.New()
	e.Renderer = renderer

	e.GET("/", func(c *echo.Context) error {
		return c.Render(http.StatusOK, "home.html", TM.Params{
			"Title": "Home",
		})
	})

	e.GET("/test", func(c *echo.Context) error {
		return c.Render(http.StatusOK, "test.html", TM.Params{
			"Title": "Test",
		})
	})

	log.Fatal(e.Start(":8080"))
}
```

## Notes

- Variables may be passed as `TM.Params` or any other map with string keys. Anything else *(e.g. a struct)* returns an error.
- The default engine does not escape anything. If your pages display anything submitted by users, choose the HTML engine: `renderer.TemplateEngine("html")`.
- Templates can be embedded in your program using `TM.InitEmbed(embeddedTemplates, "templates", ".html")`.
