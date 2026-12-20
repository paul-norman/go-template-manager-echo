package templateManagerEcho

import (
	"embed"
	"fmt"
	"io"
	"reflect"

	"github.com/labstack/echo/v5"
	TM "github.com/paul-norman/go-template-manager"
)

// Ensure that the Echo interface is always fulfilled
var _ echo.Renderer = (*Renderer)(nil)

// Convenience type allowing any variables types to be passed in
type Params map[string]any

// Struct wrapper allowing override of the Render function
type Renderer struct {
	*TM.TemplateManager
}

// Creates a new instance using the templates in `directory` that have any of the `extensions`
func Init(directory string, extensions ...string) *Renderer {
	return &Renderer{ TM.Init(directory, extensions...) }
}

// Creates a new instance using an embedded filesystem
func InitEmbed(fileSystem embed.FS, directory string, extensions ...string) *Renderer {
	return &Renderer{ TM.InitEmbed(fileSystem, directory, extensions...) }
}

// Renders a single template
func (r *Renderer) Render(c *echo.Context, writer io.Writer, name string, data any) error {
	params, err := parseData(data)
	if err != nil {
		return err
	}

	return r.TemplateManager.Render(name, params, writer)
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
