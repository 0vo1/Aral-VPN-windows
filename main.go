package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:            "Aral VPN",
		Width:            424,
		Height:           782,
		MinWidth:         404,
		MinHeight:        660,
		MaxWidth:         520,
		MaxHeight:        960,
		Frameless:        true,
		DisableResize:    false,
		BackgroundColour: &options.RGBA{R: 23, G: 14, B: 8, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    func(ctx context.Context) bool { return app.beforeClose() },
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "8f1e7d92-aral-vpn-desktop",
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				app.showWindow()
			},
		},
		Bind: []interface{}{app},
		Windows: &windows.Options{
			WebviewIsTransparent:              true,
			WindowIsTranslucent:               true,
			BackdropType:                      windows.Acrylic,
			Theme:                             windows.SystemDefault,
			DisableFramelessWindowDecorations: false,
			DisableWindowIcon:                 false,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
