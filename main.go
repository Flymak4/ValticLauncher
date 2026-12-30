package main

import (
	"embed"
	"io/fs"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"valtic/internal/core"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	ui, _ := fs.Sub(assets, "frontend")
	app := NewApp()
	err := wails.Run(&options.App{
		Title:            "Valtic",
		Width:            1200,
		Height:           780,
		MinWidth:         980,
		MinHeight:        640,
		Frameless:        true,
		BackgroundColour: &options.RGBA{R: 19, G: 20, B: 24, A: 255},
		AssetServer:      &assetserver.Options{Assets: ui, Handler: core.InstanceBgHandler()},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		Windows:          &windows.Options{WebviewIsTransparent: false, DisableWindowIcon: false, WebviewGpuIsDisabled: true},
	})
	if err != nil {
		panic(err)
	}
}
