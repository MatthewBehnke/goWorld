package middleware

import (
	"goBaseline/pkg/err"
	"math/rand"
	"net/http"
	"time"

	"github.com/go-chi/render"
)

func RandomError(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rand.Seed(time.Now().Unix())

		// One in three chance of random error.
		if rand.Int31n(3) == 0 {
			errors := []error{err.Unauthorized, err.Forbidden, err.NotFound}
			render.Respond(w, r, errors[rand.Intn(len(errors))])
			return
		}
		next.ServeHTTP(w, r)
	})
}
