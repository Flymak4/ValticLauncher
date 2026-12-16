//! A signed-out launch only supports the native client's restricted title screen.
use std::{
    io::{self, Read},
    path::Path,
    process::Command,
};

const LOCK: &str = "VALTIC_GUEST_LOCK_SUPPORTED_2026V1";

// A capability check, separate from the release digest checked at installation.
// A build that predates the menu restrictions must never silently open for play.
pub(super) fn supports_menu(mut input: impl Read) -> io::Result<bool> {
    let mut buffer = vec![0; 65536];
    let mut kept = 0;
    loop {
        let n = input.read(&mut buffer[kept..])?;
        if n == 0 {
            return Ok(false);
        }
        let end = kept + n;
        if buffer[..end]
            .windows(LOCK.len())
            .any(|w| w == LOCK.as_bytes())
        {
            return Ok(true);
        }
        kept = end.min(LOCK.len() - 1);
        buffer.copy_within(end - kept..end, 0);
    }
}

// Build from a fixed argument list. No quick play, instance hooks, wrappers,
// user game arguments or saved account environment belong in this process.
pub(super) fn menu_command(
    client: &Path,
    resources: &Path,
    panorama: &Path,
    home: &Path,
) -> Command {
    let mut cmd = Command::new(client);
    cmd.current_dir(home)
        .env("HORIZON_HOME", home)
        .env("VALTIC_PANORAMA_DIR", panorama)
        .env("VALTIC_GUEST_MODE", LOCK)
        .env_remove("HORIZON_SESSION_FILE")
        .env_remove("HORIZON_ACCOUNT_SESSIONS")
        .env_remove("HORIZON_LAUNCHER_EXE")
        .env_remove("HORIZON_PLAYER_NAME")
        .arg("--resources")
        .arg(resources)
        .arg("--game-dir")
        .arg(home);
    cmd
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::ffi::OsStr;
    #[test]
    fn old_or_incomplete_client_is_rejected() {
        assert!(!supports_menu(&b"VALTIC_GUEST_MODE"[..]).unwrap());
        assert!(!supports_menu(&b"VALTIC_GUEST_LOCK_SUPPORTED_2026V"[..]).unwrap());
        assert!(!supports_menu(io::empty()).unwrap());
        let mut bytes = vec![0; 65530];
        bytes.extend_from_slice(b"VALTIC_GUEST_LOCK_SUPPORTED_2026V1");
        assert!(supports_menu(bytes.as_slice()).unwrap());
    }
    #[test]
    fn preview_is_isolated_and_never_asks_for_a_world_or_session() {
        let cmd = menu_command(
            Path::new("valtic-client.exe"),
            Path::new("My Files"),
            Path::new("sky"),
            Path::new("menu preview"),
        );
        assert_eq!(cmd.get_current_dir(), Some(Path::new("menu preview")));
        assert!(cmd
            .get_args()
            .eq(["--resources", "My Files", "--game-dir", "menu preview"]));
        let env: std::collections::HashMap<_, _> = cmd.get_envs().collect();
        assert_eq!(
            env[OsStr::new("VALTIC_GUEST_MODE")],
            Some(OsStr::new("VALTIC_GUEST_LOCK_SUPPORTED_2026V1"))
        );
        assert_eq!(
            env[OsStr::new("HORIZON_HOME")],
            Some(OsStr::new("menu preview"))
        );
        for name in [
            "HORIZON_SESSION_FILE",
            "HORIZON_ACCOUNT_SESSIONS",
            "HORIZON_LAUNCHER_EXE",
            "HORIZON_PLAYER_NAME",
        ] {
            assert_eq!(env[OsStr::new(name)], None);
        }
    }
}
