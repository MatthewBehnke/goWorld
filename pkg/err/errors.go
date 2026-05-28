package err

import (
	"errors"
	"net/http"

	"github.com/go-chi/render"
)

var (
	Unauthorized = errors.New("Unauthorized")
	Forbidden    = errors.New("Forbidden")
	NotFound     = errors.New("Resource not found")
)

func PresentError(r *http.Request, err error) (*http.Request, interface{}) {
	switch {
	case errors.Is(err, Unauthorized):
		render.Status(r, 401)
	case errors.Is(err, Forbidden):
		render.Status(r, 403)
	case errors.Is(err, NotFound):
		render.Status(r, 404)
	default:
		render.Status(r, 500)
	}
	return r, map[string]string{"error": err.Error()}
}
