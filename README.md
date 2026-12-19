# Valtic Launcher

A small, fast Minecraft: Java Edition launcher written in Go (Wails + the Windows WebView2 already on your PC).

- Microsoft sign-in (device code), vanilla and Fabric, Mojang's own Java runtime
- Version browser, Modrinth mod search, skin and cape wardrobe
- Background art is fetched from Mojang's public launcher feed when the app opens; nothing is bundled

Build: push to `valtic-go` or run the **Build Valtic Launcher (Go)** workflow, then download `ValticLauncher-windows`.
Local: install Go 1.23 and Wails v2, then `wails build`.
