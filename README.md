# `templateManager` Gin Integration

This is the package for the [`templateManager`](https://github.com/paul-norman/go-template-manager) renderer integration for the [Gin](https://gin-gonic.com/) framework.

For all options, please see the main repository.

Requires Gin v1.12 and Go 1.25 (or later).

```
go get github.com/paul-norman/go-template-manager-gin
```

## Basic Usage

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"

	TM "github.com/paul-norman/go-template-manager-gin"
)

func main() {
	router := gin.Default()

	engine := TM.Init("templates", ".html")
	engine.ExcludeDirectories([]string{"layouts", "partials"})
	if gin.IsDebugging() {
		engine.Reload(true)
		engine.Debug(true)
	}
	if err := engine.Parse(); err != nil {
		log.Fatal(err)
	}

	router.HTMLRender = engine

	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "home.html", gin.H{
			"Title": "Home",
		})
	})

	router.GET("/test", func(c *gin.Context) {
		c.HTML(200, "test.html", gin.H{
			"Title": "Test",
		})
	})

	router.Run()
}
```

## Notes

- Variables may be passed as `gin.H` or any other map with string keys. Anything else *(e.g. a struct)* returns an error.
- The default engine does not escape anything. If your pages display anything submitted by users, choose the HTML engine: `engine.TemplateEngine("html")`.
- Templates can be embedded in your program using `TM.InitEmbed(embeddedTemplates, "templates", ".html")`.
- If a template fails the status is set to 500 and the error is added to `c.Errors`, so that middleware can display an error page.
