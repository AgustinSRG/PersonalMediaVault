// HTTP Server

// cSpell:ignore Subrouter, msapplication, mstile

package api

import (
	"crypto/tls"
	"errors"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	handlers "github.com/AgustinSRG/gorilla-handlers"
	"github.com/gorilla/mux"
)

var (
	CORS_INSECURE_MODE_ENABLED = false // Insecure CORS mode for development and testing
)

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

// Logging middleware to log requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mark stating time
		startTime := time.Now()

		lrw := loggingResponseWriter{w, http.StatusOK}

		// Call the next handler, which can be another middleware in the chain, or the final handler.
		next.ServeHTTP(&lrw, r)

		// Log request
		utils.LogRequest(r, lrw.statusCode, time.Since(startTime))
	})
}

// CORS middleware, only applied when CORS_INSECURE_MODE_ENABLED = true
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CORS
		corsOrigin := r.Header.Get("origin")

		if corsOrigin == "" {
			corsOrigin = "*"
		}

		w.Header().Set("Access-Control-Allow-Origin", corsOrigin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		allowMethods := r.Header.Get("access-control-request-method")

		if allowMethods != "" {
			w.Header().Set("Access-Control-Allow-Methods", allowMethods)
		}

		allowHeaders := r.Header.Get("access-control-request-headers")

		if allowHeaders != "" {
			w.Header().Set("Access-Control-Allow-Headers", allowHeaders)
		}

		w.Header().Set("Access-Control-Max-Age", "86400")

		// Call the next handler, which can be another middleware in the chain, or the final handler.
		next.ServeHTTP(w, r)
	})
}

// Handler for the OPTIONS method, only when CORS_INSECURE_MODE_ENABLED = true
func corsHeadInsecure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			w.WriteHeader(200)
		} else {
			next.ServeHTTP(w, r)
		}
	})
}

// Adds cache TTL to static asset requests
func cacheTTLAdd(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// Runs HTTP server
// Creates mux router and launches the listener
// NOTE: This method locks the thread forever, run with coroutine: go RunHTTPServer(p, b)
// port - Port to listen
// bindAddr - Bind address
// isTest - True for testing, false for actual server
// Returns the router
func RunHTTPServer(port string, bindAddr string, isTest bool) *mux.Router {
	router := mux.NewRouter()

	// Logging middleware
	router.Use(loggingMiddleware)

	if CORS_INSECURE_MODE_ENABLED {
		utils.LogWarning("CORS insecure mode enabled. Use this only for development")
		router.Use(corsMiddleware)
	}

	registerApiRoutes(router)

	// Is Test?
	if isTest {
		return router
	}

	// Static frontend

	frontend_path := os.Getenv("FRONTEND_PATH")

	if frontend_path == "" {
		frontend_path = "../frontend/dist/"
	}

	if CORS_INSECURE_MODE_ENABLED {
		router.Use(corsHeadInsecure)
	}

	mime.AddExtensionType(".js", "text/javascript") //nolint:errcheck

	router.Path("/favicon.ico").Methods("GET").Handler(handlers.CompressHandler(cacheTTLAdd(http.HandlerFunc(handleFavicon))))
	router.Path("/img/icons/{file}").Methods("GET").Handler(handlers.CompressHandler(cacheTTLAdd(http.HandlerFunc(handleImageFile))))
	router.PathPrefix("/").Handler(handlers.CompressHandler(cacheTTLAdd(http.FileServer(http.Dir(frontend_path)))))

	// Run server

	certFile := os.Getenv("SSL_CERT")
	keyFile := os.Getenv("SSL_KEY")

	if certFile != "" && keyFile != "" {
		// SSL
		runHTTPSecureServer(port, bindAddr, certFile, keyFile, router)
	} else {
		// Regular HTTP
		runHTTPServer(port, bindAddr, router)
	}

	return nil
}

// Runs Secure HTTPS server listener
// portOption - Port to listen
// bindAddr - Bind address
// certFile - Path to certificate file
// keyFile - Path to private key file
// router - Mux router
func runHTTPSecureServer(portOption string, bindAddr string, certFile string, keyFile string, router *mux.Router) {
	bind_addr := bindAddr

	// Setup HTTPS server
	var ssl_port int
	ssl_port = 443
	customSSLPort := portOption
	if customSSLPort != "" {
		p, e := strconv.Atoi(customSSLPort)
		if e == nil {
			ssl_port = p
		}
	}

	// Check key pair
	_, err := tls.LoadX509KeyPair(certFile, keyFile)

	if err != nil {
		utils.LogError(err)
		os.Exit(6)
	}

	// Listen
	utils.LogInfo("[SSL] Listening on " + bind_addr + ":" + strconv.Itoa(ssl_port))
	errSSL := http.ListenAndServeTLS(bind_addr+":"+strconv.Itoa(ssl_port), certFile, keyFile, router)

	if errSSL != nil {
		utils.LogError(errSSL)
		os.Exit(5)
	}
}

// Runs flat HTTP server listener
// portOption - Port to listen
// bindAddr - Bind address
// router - Mux router
func runHTTPServer(portOption string, bindAddr string, router *mux.Router) {
	bind_addr := bindAddr

	// Setup HTTP server
	var tcp_port int
	tcp_port = 80
	customTCPPort := portOption
	if customTCPPort != "" {
		p, e := strconv.Atoi(customTCPPort)
		if e == nil {
			tcp_port = p
		}
	}

	// Listen
	utils.LogInfo("[HTTP] Listening on " + bind_addr + ":" + strconv.Itoa(tcp_port))
	errHTTP := http.ListenAndServe(bind_addr+":"+strconv.Itoa(tcp_port), router)

	if errHTTP != nil {
		utils.LogError(errHTTP)
		os.Exit(5)
	}
}

// Handles favicon request
// response - HTTP response handler
// request - HTTP request handler
func handleFavicon(response http.ResponseWriter, request *http.Request) {
	file := filepath.Join(core.GetVault().Path, "favicon.ico")

	if _, err := os.Stat(file); err == nil {
		http.ServeFile(response, request, file)
	} else if errors.Is(err, os.ErrNotExist) {
		frontend_path := os.Getenv("FRONTEND_PATH")

		if frontend_path == "" {
			frontend_path = "../frontend/dist/"
		}

		http.ServeFile(response, request, filepath.Join(frontend_path, "favicon.ico"))
	} else {
		response.WriteHeader(500)
		response.Write([]byte("Internal server error. Check logs for details.")) //nolint:errcheck
		utils.LogError(err)
	}
}

var ALLOWED_IMAGES_OVERRIDE = map[string]bool{
	"android-chrome-192x192.png":          true,
	"android-chrome-512x512.png":          true,
	"android-chrome-maskable-192x192.png": true,
	"android-chrome-maskable-512x512.png": true,
	"apple-touch-icon.png":                true,
	"apple-touch-icon-60x60.png":          true,
	"apple-touch-icon-76x76.png":          true,
	"apple-touch-icon-120x120.png":        true,
	"apple-touch-icon-152x152.png":        true,
	"apple-touch-icon-180x180.png":        true,
	"favicon.png":                         true,
	"favicon.svg":                         true,
	"favicon-16x16.png":                   true,
	"favicon-32x32.png":                   true,
	"msapplication-icon-144x144.png":      true,
	"mstile-150x150.png":                  true,
}

// Handles image file request
// response - HTTP response handler
// request - HTTP request handler
func handleImageFile(response http.ResponseWriter, request *http.Request) {
	vars := mux.Vars(request)

	fileName := vars["file"]

	if !ALLOWED_IMAGES_OVERRIDE[fileName] {
		response.WriteHeader(404)
		return
	}

	file := filepath.Join(core.GetVault().Path, "img", "icons", fileName)

	if _, err := os.Stat(file); err == nil {
		http.ServeFile(response, request, file)
	} else if errors.Is(err, os.ErrNotExist) {
		frontend_path := os.Getenv("FRONTEND_PATH")

		if frontend_path == "" {
			frontend_path = "../frontend/dist/"
		}

		http.ServeFile(response, request, filepath.Join(frontend_path, "img", "icons", fileName))
	} else {
		response.WriteHeader(500)
		response.Write([]byte("Internal server error. Check logs for details.")) //nolint:errcheck
		utils.LogError(err)
	}
}
