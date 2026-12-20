package templateManagerGin

import (
	"embed"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
)

//go:embed testdata/templates
var embeddedTemplates embed.FS

// Creates a server with a single page and returns a function that requests it
func testServer(tester *testing.T, engine *Engine, name string, data any) func() (int, string, string) {
	tester.Helper()
	if err := engine.Parse(); err != nil {
		tester.Fatal(err)
	}
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.HTMLRender = engine
	router.GET("/", func(c *gin.Context) { c.HTML(http.StatusOK, name, data) })

	return func() (int, string, string) {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

		return recorder.Code, recorder.Header().Get("Content-Type"), recorder.Body.String()
	}
}

func testRequest(tester *testing.T, engine *Engine, name string, data any) (int, string, string) {
	tester.Helper()

	return testServer(tester, engine, name, data)()
}

func testEngines(configure func(engine *Engine)) map[string]*Engine {
	engines := map[string]*Engine{
		"files":	Init("testdata/templates", ".html", ".txt"),
		"embedded":	InitEmbed(embeddedTemplates, "testdata/templates", ".html", ".txt"),
	}
	for _, engine := range engines {
		configure(engine)
	}

	return engines
}

func TestRender(tester *testing.T) {
	tests := []struct { name string; data any; text string; html string } {
		{ "home.html", gin.H{"Title": "<i>"}, `<html lang="en"><i></html>`, `<html lang="en">&lt;i&gt;</html>` },
		{ "home.html", map[string]any{"Title": "a"}, `<html lang="en">a</html>`, `<html lang="en">a</html>` },
		{ "home.html", map[string]string{"Title": "a", "Lang": "fr"}, `<html lang="fr">a</html>`, `<html lang="fr">a</html>` },
		{ "component.html", gin.H{"Title": "<i>", "List": []string{"&"}}, `<b><i></b><ul><li>&</li></ul>`, `<b>&lt;i&gt;</b><ul><li>&amp;</li></ul>` },
		{ "static.txt", nil, `static`, `static` },
	}

	for _, language := range []string{"text", "html"} {
		for source, engine := range testEngines(func(engine *Engine) { engine.TemplateEngine(language) }) {
			for _, test := range tests {
				expected := test.text
				if language == "html" {
					expected = test.html
				}

				status, contentType, body := testRequest(tester, engine, test.name, test.data)
				if status != http.StatusOK || body != expected || !strings.HasPrefix(contentType, "text/html") {
					tester.Errorf("%s %s %s\n\tProduced: %d %s %s\n\tExpected: %s", source, language, test.name, status, contentType, body, expected)
				}
			}
		}
	}
}

func TestRenderErrors(tester *testing.T) {
	tests := []struct { name string; data any } {
		{ "missing.html", nil },
		{ "broken.html", nil },
		{ "home.html", struct{ Title string }{ "a" } },
		{ "home.html", []string{"a"} },
	}

	for source, engine := range testEngines(func(engine *Engine) {}) {
		for _, test := range tests {
			status, _, body := testRequest(tester, engine, test.name, test.data)
			if status != http.StatusInternalServerError || strings.Contains(body, "partial output") {
				tester.Errorf("%s %s %v should be an error, not: %d %s", source, test.name, test.data, status, body)
			}
		}
	}
}

func TestConcurrentRender(tester *testing.T) {
	for _, reload := range []bool{false, true} {
		for _, engine := range testEngines(func(engine *Engine) { engine.Reload(reload) }) {
			handler := testServer(tester, engine, "home.html", gin.H{"Title": "a"})
			wait := sync.WaitGroup{}
			for range 20 {
				wait.Add(1)
				go func() {
					defer wait.Done()
					if status, _, body := handler(); status != http.StatusOK || body != `<html lang="en">a</html>` {
						tester.Errorf("Produced: %d %s", status, body)
					}
				}()
			}
			wait.Wait()
		}
	}
}

func TestErrorsReachMiddleware(tester *testing.T) {
	engine := Init("testdata/templates", ".html")
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.HTMLRender = engine
	router.Use(func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			c.String(http.StatusInternalServerError, "custom error page")
		}
	})
	router.GET("/", func(c *gin.Context) { c.HTML(http.StatusOK, "missing.html", nil) })

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusInternalServerError || recorder.Body.String() != "custom error page" {
		tester.Errorf("Produced: %d %s", recorder.Code, recorder.Body.String())
	}
}
