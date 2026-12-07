package httpx

import "net/http"

type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

type Middleware func(http.HandlerFunc) http.HandlerFunc

type Access []Middleware

type Router struct {
	mux       *http.ServeMux
	prefix    string
	translate *func(error) error
}

func NewRouter() *Router {
	identity := func(err error) error { return err }
	return &Router{mux: http.NewServeMux(), translate: &identity}
}

func (rt *Router) TranslateErrors(translate func(error) error) {
	*rt.translate = translate
}

func (rt *Router) Route(prefix string, register func(*Router)) {
	register(&Router{mux: rt.mux, prefix: rt.prefix + prefix, translate: rt.translate})
}

func (rt *Router) Get(path string, handler HandlerFunc, access Access) {
	rt.handle(http.MethodGet, path, handler, access)
}

func (rt *Router) Post(path string, handler HandlerFunc, access Access) {
	rt.handle(http.MethodPost, path, handler, access)
}

func (rt *Router) Put(path string, handler HandlerFunc, access Access) {
	rt.handle(http.MethodPut, path, handler, access)
}

func (rt *Router) Patch(path string, handler HandlerFunc, access Access) {
	rt.handle(http.MethodPatch, path, handler, access)
}

func (rt *Router) Delete(path string, handler HandlerFunc, access Access) {
	rt.handle(http.MethodDelete, path, handler, access)
}

func (rt *Router) Handler() http.Handler {
	return Recover(RequestID(Logging(NoStore(CrossOriginGuard(jsonFallback(rt.mux))))))
}

func (rt *Router) handle(method, path string, handler HandlerFunc, access Access) {
	pattern := rt.prefix + path
	if path == "/" && rt.prefix != "" {
		pattern = rt.prefix
	}
	if access == nil {
		panic("route " + method + " " + pattern + " has no access policy")
	}
	wrapped := adapt(handler, rt.translate)
	for i := len(access) - 1; i >= 0; i-- {
		wrapped = access[i](wrapped)
	}
	rt.mux.HandleFunc(method+" "+pattern, wrapped)
}

func adapt(handler HandlerFunc, translate *func(error) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			WriteError(w, r, (*translate)(err))
		}
	}
}
