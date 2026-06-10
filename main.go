package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"tgmanager/internal/config"
	"tgmanager/internal/db"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dbPath := config.DefaultDatabasePath()
	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}

	app := NewApp(conn, dbPath)

	err = wails.Run(&options.App{
		Title:     "Telegram Account Control Panel",
		Width:     1440,
		Height:    900,
		MinWidth:  1100,
		MinHeight: 700,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 15, G: 17, B: 23, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app.System,
			app.Profile,
			app.Proxy,
			app.Launch,
			app.Backup,
			app.TData,
			app.SessionFile,
			app.Settings,
			app.Audit,
			app.Dashboard,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
	})
	if err != nil {
		log.Fatalf("wails error: %v", err)
	}
}
