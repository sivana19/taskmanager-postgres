package http

import (
	"net/http"
	"strings"

	"github.com/sivana19/taskmanager-postgres/internal/infrastructure/auth"
)

// NewRouter wires routes using only the standard library's net/http mux.
// No third-party router needed at this scale - gorilla/mux or chi become
// worth it once you have path params more complex than "/tasks/{id}".
func NewRouter(taskHandler *TaskHandler, userHandler *UserHandler, jwtManager *auth.JWTManager) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)

	protected := AuthMiddleware(jwtManager)

	mux.Handle("POST /tasks", protected(http.HandlerFunc(taskHandler.Create)))
	mux.Handle("GET /tasks", protected(http.HandlerFunc(taskHandler.List)))

	// Go 1.22's net/http supports method + wildcard patterns natively,
	// so no extra router dependency is needed for /tasks/{id}.
	mux.Handle("GET /tasks/{id}", protected(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := parseIDParam(r.URL.Path, "/tasks/")
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid task id")
			return
		}
		taskHandler.Get(w, r, id)
	})))
	mux.Handle("PUT /tasks/{id}", protected(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := parseIDParam(r.URL.Path, "/tasks/")
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid task id")
			return
		}
		taskHandler.Update(w, r, id)
	})))
	mux.Handle("DELETE /tasks/{id}", protected(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := parseIDParam(r.URL.Path, "/tasks/")
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid task id")
			return
		}
		taskHandler.Delete(w, r, id)
	})))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return logRequests(mux)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/health") {
			println(r.Method + " " + r.URL.Path)
		}
		next.ServeHTTP(w, r)
	})
}
