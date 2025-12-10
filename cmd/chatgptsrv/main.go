package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"chatgptsrv/pkg/app"

	"github.com/BurntSushi/toml"
	"github.com/namsral/flag"
	"github.com/vmkteam/appkit"
	"github.com/vmkteam/embedlog"
)

const appName = "chatgptsrv"

var (
	fs           = flag.NewFlagSetWithEnvPrefix(os.Args[0], strings.ToUpper(appName), 0)
	flConfigPath = fs.String("config", "./cfg/local.toml", "Path to config file")
	flVerbose    = fs.Bool("verbose", true, "enable debug output")
	flJSONLogs   = fs.Bool("json", true, "enable json output")
	flDev        = fs.Bool("dev", true, "enable dev mode")
	cfg          app.Config
)

func main() {
	flag.DefaultConfigFlagname = "config.flag"
	exitOnError(fs.Parse(os.Args[1:]))

	// setup logger
	sl, ctx := embedlog.NewLogger(*flVerbose, *flJSONLogs), context.Background()
	if *flDev {
		sl = embedlog.NewDevLogger()
	}
	slog.SetDefault(sl.Log()) // set default logger

	version := appkit.Version()
	sl.Print(ctx, "starting", "app", appName, "version", version)
	if _, err := toml.DecodeFile(*flConfigPath, &cfg); err != nil {
		exitOnError(err)
	}

	// create & run app
	a := app.New(appName, sl, cfg)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// run app and send panic to sentry
	go func() {
		er := a.Run(ctx)
		if errors.Is(er, http.ErrServerClosed) {
			er = nil
		}

		// exit after run failed
		a.PrintOrErr(ctx, "server stopped", er)
		quit <- syscall.SIGTERM
	}()

	<-quit

	if err := a.Shutdown(5 * time.Second); err != nil {
		a.Error(ctx, "shutting down service", "err", err)
	}
}

// exitOnError calls log.Fatal if err wasn't nil.
func exitOnError(err error) {
	if err != nil {
		//nolint:sloglint
		slog.Error(err.Error())
		os.Exit(1)
	}
}
