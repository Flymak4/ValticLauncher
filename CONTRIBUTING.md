# Contributing to Valtic Launcher

Thanks for helping improve Valtic Launcher. Report bugs and suggest improvements in [Issues](https://github.com/Flymak4/ValticLauncher/issues); community discussion is on the [Valtic Discord](https://discord.gg/HEGXB6Z6uB).

## Before submitting changes

- Check existing issues and pull requests before starting.
- Keep changes focused, explain why they are needed, and include reproduction steps or screenshots where useful.
- Preserve upstream copyright and third-party notices. Only include code and assets that you have permission to redistribute; identify their sources and licences.
- Do not commit credentials, account data, Mojang game jars or assets, decompiled source or prepared resources.
- Keep the Valtic launcher separate from upstream engine and shared platform concerns. See [architecture](docs/architecture.md) and [layers](docs/layers.md).
- Preserve Minecraft ownership verification and Microsoft sign-in requirements.
- Use isolated temporary data directories for testing and keep player worlds, accounts and settings untouched.
- Keep user-facing text translation-ready. Do not mark a translation as reviewed unless it has actually been checked by a speaker of that language.

## Development checks

The desktop launcher has its own workspace:

```sh
cd launcher
cargo fmt --check
cargo check --locked --bin valtic-launcher
```

Engine changes may require root-workspace tests and the upstream compatibility harness. The repository includes `tools/check_public_tree.py` and `tools/check_layers.py`; consult the [development map](AGENTS.md) for the corresponding checks.

## Pull requests

Include a clear description, affected files or components, relevant checks and any remaining limitations. Disclose sources and contributors accurately. Changes not tested locally should say so.

[Return to Valtic Launcher](README.md)
