# Valtic Launcher — developer guide

<img src="../docs/media/valtic/launcher-banner.svg" alt="Valtic Launcher" width="100%">

This directory contains the desktop launcher and its independent Cargo workspace. The launcher uses Rust and GPUI; the underlying engine and shared libraries are in the root workspace.

## Build the desktop application

Install Rust and the Windows C++ build tools. From the repository root:

```powershell
cd launcher
cargo build --release --locked --bin valtic-launcher
```

The executable is `target/release/valtic-launcher.exe` relative to this directory. The [Windows workflow](../.github/workflows/build-valtic-windows.yml) builds the launcher, native client and server for the full installer.

## Source layout

| Location | Responsibility |
| --- | --- |
| `src/valtic_home.rs` | Valtic's home screen |
| `src/valtic_smp_page.rs` / `src/valtic_smp.rs` | Official server profile |
| `src/instances.rs` | Instance management |
| `src/java_launch.rs` | Java launch process |
| `src/account.rs` | Microsoft account sign-in |
| `src/wardrobe_page.rs` | Skin wardrobe |
| `src/servers.rs` | Local server management |
| `assets/valtic/` | Valtic's visual assets |

## Configuration

- [Microsoft sign-in](../MICROSOFT_SIGN_IN.md)
- [Launcher updates](../LAUNCHER_UPDATES.md)
- [Development guidelines](../CONTRIBUTING.md)

Use a separate test data directory when running a development build. Never commit account credentials, downloaded game assets, game jars or decompiled sources.

The original engine and launcher internals retain technical identifiers from the upstream project. See the [upstream developer reference](https://github.com/horizon-rust/horizon/tree/main/launcher) and this repository's [licence](../LICENSE) for provenance.

[Return to Valtic Launcher](../README.md)
