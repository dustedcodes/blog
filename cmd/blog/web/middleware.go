package web

import (
	"net/http"
	"strings"
)

const (
	hstsHeaderValue   = "max-age=63072000; includeSubDomains"
	permissionsPolicy = "accelerometer=(), camera=(), geolocation=(), gyroscope=(), " +
		"magnetometer=(), microphone=(), payment=(), usb=()"
	maxRequestIDLength    = 64
	invalidHostMessage    = "Invalid Host header."
	xRequestIDHeaderName  = "X-Request-ID"
	contentTypeHeaderName = "Content-Type"
)

// SecurityHeaders applies baseline HTTP security headers to all responses.
func SecurityHeaders(isProduction bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hdr := w.Header()
			if isProduction {
				hdr.Set("Strict-Transport-Security", hstsHeaderValue)
			}
			hdr.Set("X-Content-Type-Options", "nosniff")
			hdr.Set("X-Frame-Options", "DENY")
			hdr.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			hdr.Set("Cross-Origin-Opener-Policy", "same-origin")
			hdr.Set("Cross-Origin-Resource-Policy", "same-site")
			hdr.Set("Permissions-Policy", permissionsPolicy)

			next.ServeHTTP(w, r)
		})
	}
}

// AllowHosts rejects requests whose Host header does not match the allowlist in production.
func AllowHosts(isProduction bool, allowedHosts ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(allowedHosts))
	for _, host := range allowedHosts {
		normalized := strings.ToLower(strings.TrimSpace(host))
		if normalized != "" {
			allowed[normalized] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isProduction && len(allowed) > 0 {
				reqHost := strings.ToLower(strings.TrimSpace(r.Host))
				if _, ok := allowed[reqHost]; !ok {
					w.Header().Set(contentTypeHeaderName, "text/plain; charset=utf-8")
					w.WriteHeader(http.StatusMisdirectedRequest)
					_, _ = w.Write([]byte(invalidHostMessage))
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// SanitizeRequestID removes overly long or malformed client-supplied X-Request-ID headers
// so downstream logging middleware generates a clean UUID instead.
func SanitizeRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(xRequestIDHeaderName)
		if requestID != "" && !isValidRequestID(requestID) {
			r.Header.Del(xRequestIDHeaderName)
		}

		next.ServeHTTP(w, r)
	})
}

func isValidRequestID(value string) bool {
	if len(value) > maxRequestIDLength {
		return false
	}

	for idx := range len(value) {
		char := value[idx]
		isAlphaNum := (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9')
		isAllowedPunct := char == '-' || char == '_' || char == '.'
		if !isAlphaNum && !isAllowedPunct {
			return false
		}
	}

	return true
}

// StripTrailingSlash redirects paths with trailing slashes using a safe relative Location
// header that does not echo the Host header or allow protocol-relative open redirects.
func StripTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if len(path) > 1 && strings.HasSuffix(path, "/") {
			target := strings.TrimRight(path, "/")
			target = strings.ReplaceAll(target, "\\", "/")
			target = "/" + strings.TrimLeft(target, "/")

			if r.URL.RawQuery != "" {
				target = target + "?" + r.URL.RawQuery
			}

			//nolint:gosec // relative same-origin path sanitized against host/scheme/backslash open redirects
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}

		next.ServeHTTP(w, r)
	})
}
