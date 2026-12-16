//! Valtic's native title screen, isolated from playable instances.
use super::*;
use crate::i18n::tr;
mod command;

const EXPORTERS: &[(&str, &[u8])] = include!(concat!(env!("OUT_DIR"), "/valtic_exporters.rs"));

pub fn supported() -> bool {
    cfg!(windows)
        && GAME_RELEASE_REPO != REPO
        && CLIENT == "valtic-client.exe"
        && !EXPORTERS.is_empty()
}

pub fn release_tag(tag: &str) -> bool {
    tag.strip_prefix("v1.0.")
        .is_some_and(|n| !n.is_empty() && n.bytes().all(|c| c.is_ascii_digit()))
}

fn matching_install(dir: &Path) -> bool {
    if !supported() || !dir.join(CLIENT).is_file() || !dir.join(COMPLETE).is_file() {
        return false;
    }
    let Ok(pins) =
        serde_json::from_str::<serde_json::Value>(include_str!("../../../research-lock.json"))
    else {
        return false;
    };
    read_json(&dir.join("research-lock.json"))
        .is_some_and(|lock| lock["minecraft"] == pins["minecraft"])
}

// Installed Valtic builds may contain no external preparation program. Use
// exactly the source files bundled with this launcher's preparation library.
pub(super) fn install_exporters(dir: &Path) -> Result<bool, String> {
    if !matching_install(dir) || dir.join("tools/prepare_native_client.py").is_file() {
        return Ok(false);
    }
    let parity = dir.join("mods/horizon/src/test/java/dev/horizonlab/parity");
    fs::create_dir_all(&parity).map_err(|e| e.to_string())?;
    for &(name, bytes) in EXPORTERS {
        let path = parity.join(name);
        if fs::read(&path).as_deref().ok() != Some(bytes) {
            fs::write(&path, bytes).map_err(|e| format!("{}: {e}", path.display()))?;
        }
    }
    Ok(true)
}

pub fn home() -> PathBuf {
    game_home().join("menu-preview")
}

/// Called on a worker. Assets can only come from existing prepared files
/// or the player's local installation. A failure never falls through to Play.
pub fn launch(
    tag: &str,
    minecraft: Option<PathBuf>,
    log: &dyn Fn(String),
) -> Result<Command, String> {
    if !release_tag(tag) || !matching_install(&version_dir(tag)) {
        return Err(
            tr("Install the current Valtic game build under Versions to open the menu.").into(),
        );
    }
    let dir = version_dir(tag);
    let client = dir.join(CLIENT);
    let file = fs::File::open(&client).map_err(|e| e.to_string())?;
    if !command::supports_menu(file).map_err(|e| e.to_string())? {
        return Err(tr(
            "This build cannot lock gameplay. Update Valtic under Versions and try again.",
        )
        .into());
    }
    if !check_prepared(tag) {
        let (preparer, source) = prepare_version(
            tag,
            &minecraft_dir(minecraft)?,
            MinecraftFrom::Install,
            true,
            log,
        )?;
        let Preparer::InProcess(options) = preparer else {
            return Err(tr("This version needs a newer Valtic launcher.").into());
        };
        set_prepare_step(PrepareStep::Prepare);
        prepare_in_process(&options, log)?;
        sounds(tag, &source, log);
    }
    need_prepared(tag)?;
    let home = home();
    fs::create_dir_all(home.join("resourcepacks")).map_err(|e| e.to_string())?;
    let mut cmd = command::menu_command(
        &client,
        &resources(tag),
        &dir.join("valtic-panorama"),
        &home,
    );
    strip_launcher_render_env(&mut cmd);
    #[cfg(windows)]
    crate::windows_runtime::mark(&mut cmd, &dir);
    Ok(cmd)
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn only_valtic_game_releases_can_open_the_preview() {
        assert!(release_tag("v1.0.258"));
        for tag in [
            "v1.0.",
            "nightly",
            "launcher@0.2.258",
            "v1.0.1/other",
            "v0.2.55",
            "native-dev",
        ] {
            assert!(!release_tag(tag));
        }
    }
}
