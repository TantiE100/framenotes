package httpx

import (
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"time"

	"framenotes/api/internal/platform/failure"
	"framenotes/api/internal/platform/trace"
)

const (
	HeaderRequestID    = "X-Request-ID"
	jsonMediaType      = "application/json"
	multipartMediaType = "multipart/form-data"
)

var (
	ErrTooManyRequests  = failure.TooManyRequests("Demasiados intentos. Espera unos minutos e intenta de nuevo.")
	errBodyType         = failure.Invalid("El cuerpo del pedido debe ser JSON o un formulario de archivo.").WithCode("body_type")
	errCrossOrigin      = failure.Forbidden("El pedido viene de otro sitio.").WithCode("cross_origin")
	errRouteNotFound    = failure.NotFound("La ruta no existe.")
	errMethodNotAllowed = failure.Invalid("El método no está permitido en esta ruta.").WithCode("method_not_allowed")
)

type Limiter interface {
	Allow(key string) (bool, time.Duration)
}

type KeyFunc func(*http.Request) string

func RateLimit(limiter Limiter, key KeyFunc) Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			allowed, retryAfter := limiter.Allow(key(r))
			if !allowed {
				WriteError(w, r, ErrTooManyRequests.WithRetryAfter(retryAfter))
				return
			}
			next(w, r)
		}
	}
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(HeaderRequestID)
		if !trace.ValidID(id) {
			id = trace.NewID()
		}
		w.Header().Set(HeaderRequestID, id)
		next.ServeHTTP(w, r.WithContext(trace.WithID(r.Context(), id)))
	})
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		slog.InfoContext(r.Context(), "http request", "method", r.Method, "path", r.URL.Path,
			"status", recorder.status, "duration_ms", time.Since(started).Milliseconds())
	})
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.ErrorContext(r.Context(), "request panicked", "method", r.Method, "path", r.URL.Path, "panic", recovered)
				writeJSON(w, http.StatusInternalServerError, ErrorBody{Error: unexpectedMessage, Code: failure.CodeInternal})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func NoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func CrossOriginGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !sameHost(origin, r.Host) {
			WriteError(w, r, errCrossOrigin)
			return
		}
		if hasBody(r) && !isAllowedBody(r.Header.Get("Content-Type")) {
			WriteError(w, r, errBodyType)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func jsonFallback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&fallbackWriter{ResponseWriter: w, request: r}, r)
	})
}

type fallbackWriter struct {
	http.ResponseWriter
	request  *http.Request
	replaced bool
}

func (f *fallbackWriter) WriteHeader(status int) {
	if (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) && f.Header().Get("Content-Type") == "text/plain; charset=utf-8" {
		f.replaced = true
		f.Header().Del("Content-Type")
		if status == http.StatusNotFound {
			WriteError(f.ResponseWriter, f.request, errRouteNotFound)
			return
		}
		writeJSON(f.ResponseWriter, http.StatusMethodNotAllowed, ErrorBody{Error: errMethodNotAllowed.Message, Code: errMethodNotAllowed.Code})
		return
	}
	f.ResponseWriter.WriteHeader(status)
}

func (f *fallbackWriter) Write(body []byte) (int, error) {
	if f.replaced {
		return len(body), nil
	}
	return f.ResponseWriter.Write(body)
}

func (f *fallbackWriter) Flush() {
	if flusher, ok := f.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (f *fallbackWriter) Unwrap() http.ResponseWriter {
	return f.ResponseWriter
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Flush() {
	if flusher, ok := s.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

func isSafeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

func hasBody(r *http.Request) bool {
	return r.ContentLength > 0 || len(r.TransferEncoding) > 0
}

func isAllowedBody(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && (mediaType == jsonMediaType || mediaType == multipartMediaType)
}

func sameHost(origin, host string) bool {
	parsed, err := url.Parse(origin)
	return err == nil && parsed.Host == host
}
