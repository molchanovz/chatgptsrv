package app

import (
	"chatgptsrv/pkg/chatgpt"
	"context"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/vmkteam/appkit"
	"github.com/vmkteam/embedlog"
	"github.com/vmkteam/zenrpc/v2"
)

type Config struct {
	Server struct {
		Host      string
		Port      int
		IsDevel   bool
		EnableVFS bool
	}
	OpenAI struct {
		Token string
		Model string
	}
}

type App struct {
	embedlog.Logger
	appName string
	cfg     Config
	echo    *echo.Echo
	rpcSrv  *zenrpc.Server

	chatGPTManager *chatgpt.Manager
}

func New(appName string, sl embedlog.Logger, cfg Config) *App {
	a := &App{
		appName: appName,
		cfg:     cfg,
		echo:    appkit.NewEcho(),
		Logger:  sl,
	}

	a.chatGPTManager = chatgpt.NewManager(cfg.OpenAI.Token, cfg.OpenAI.Model)
	return a
}

// Run is a function that runs application.
func (a *App) Run(ctx context.Context) error {
	a.registerMetrics()
	a.registerHandlers()
	a.registerDebugHandlers()
	a.registerAPIHandlers()
	a.registerMetadata()

	return a.runHTTPServer(ctx, a.cfg.Server.Host, a.cfg.Server.Port)
}

// Shutdown is a function that gracefully stops HTTP server.
func (a *App) Shutdown(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return a.echo.Shutdown(ctx)
}

// registerMetadata is a function that registers meta info from service. Must be updated.
func (a *App) registerMetadata() {
	opts := appkit.MetadataOpts{
		HasPublicAPI:  true,
		HasPrivateAPI: true,
		Services:      []appkit.ServiceMetadata{
			// NewServiceMetadata("srv", MetadataServiceTypeAsync),
		},
	}

	md := appkit.NewMetadataManager(opts)
	md.RegisterMetrics()

	a.echo.GET("/debug/metadata", md.Handler)
}
