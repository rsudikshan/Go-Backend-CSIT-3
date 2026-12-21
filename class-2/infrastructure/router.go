package infrastructure

import "net/http"

type Router struct {
	Mux *http.ServeMux
}

func NewRouter() *Router {
	return &Router{
		Mux: http.NewServeMux(),
	}
}

func (r *Router) ListenAndServe(){
	http.ListenAndServe(":8080", r.Mux)
}