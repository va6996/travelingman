package main

import (
	"context"
	"embed"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	pathpkg "path"
	"strings"
	"syscall"

	apis_v2 "github.com/va6996/travelingman/apis/v2"
	"github.com/va6996/travelingman/bootstrap"
	"github.com/va6996/travelingman/config"
	"github.com/va6996/travelingman/log"
	"github.com/va6996/travelingman/pb/v2/v2connect"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

//go:embed ui/dist
var uiFS embed.FS

func main() {
	log.Init()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT)
	go func() {
		<-sigChan
		log.Info(context.Background(), "\nProgram terminated externally. Exiting...")
		cancel()
	}()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf(context.Background(), "Failed to load config: %v", err)
	}

	log.ConfigureLevel(cfg.Log.Level)

	app, err := bootstrap.Setup(ctx, cfg)
	if err != nil {
		log.Fatalf(context.Background(), "Setup failed: %v", err)
	}

	port := envPort()
	if port == "" {
		port = "8000"
	}

	mux := http.NewServeMux()

	serverV2 := apis_v2.NewIntentServiceServer(app.IntentAgent, app.DB)
	pathV2, handlerV2 := v2connect.NewTravelServiceV2Handler(serverV2)
	mux.Handle(pathV2, handlerV2)

	uiSubFS, err := fs.Sub(uiFS, "ui/dist")
	if err != nil {
		log.Fatalf(context.Background(), "Failed to create UI sub-filesystem: %v", err)
	}

	uiFileServer := http.FileServer(http.FS(uiSubFS))

	spaHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ext := strings.ToLower(pathpkg.Ext(r.URL.Path))
		switch ext {
		case ".js":
			w.Header().Set("Content-Type", "application/javascript")
		case ".css":
			w.Header().Set("Content-Type", "text/css")
		case ".html":
			w.Header().Set("Content-Type", "text/html")
		case ".woff2":
			w.Header().Set("Content-Type", "font/woff2")
		case ".ttf":
			w.Header().Set("Content-Type", "font/ttf")
		case ".otf":
			w.Header().Set("Content-Type", "font/otf")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".jpg", ".jpeg":
			w.Header().Set("Content-Type", "image/jpeg")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".json":
			w.Header().Set("Content-Type", "application/json")
		}

		cleanPath := strings.TrimPrefix(r.URL.Path, "/")
		if cleanPath == "" {
			cleanPath = "."
		}

		_, err := uiSubFS.Open(cleanPath)
		if err == nil {
			uiFileServer.ServeHTTP(w, r)
			return
		}

		indexFile, err := uiSubFS.Open("index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer indexFile.Close()

		stat, _ := indexFile.Stat()
		http.ServeContent(w, r, "index.html", stat.ModTime(), indexFile.(interface {
			io.ReadSeeker
		}))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/travelingman.v2.TravelServiceV2") {
			handlerV2.ServeHTTP(w, r)
			return
		}
		spaHandler.ServeHTTP(w, r)
	})

	corsHandler := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Connect-Protocol-Version")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			h.ServeHTTP(w, r)
		})
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: h2c.NewHandler(corsHandler(mux), &http2.Server{}),
	}

	go func() {
		<-ctx.Done()
		log.Info(context.Background(), "Shutting down server...")
		srv.Shutdown(context.Background())
	}()

	log.Infof(context.Background(), "Starting server on port %s", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf(context.Background(), "Server failed: %v", err)
	}
}

func envPort() string {
	return os.Getenv("PORT")
}
