package templateManagerGin

import (
	"embed"
	"fmt"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
	TM "github.com/paul-norman/go-template-manager"
)

// Ensure that the Gin interface is always fulfilled
var _ render.HTMLRender = (*Engine)(nil)

// Convenience type allowing any variables types to be passed in
type Params map[string]any

// Struct wrapper allowing override of the Render function
type Engine struct {
	*TM.TemplateManager
}

// Creates a new instance using the templates in `directory` that have any of the `extensions`
func Init(directory string, extensions ...string) *Engine {
	return &Engine{ TM.Init(directory, extensions...) }
}

// Creates a new instance using an embedded filesystem
func InitEmbed(fileSystem embed.FS, directory string, extensions ...string) *Engine {
	return &Engine{ TM.InitEmbed(fileSystem, directory, extensions...) }
}

// Prepares a single template to be rendered
func (e *Engine) Instance(name string, data any) render.Render {
	params, err := parseData(data)

	return &Renderer{ name, params, err, e.TemplateManager }
}

// Struct wrapper replacing `render.HTML`
type Renderer struct {
	name	string
	params	TM.Params
	err		error // Gin provides no means of returning this before `Render` is called
	tm		*TM.TemplateManager
}

// Called by Gin's contextual HTML function.
// Gin sets the status before rendering, so this must be changed if the template fails (otherwise it would be a blank, successful page).
func (r *Renderer) Render(w http.ResponseWriter) error {
	r.WriteContentType(w)

	err := r.err
	if err == nil {
		err = r.tm.Render(r.name, r.params, w)
	}

	if err != nil {
		if writer, ok := w.(gin.ResponseWriter); !ok || !writer.Written() {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}

	return err
}

// Required to fulfil Gin's Interface requirements
func (r *Renderer) WriteContentType(w http.ResponseWriter) {
	header := w.Header()
	if val := header["Content-Type"]; len(val) == 0 {
		header["Content-Type"] = []string{"text/html; charset=utf-8"}
	}
}

// Converts the variables passed by the framework to TM variables. Any type of map with string keys is supported.
func parseData(data any) (TM.Params, error) {
	if data == nil {
		return TM.Params{}, nil
	}

	value := reflect.ValueOf(data)
	if value.Kind() != reflect.Map || value.Type().Key().Kind() != reflect.String {
		return nil, fmt.Errorf("template variables must be a map with string keys, not %T", data)
	}

	params := make(TM.Params, value.Len())
	iter := value.MapRange()
	for iter.Next() {
		params[iter.Key().String()] = iter.Value().Interface()
	}

	return params, nil
}
