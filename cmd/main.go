package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/SlyOtis/quillborne/internal/broker"
	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/SlyOtis/quillborne/internal/qubo"
	"github.com/SlyOtis/quillborne/internal/state"
	"github.com/SlyOtis/quillborne/internal/storage"
	"github.com/SlyOtis/quillborne/internal/version"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	em "github.com/labstack/echo/v5/middleware"
	"github.com/nimling/nimtel"
	saecho "github.com/nimling/samna-auth-middleware/v2/disciple/echo"
	sam "github.com/nimling/samna-auth-middleware/v2/disciple/sam"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	smw "github.com/nimling/samna-auth-middleware/v2/smw"
	"github.com/nimling/samna-auth-middleware/v2/uptime"
)

func main() {
	_ = godotenv.Overload(".env")

	if version.Version == "dev" && os.Getenv("SERVER_VERSION") != "" {
		version.Version = os.Getenv("SERVER_VERSION")
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "4290"
	}
	htmlPath := os.Getenv("SERVER_HTML_PATH")
	if htmlPath == "" {
		htmlPath = "./web/dist"
	}
	allowedOrigins := os.Getenv("SERVER_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:5173,http://localhost:" + serverPort
	}

	level := slog.LevelInfo
	switch strings.ToLower(os.Getenv("SERVER_LOG_LEVEL")) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	e := handler.GetEcho(echo.Config{
		Logger:      slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})),
		IPExtractor: echo.ExtractIPFromXFFHeader(),
	})

	shutdownTelemetry, err := nimtel.Init(context.Background(), nimtel.Config{
		ServiceName:    os.Getenv("SAUTH_APP_SLUG"),
		ServiceVersion: version.Version,
		Environment:    os.Getenv("SERVER_ENVIRONMENT"),
		Debug:          strings.EqualFold(os.Getenv("SERVER_LOG_LEVEL"), "debug"),
	})
	if err != nil {
		log.Fatalf("init telemetry: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTelemetry(ctx); err != nil {
			slog.Error("telemetry shutdown", "error", err)
		}
	}()

	if err := db.Init(e.Logger); err != nil {
		log.Fatalf("init postgres: %v", err)
	}
	if _, err := sdb.Init(e.Logger); err != nil {
		log.Fatalf("samna auth db init: %v", err)
	}
	if err := broker.Init(context.Background(), db.Instance().DB, handler.GetVerdicts); err != nil {
		log.Fatalf("init broker: %v", err)
	}
	if err := storage.Init(context.Background()); err != nil {
		log.Fatalf("init storage: %v", err)
	}

	e.Use(smw.TelemetryMiddleware())
	e.Use(em.RequestLogger())
	e.Use(em.Recover())
	e.Use(em.RequestID())
	e.Use(em.CORSWithConfig(em.CORSConfig{
		AllowOrigins:     strings.Split(allowedOrigins, ","),
		AllowMethods:     []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete, http.MethodPatch},
		AllowHeaders:     []string{"Authorization", "Content-Type", "Accept"},
		AllowCredentials: true,
	}))

	sam.RegisterStatus(e.Group(uptime.StatusBasePath))

	userAuth := smw.UserAuthMiddleware(nil)

	api := e.Group("/api", handler.GetBodyLimit())
	{
		status := api.Group("/status")
		for _, route := range []echo.Route{
			{Method: http.MethodGet, Path: "/health/liveness", Handler: handler.GetHealthLiveness},
			{Method: http.MethodGet, Path: "/health/readiness", Handler: handler.GetHealthReadiness},
			{Method: http.MethodGet, Path: "/version", Handler: handler.GetVersion},
			{Method: http.MethodGet, Path: "/spec/spec.json", Handler: handler.GetSpec},
		} {
			route.Name = echo.HandlerName(route.Handler)
			if _, err := status.AddRoute(route); err != nil {
				panic(err)
			}
		}

		auth := api.Group("/auth")
		auth.GET("/login", saecho.GetLogin)
		auth.GET("/callback", saecho.GetCallback)
		auth.GET("/logout", saecho.GetLogout)
		sam.RegisterCli(auth)

		me := auth.Group("/me", userAuth)
		for _, route := range []echo.Route{
			{Method: http.MethodGet, Path: "", Handler: saecho.GetMe},
			{Method: http.MethodPut, Path: "", Handler: saecho.PutMe},
			{Method: http.MethodPatch, Path: "", Handler: saecho.PatchMe},
			{Method: http.MethodGet, Path: "/claim", Handler: saecho.GetMeClaims},
			{Method: http.MethodGet, Path: "/organization", Handler: saecho.GetMeOrganizations},
		} {
			route.Name = echo.HandlerName(route.Handler)
			if _, err := me.AddRoute(route); err != nil {
				panic(err)
			}
		}

		handler.PutRoutes(api, userAuth)
	}

	if err := state.Register(e, userAuth, version.Version, qubo.Table().Operations()); err != nil {
		log.Fatalf("state: %v", err)
	}

	e.GET("/*", handler.GetHTML(htmlPath))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()

	if err := sam.Init(runCtx); err != nil {
		log.Fatalf("sync init: %v", err)
	}

	server := &http.Server{Addr: ":" + serverPort, Handler: e, ReadHeaderTimeout: 30 * time.Second}
	e.Logger.Info(fmt.Sprintf("quillborne %s on port %s", version.Version, serverPort))
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server stopped", "error", err)
			stop()
		}
	}()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown", "error", err)
	}
	cancelRun()
	<-sam.Done()
	if err := broker.Instance().Close(); err != nil {
		slog.Error("close broker", "error", err)
	}
	if err := db.Instance().Close(); err != nil {
		slog.Error("close database", "error", err)
	}
	if err := sdb.Instance().Close(); err != nil {
		slog.Error("close samna auth database", "error", err)
	}
}
