//! Embeds Horizon's icon (`packaging/icons/horizon.ico`) in the Windows executables, as icon
//! resource 1: Explorer and the task bar show it, and the window takes it as its icon.
fn main() {
    bundle_exporters();
    if std::env::var("CARGO_CFG_TARGET_OS").as_deref() == Ok("windows")
        && std::env::var("CARGO_CFG_TARGET_ENV").as_deref() == Ok("msvc")
    {
        // Resolve imports before main from System32, never a nearby injector DLL (#13108).
        println!("cargo:rustc-link-arg-bins=/DEPENDENTLOADFLAG:0x800");
    }
    let dir = std::env::var("CARGO_MANIFEST_DIR").unwrap_or_default();
    let ico = format!("{dir}/../packaging/icons/valtic.ico");
    println!("cargo:rerun-if-changed={ico}");
    #[cfg(windows)]
    if std::env::var("CARGO_CFG_TARGET_OS").as_deref() == Ok("windows") {
        let mut resource = winresource::WindowsResource::new();
        resource.set_icon(&ico);
        if let Err(e) = resource.compile() {
            panic!("embedding {ico}: {e}");
        }
    }
}

// Valtic's Windows archives have the client and the lock file but no external
// preparer. The in-process preparer needs the project's own Java exporters
// to read the player's local installation. Never include a jar or game asset.
fn bundle_exporters() {
    use std::{env, fs, path::PathBuf};
    let output = PathBuf::from(env::var_os("OUT_DIR").unwrap()).join("valtic_exporters.rs");
    let mut list = String::from("&[\n");
    println!("cargo:rerun-if-env-changed=VALTIC_GAME_REPO");
    if env::var_os("VALTIC_GAME_REPO").is_some() {
        let dir = PathBuf::from(env::var_os("CARGO_MANIFEST_DIR").unwrap())
            .join("../mods/horizon/src/test/java/dev/horizonlab/parity");
        println!("cargo:rerun-if-changed={}", dir.display());
        let mut files: Vec<_> = fs::read_dir(dir)
            .expect("Valtic preparation sources")
            .map(|entry| entry.unwrap().path())
            .filter(|p| p.extension().is_some_and(|ext| ext == "java"))
            .collect();
        files.sort();
        assert!(files.iter().any(|p| p.ends_with("PrepareWorker.java")));
        for path in files {
            let name = path.file_name().unwrap().to_str().unwrap();
            list.push_str(&format!("({name:?}, include_bytes!({path:?}) as &[u8]),\n"));
        }
    }
    list.push(']');
    fs::write(output, list).unwrap();
}
