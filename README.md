<p align="center">
  <img src="docs/media/valtic/launcher-banner.svg" alt="Valtic Launcher — a Minecraft Java Edition launcher" width="100%">
</p>

<h1 align="center">Valtic Launcher</h1>

<p align="center">A Rust-powered desktop launcher for Minecraft: Java Edition, built for the Valtic community.</p>

<p align="center">
  <a href="https://github.com/Flymak4/ValticLauncher/releases/latest/download/valtic-launcher-setup.exe"><b>Download for Windows</b></a> ·
  <a href="https://github.com/Flymak4/ValticLauncher/releases">Releases</a> ·
  <a href="https://valticsmp.vercel.app/">Valtic SMP</a> ·
  <a href="https://discord.gg/HEGXB6Z6uB">Discord</a> ·
  <a href="https://github.com/Flymak4/ValticLauncher/issues">Report a bug</a>
</p>

## Your Minecraft, all in one place

Valtic Launcher brings your Minecraft instances, versions, modpacks, skins and servers together in a dedicated desktop application. It has a cherry-blossom-inspired interface and a separate Valtic SMP launchpad.

| Feature | What it is for |
| --- | --- |
| **Instances & versions** | Organise separate Minecraft installations and start the version you want to play. |
| **Modpacks & content** | Discover and manage compatible mods, resource packs and modpacks. |
| **Wardrobe** | Manage your Minecraft skins and preview your character. |
| **Local servers** | Create and manage servers from the desktop launcher. |
| **Valtic SMP** | Install the official NeoForge 1.21.1 profile and check server status. |
| **Updates** | Keep the Windows launcher up to date from Valtic's release feed. |

Compatibility and availability vary by game version, loader and release. This is an independently maintained project under active development.

## Download & get started

1. Download [`valtic-launcher-setup.exe`](https://github.com/Flymak4/ValticLauncher/releases/latest/download/valtic-launcher-setup.exe) from the latest Windows release.
2. Run the installer and open Valtic Launcher.
3. Sign in through Microsoft's browser-based authentication with an account that owns Minecraft: Java Edition.
4. Choose or create an instance, then launch it.

**Authentication status:** Valtic's Minecraft Services application approval is pending as of 16 December 2026. Until approval is granted, Microsoft sign-in can succeed while Minecraft Services access is still denied. See [Microsoft sign-in](MICROSOFT_SIGN_IN.md) for configuration and troubleshooting. Valtic does not include Minecraft ownership or bypass authentication.

## Valtic SMP

<p align="center">
  <img src="docs/media/valtic/smp-banner.svg" alt="Valtic SMP — an island coastline under the night sky" width="100%">
</p>

The launcher includes a dedicated Valtic SMP page, with the official modpack and live server-status integration.

- **Server:** `valticsmp.ultramc.co`
- **Official profile:** Minecraft Java Edition 1.21.1 · NeoForge
- **Website:** [valticsmp.vercel.app](https://valticsmp.vercel.app/)
- **Community:** [Join the Discord](https://discord.gg/HEGXB6Z6uB)

## Build from source

The launcher is written in Rust using GPUI and has its own Cargo workspace in `launcher/`.

On Windows, install [Rust](https://rustup.rs/) and the Visual Studio Build Tools with **Desktop development with C++**, then:

```powershell
git clone https://github.com/Flymak4/ValticLauncher.git
cd ValticLauncher/launcher
cargo build --release --locked --bin valtic-launcher
```

The launcher executable is built in `launcher/target/release/`. This command builds the desktop launcher, not the complete release bundle. The [Windows build workflow](.github/workflows/build-valtic-windows.yml) also builds and packages the native game and server components.

- [Launcher developer guide](launcher/README.md)
- [Authentication configuration](MICROSOFT_SIGN_IN.md)
- [Release and update notes](LAUNCHER_UPDATES.md)
- [Contributing](CONTRIBUTING.md)

## Licence & credits

Valtic Launcher is distributed under the [MIT licence](LICENSE). It is based on the open-source [Horizon project](https://github.com/horizon-rust/horizon), created by Ludovic Marie and its contributors. The upstream engine and third-party components retain their original attribution and licences; see [third-party notices](THIRD_PARTY_NOTICES.md).

Valtic Launcher is an unofficial project and is not approved by, associated with or endorsed by Mojang or Microsoft. Minecraft and its assets belong to their respective rights holders.
