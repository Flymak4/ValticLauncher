VALTIC LAUNCHER
===============

Download the current Windows installer:
https://github.com/Flymak4/ValticLauncher/releases/latest/download/valtic-launcher-setup.exe

This repository contains source code. To build the launcher on Windows, install
Rust and Visual Studio Build Tools with the Desktop development with C++ workload.
From the root directory, run:
    cd launcher
    cargo build --release --locked --bin valtic-launcher

For a complete release build, use the Windows build workflow in GitHub Actions.

Microsoft sign-in requires a Microsoft account that owns Minecraft: Java Edition
and Valtic's approved Minecraft Services application registration. See
MICROSOFT_SIGN_IN.md for setup and approval status.

Website: https://valticsmp.vercel.app/
Discord: https://discord.gg/HEGXB6Z6uB
Server:  valticsmp.ultramc.co

See README.md for documentation and LICENSE and THIRD_PARTY_NOTICES.md for
upstream attribution and licence details. This is an unofficial Minecraft project.
