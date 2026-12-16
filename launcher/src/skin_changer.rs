//! Valtic's Minecraft Java skin library and cape selector.
//! Only verified account-owned capes are offered; skin changes use Minecraft Services.
use super::*;
use gpui::{img, RenderImage};
use std::path::{Path, PathBuf};
use std::sync::Arc;

const SKIN_URL: &str = "https://api.minecraftservices.com/minecraft/profile/skins";
const CAPE_URL: &str = "https://api.minecraftservices.com/minecraft/profile/capes/active";
const PROFILE_URL: &str = "https://api.minecraftservices.com/minecraft/profile";
const MAX_SKIN_BYTES: u64 = 2 * 1024 * 1024;

#[derive(Clone, Debug)]
pub(super) struct Cape {
    id: String,
    name: String,
    active: bool,
}

fn skins_dir() -> PathBuf {
    backend::data_dir().join("saved-skins")
}

fn verify_skin(path: &Path) -> Result<Vec<u8>, String> {
    let size = std::fs::metadata(path).map_err(|e| format!("Cannot read skin: {e}"))?.len();
    if size > MAX_SKIN_BYTES {
        return Err("Skin PNG must be smaller than 2 MB.".into());
    }
    let png = std::fs::read(path).map_err(|e| format!("Cannot open skin: {e}"))?;
    if !png.starts_with(b"\x89PNG\r\n\x1a\n") {
        return Err("Choose a PNG skin, not a renamed image.".into());
    }
    let image = image::load_from_memory(&png)
        .map_err(|_| "The selected skin PNG is invalid.".to_string())?;
    if image.width() != 64 || !matches!(image.height(), 32 | 64) {
        return Err("Minecraft skins must be 64x64 or legacy 64x32 pixels.".into());
    }
    Ok(png)
}

fn save_skin(path: &Path) -> Result<PathBuf, String> {
    verify_skin(path)?;
    let folder = skins_dir();
    std::fs::create_dir_all(&folder).map_err(|e| format!("Cannot create skin library: {e}"))?;
    let stem = path.file_stem().and_then(|s| s.to_str()).unwrap_or("My skin");
    let stem: String = stem.chars()
        .filter(|c| c.is_alphanumeric() || *c == '-' || *c == '_' || *c == ' ')
        .take(38).collect();
    let stem = if stem.trim().is_empty() { "My skin" } else { stem.trim() };
    let mut dest = folder.join(format!("{stem}.png"));
    for n in 2..=999 {
        if !dest.exists() { break; }
        dest = folder.join(format!("{stem} {n}.png"));
    }
    if dest.exists() { return Err("The skin library is full.".into()); }
    std::fs::copy(path, &dest).map_err(|e| format!("Cannot save the skin: {e}"))?;
    Ok(dest)
}

fn saved_skins() -> Vec<PathBuf> {
    let Ok(entries) = std::fs::read_dir(skins_dir()) else { return Vec::new() };
    let mut files: Vec<_> = entries.filter_map(Result::ok)
        .map(|e| e.path())
        .filter(|p| p.is_file() && p.extension()
            .and_then(|e| e.to_str()).is_some_and(|s| s.eq_ignore_ascii_case("png")))
        .take(100).collect();
    files.sort();
    files
}

fn slim_for(path: &Path) -> bool {
    std::fs::read_to_string(path.with_extension("model"))
        .is_ok_and(|s| s.trim() == "slim")
}

fn upload_skin(path: &Path, slim: bool) -> Result<(), String> {
    let png = verify_skin(path)?;
    let player = account::java_player()?;
    let boundary = format!("valtic-skin-{}", std::process::id());
    let variant = if slim { "slim" } else { "classic" };
    let mut body = format!(
        "--{boundary}\r\nContent-Disposition: form-data; name=\"variant\"\r\n\r\n{variant}\r\n"
    ).into_bytes();
    body.extend_from_slice(format!(
        "--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"skin.png\"\r\nContent-Type: image/png\r\n\r\n"
    ).as_bytes());
    body.extend_from_slice(&png);
    body.extend_from_slice(format!("\r\n--{boundary}--\r\n").as_bytes());
    match ureq::post(SKIN_URL)
        .set("Authorization", &format!("Bearer {}", player.token))
        .set("Content-Type", &format!("multipart/form-data; boundary={boundary}"))
        .send_bytes(&body)
    {
        Ok(response) if (200..300).contains(&response.status()) => Ok(()),
        Ok(response) => Err(format!("Minecraft rejected this skin (HTTP {}).", response.status())),
        Err(ureq::Error::Status(401 | 403, _)) =>
            Err("Minecraft account authorization failed. Sign in again.".into()),
        Err(ureq::Error::Status(status, _)) =>
            Err(format!("Minecraft rejected the skin (HTTP {status}).")),
        Err(ureq::Error::Transport(e)) =>
            Err(format!("Cannot reach Minecraft Services: {e}")),
    }
}

/// Changing the active skin's arm model must update Minecraft too, not just the preview.
fn set_current_model(url: &str, slim: bool) -> Result<(), String> {
    if !url.starts_with("https://textures.minecraft.net/")
        && !url.starts_with("http://textures.minecraft.net/") {
        return Err("The current skin does not have a valid Minecraft texture URL.".into());
    }
    let player = account::java_player()?;
    let variant = if slim { "slim" } else { "classic" };
    ureq::post(SKIN_URL)
        .set("Authorization", &format!("Bearer {}", player.token))
        .set("Content-Type", "application/json")
        .send_json(serde_json::json!({"url":url,"variant":variant}))
        .map_err(|e| format!("Could not change the skin model: {e}"))?;
    Ok(())
}

fn load_capes() -> Result<Vec<Cape>, String> {
    let player = account::java_player()?;
    let response = ureq::get(PROFILE_URL)
        .set("Authorization", &format!("Bearer {}", player.token))
        .call().map_err(|e| format!("Could not load Minecraft capes: {e}"))?;
    let profile: serde_json::Value = response.into_json()
        .map_err(|e| format!("Could not read the Minecraft cape list: {e}"))?;
    let capes = profile.get("capes").and_then(|v| v.as_array())
        .ok_or("Minecraft did not return a list of capes.")?;
    Ok(capes.iter().filter_map(|v| {
        Some(Cape {
            id: v.get("id")?.as_str()?.to_owned(),
            name: v.get("alias").and_then(|s| s.as_str())
                .unwrap_or("Minecraft cape").replace('_', " "),
            active: v.get("state").and_then(|s| s.as_str()) == Some("ACTIVE"),
        })
    }).collect())
}

fn equip_cape(cape: Option<&str>) -> Result<(), String> {
    let player = account::java_player()?;
    let auth = format!("Bearer {}", player.token);
    let result = match cape {
        Some(id) => ureq::put(CAPE_URL)
            .set("Authorization", &auth)
            .set("Content-Type", "application/json")
            .send_json(serde_json::json!({"capeId": id})),
        None => ureq::delete(CAPE_URL).set("Authorization", &auth).call(),
    };
    result.map_err(|e| format!("Minecraft could not update the cape: {e}"))?;
    Ok(())
}

/// A pixel-sharp skin face for cards. Draws the outer hat layer when it has pixels.
fn skin_face(path: &Path) -> Option<Arc<RenderImage>> {
    let bytes = verify_skin(path).ok()?;
    let picture = image::load_from_memory(&bytes).ok()?.to_rgba8();
    let pixels: Vec<[u8; 4]> = (0..8).flat_map(|y| (0..8).map(move |x| (x, y)))
        .map(|(x, y)| {
            let mut color = picture.get_pixel(8 + x, 8 + y).0;
            if picture.height() == 64 {
                let hat = picture.get_pixel(40 + x, 8 + y).0;
                if hat[3] > 0 { color = hat; }
            }
            color
        }).collect();
    Some(art::bake(&pixels, 8, 8, 12., 1.))
}


/* Native, compact glass surfaces shared by the skins library. */
fn skin_surface() -> Div {
    div()
        .rounded(px(22.))
        .border_1()
        .border_color(gpui::rgb(0x49384f))
        .bg(gpui::linear_gradient(
            145.,
            gpui::linear_color_stop(gpui::rgb(0x282133), 0.),
            gpui::linear_color_stop(gpui::rgb(0x191925), 1.),
        ))
}

/// Small falling cherry petals. GPUI animates the visual elements without polling Minecraft.
fn skin_petal(id: &'static str, x: f32, y: f32, distance: f32) -> gpui::AnyElement {
    let petal = div()
        .absolute()
        .left(px(x))
        .top(px(y))
        .w(px(9.))
        .h(px(14.))
        .rounded(px(8.))
        .bg(gpui::rgb(0xffa5ce))
        .opacity(0.62);
    if crate::sky::motion() == crate::sky::Motion::Still {
        petal.into_any_element()
    } else {
        petal.with_animation(
            id,
            gpui::Animation::new(std::time::Duration::from_secs(7))
                .repeat()
                .with_easing(gpui::ease_in_out),
            move |d, p| d.top(px(y + distance * p))
                .left(px(x - 22. * p))
                .opacity(0.60 - 0.42 * p),
        ).into_any_element()
    }
}

/// Local preview only. The viewer clock pauses while the window is inactive.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub(super) enum SkinMotion {
    Idle, Walk, Run, Wave, Dance, Jump, Cheer, Stretch, Still,
}

impl SkinMotion {
    fn period(self) -> f32 {
        use SkinMotion::*;
        match self {
            Idle => 240.,
            Walk => 22.,
            Run => 14.,
            Wave => 72.,
            Dance => 64.,
            Jump => 36.,
            Cheer => 48.,
            Stretch => 112.,
            Still => 0.,
        }
    }
}

struct SkinLoop(SkinMotion, bool);

impl horizon_cosmetics::viewer::BodyMotion for SkinLoop {
    fn smooth_preview(&self) -> bool { true }

    // Loop inside the pose function so the renderer never inserts a neutral frame.
    fn length(&self) -> f32 { f32::INFINITY }

    fn pose(&self, ticks: f32, set: &mut dyn FnMut(&str, horizon_cosmetics::Pose)) {
        use SkinMotion::*;
        let cycle = self.0.period();
        if cycle == 0. { return; }
        // Every oscillator completes a whole number of turns per loop.
        let p = ticks.rem_euclid(cycle) * std::f32::consts::TAU / cycle;
        let s = p.sin();
        let c = p.cos();
        let lift = 0.5 - 0.5 * c;
        let shoulder = if self.1 { 2.5 } else { 2. };
        let mut x = 0.;
        let mut y = 0.;
        let mut pitch = 0.04 * c;
        let mut look = 0.06 * s;
        let mut tilt = 0.;
        let mut step = 0.;
        let mut stance = 0.;
        let mut swing = 0.;
        let mut spread = 0.08 + 0.025 * c;
        let mut wave = 0.;
        match self.0 {
            Idle => {
                let breath = (3. * p).sin();
                y = -0.10 * breath;
                x = 0.25 * s;
                look = 0.29 * s + 0.12 * (2. * p).sin();
                pitch = 0.055 * (3. * p).cos() + 0.07 * (5. * p).sin();
                tilt = 0.06 * (2. * p).sin();
                spread += 0.035 * breath;
                swing = 0.065 * (2. * p).cos();
            }
            Walk | Run => {
                let stride = if self.0 == Run { 1.02 } else { 0.60 };
                step = stride * s;
                swing = 0.86 * step;
                y = -stride * c * c * 1.25;
                x = 0.24 * c;
                pitch = 0.045 * (2. * p).sin();
            }
            Wave => {
                // Ease into a long high hold, then ease back down.
                let raised = 1. - (1. - lift).powi(5);
                wave = raised * (2.37 + 0.30 * (5. * p).sin());
                tilt = -0.12 * raised;
                x = 0.38 * raised;
            }
            Dance => {
                let beat = (2. * p).sin();
                x = 1.15 * beat;
                y = -0.65 * beat * beat;
                tilt = -0.19 * beat;
                look = 0.32 * s;
                swing = 0.73 * (2. * p).cos();
                spread = 0.75 + 0.48 * s;
                step = 0.42 * beat;
                stance = 0.15;
            }
            Jump => {
                let air = lift.powi(3);
                y = -3.2 * air;
                spread += 1.35 * air;
                step = 0.52 * air;
                pitch = -0.16 * air;
            }
            Cheer => {
                let pump = (3. * p).cos();
                y = -0.55 * lift * (1. - pump);
                spread += lift * (2.38 - 0.42 * pump);
                stance = 0.22 * lift;
                pitch = -0.21 * lift;
            }
            Stretch => {
                spread += 2.72 * lift;
                x = 0.7 * s * lift;
                tilt = 0.22 * s * lift;
                pitch = -0.24 * lift;
                stance = 0.13 * lift;
            }
            Still => return,
        }
        set("head", [x, y, 0., pitch, look, tilt, 1., 1., 1.]);
        set("body", [x, y, 0., 0., 0., 0., 1., 1., 1.]);
        set("right_arm", [x - 5., shoulder + y, 0., -swing - 0.1 * wave, 0., spread + wave, 1., 1., 1.]);
        set("left_arm", [x + 5., shoulder + y, 0., swing, 0., -spread, 1., 1., 1.]);
        set("right_leg", [x - 1.9, 12. + y, 0., step, 0., stance, 1., 1., 1.]);
        set("left_leg", [x + 1.9, 12. + y, 0., -step, 0., -stance, 1., 1., 1.]);
    }
}

impl Launcher {
    /// Always show a player: saved PNGs work offline, and a plain fallback works before login.
    fn skin_preview_dress(&mut self, cx: &mut Context<Self>)
        -> Option<gpui::Entity<wardrobe_page::viewer::Viewer>>
    {
        let account = self.accounts.selected().cloned();
        let id = self.skin_editing.clone().unwrap_or_else(|| {
            if account.is_some() {
                "current".to_owned()
            } else {
                saved_skins().into_iter().next()
                    .map(|p| p.to_string_lossy().into_owned())
                    .unwrap_or_else(|| "default".to_owned())
            }
        });
        let slim = if self.skin_editing.is_some() {
            self.skin_slim
        } else if id == "current" {
            account.as_ref().and_then(|a| a.skin.as_ref())
                .is_some_and(|(_, m)| m.eq_ignore_ascii_case("slim"))
        } else {
            slim_for(Path::new(&id))
        };
        let mode = if crate::sky::motion() == crate::sky::Motion::Still {
            SkinMotion::Still
        } else { self.skin_motion };
        let key = (if id == "current" {
            account.as_ref()
                .map(|a| format!("current:{}:{:?}", a.uuid, a.skin))
                .unwrap_or_else(|| "default".to_owned())
        } else { id.clone() }, slim, mode);
        let preview = self.skin_preview
            .get_or_insert_with(|| cx.new(|_| wardrobe_page::viewer::Viewer::sized(260., 360.)))
            .clone();
        if self.skin_preview_for.as_ref() != Some(&key) {
            let texture = if id == "current" {
                account.as_ref().and_then(|a| {
                    wardrobe_page::skin(a, &self.game_resources()).map(|(skin, _)| skin)
                })
            } else {
                std::fs::read(&id).ok()
                    .and_then(|png| wardrobe_page::skin_texture(&png))
            }.unwrap_or_else(wardrobe_page::plain_skin);
            let outfit = wardrobe_page::viewer::Outfit {
                skin: texture,
                slim,
                items: Vec::new(),
            };
            self.skin_preview_for = Some(key);
            let motion = mode != SkinMotion::Still;
            let to = preview.clone();
            cx.defer(move |cx| {
                to.update(cx, |viewer, cx| {
                    viewer.dress(outfit, motion, cx);
                    if motion {
                        viewer.play_again(Some(Arc::new(SkinLoop(mode, slim))), cx);
                    } else {
                        viewer.stop_preview(cx);
                    }
                });
            });
        }
        Some(preview)
    }

    fn skin_preview_drag(cx: &mut Context<Self>) -> impl Fn(bool, &mut App) + Clone + 'static {
        let page = cx.entity().downgrade();
        move |dragging, cx: &mut App| {
            let _ = page.update(cx, |this, cx| {
                if this.skin_preview_dragging != dragging {
                    this.skin_preview_dragging = dragging;
                    cx.notify();
                }
            });
        }
    }

    pub(super) fn choose_minecraft_skin(&mut self, cx: &mut Context<Self>) {
        if self.skin_uploading { return; }
        let paths = cx.prompt_for_paths(PathPromptOptions {
            files: true, directories: false, multiple: false,
            prompt: Some("Add Minecraft skin PNG to Valtic".into()),
        });
        cx.spawn(async move |this, cx| {
            let Ok(Ok(Some(paths))) = paths.await else { return; };
            let Some(path) = paths.into_iter().next() else { return; };
            let _ = this.update(cx, |this, cx| {
                this.skin_uploading = true;
                this.skin_status = Some("Adding skin to your library…".into());
                cx.notify();
            });
            let result = cx.background_executor().spawn(async move { save_skin(&path) }).await;
            let _ = this.update(cx, |this, cx| {
                this.skin_uploading = false;
                match result {
                    Ok(path) => {
                        this.skin_editing = Some(path.to_string_lossy().into_owned());
                        this.skin_slim = false;
                        this.skin_preview_for = None;
                        this.skin_status = Some("Skin saved. Choose Wide or Slim, then Apply.".into());
                    }
                    Err(e) => this.skin_status = Some(e),
                }
                cx.notify();
            });
        }).detach();
    }

    fn skin_open_editor(&mut self, id: String, cx: &mut Context<Self>) {
        self.skin_slim = if id == "current" {
            self.accounts.selected().and_then(|a| a.skin.as_ref())
                .is_some_and(|(_, model)| model.eq_ignore_ascii_case("slim"))
        } else {
            slim_for(Path::new(&id))
        };
        self.skin_editing = Some(id);
        self.skin_status = None;
        cx.notify();
    }

    fn skin_apply(&mut self, cx: &mut Context<Self>) {
        if self.skin_uploading { return; }
        let Some(id) = self.skin_editing.clone() else { return; };
        let current = self.accounts.selected().and_then(|a| a.skin.as_ref())
            .map(|(url, _)| url.clone());
        let slim = self.skin_slim;
        self.skin_uploading = true;
        self.skin_status = Some("Applying your skin to Minecraft…".into());
        cx.notify();
        cx.spawn(async move |this, cx| {
            let result = cx.background_executor().spawn(async move {
                if id == "current" {
                    let url = current.ok_or("No custom skin is currently equipped. Add a PNG instead.")?;
                    set_current_model(&url, slim)
                } else {
                    let path = Path::new(&id);
                    upload_skin(path, slim)?;
                    let _ = std::fs::write(path.with_extension("model"), if slim { "slim" } else { "wide" });
                    Ok(())
                }
            }).await;
            let _ = this.update(cx, |this, cx| {
                this.skin_uploading = false;
                match result {
                    Ok(()) => {
                        this.skin_status = Some("Skin applied! Rejoin Minecraft to see it.".into());
                        this.skin_preview_for = None;
                        this.load_auth_statuses(true);
                    }
                    Err(e) => this.skin_status = Some(e),
                }
                cx.notify();
            });
        }).detach();
    }

    fn skin_refresh_capes(&mut self, cx: &mut Context<Self>) {
        if self.skin_cape_busy { return; }
        let Some(uuid) = self.accounts.selected().map(|a| a.uuid.clone()) else { return; };
        self.skin_cape_busy = true;
        cx.spawn(async move |this, cx| {
            let capes = cx.background_executor().spawn(async move { load_capes() }).await;
            let _ = this.update(cx, |this, cx| {
                if this.accounts.selected().is_some_and(|a| a.uuid == uuid) {
                    this.skin_cape_busy = false;
                    this.skin_capes_loaded = true;
                    match capes {
                        Ok(capes) => this.skin_capes = capes,
                        Err(e) => this.skin_status = Some(e),
                    }
                    cx.notify();
                }
            });
        }).detach();
    }

    fn skin_equip_cape(&mut self, id: Option<String>, cx: &mut Context<Self>) {
        if self.skin_cape_busy { return; }
        let Some(uuid) = self.accounts.selected().map(|a| a.uuid.clone()) else { return; };
        self.skin_cape_busy = true;
        self.skin_status = Some("Updating your Minecraft cape…".into());
        cx.notify();
        cx.spawn(async move |this, cx| {
            let result = cx.background_executor().spawn(async move {
                equip_cape(id.as_deref())?;
                load_capes()
            }).await;
            let _ = this.update(cx, |this, cx| {
                if this.accounts.selected().is_some_and(|a| a.uuid == uuid) {
                    this.skin_cape_busy = false;
                    match result {
                        Ok(capes) => {
                            this.skin_capes = capes;
                            this.skin_status = Some("Cape updated! Rejoin Minecraft to see it.".into());
                            this.load_auth_statuses(true);
                        }
                        Err(e) => this.skin_status = Some(e),
                    }
                    cx.notify();
                }
            });
        }).detach();
    }

    fn skin_card(&self, id: String, name: String, image: Option<Arc<RenderImage>>, cx: &mut Context<Self>) -> Stateful<Div> {
        let t = self.theme;
        let editing = self.skin_editing.as_deref() == Some(id.as_str());
        let current = id == "current";
        let face = match image {
            Some(face) => img(face).size(px(72.)).into_any_element(),
            None => self.profile_heads.draw(
                self.accounts.selected().map(|a| a.uuid.as_str()), 72., self.scale, &t
            ).into_any_element(),
        };
        let caption = if editing { "Selected" } else if current { "Profile" } else { "Local PNG" };
        div()
            .id(SharedString::from(format!("skin-card-{id}")))
            .flex().flex_col().items_center().justify_between()
            .gap(px(5.)).w(px(144.)).h(px(166.)).p(px(9.))
            .rounded(px(15.)).border_1()
            .bg(gpui::rgb(if editing { 0x403046 } else { 0x251f30 }))
            .border_color(gpui::rgb(if editing { 0xffa4c9 } else { 0x49394f }))
            .hover(|s| s.bg(gpui::rgb(0x443049)).border_color(t.accent))
            .cursor_pointer()
            .child(div().w_full().h(px(98.)).rounded(px(10.))
                .flex().items_center().justify_center()
                .bg(gpui::linear_gradient(155.,
                    gpui::linear_color_stop(gpui::rgb(if editing { 0x89567a } else { 0x51405e }), 0.),
                    gpui::linear_color_stop(gpui::rgb(0x29273e), 1.)))
                .child(face))
            .child(shell::text(theme::night::UI, t.ink).max_w(px(122.)).truncate().child(name))
            .child(shell::text(theme::MICRO, if editing { t.accent } else { t.ink_soft })
                .child(tr(caption).to_string()))
            .on_click(cx.listener(move |this, _: &ClickEvent, _, cx| {
                this.skin_open_editor(id.clone(), cx);
            }))
    }

    fn skin_controls(&self, cx: &mut Context<Self>) -> Div {
        use SkinMotion::*;
        let t = self.theme;
        let reduced = crate::sky::motion() == crate::sky::Motion::Still;
        let mut row = div().flex().flex_wrap().gap(px(6.));
        for (mode, label) in [(Idle, "Idle"), (Walk, "Walk"), (Run, "Run"),
                              (Wave, "Wave"), (Dance, "Dance"), (Jump, "Jump"),
                              (Cheer, "Cheer"), (Stretch, "Stretch"), (Still, "Still")] {
            let active = if reduced { mode == Still } else { mode == self.skin_motion };
            let choice = button(SharedString::from(format!("skin-motion-{label}")), label,
                if active { Kind::Primary } else { Kind::Secondary }, &t);
            row = row.child(if reduced {
                disabled(choice)
            } else {
                choice.on_click(cx.listener(move |this, _: &ClickEvent, _, cx| {
                    this.skin_motion = mode;
                    cx.notify();
                }))
            });
        }
        let reset = button("skin-camera-home", "Reset view", Kind::Ghost, &t)
            .on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                if let Some(view) = &this.skin_preview {
                    view.update(cx, |v, cx| v.reset(cx));
                }
            }));
        div().flex().flex_col().gap(px(8.))
            .child(div().flex().items_center().justify_between()
                .child(shell::text(theme::night::UI, t.ink)
                    .child(tr(if reduced { "Reduced motion" } else { "Animation" }).to_string()))
                .child(reset))
            .child(row)
    }

    pub(super) fn skins_page(&mut self, cx: &mut Context<Self>) -> Div {
        let t = self.theme;
        let selected = self.accounts.selected().cloned();
        let owner = selected.as_ref().map(|a| a.uuid.clone());
        if self.skin_capes_owner != owner {
            self.skin_capes_owner = owner;
            self.skin_capes_loaded = false;
            self.skin_cape_busy = false;
            self.skin_capes.clear();
            self.skin_preview_for = None;
        }
        if selected.is_some() && !self.skin_capes_loaded && !self.skin_cape_busy {
            self.skin_refresh_capes(cx);
        }
        let saved = saved_skins();
        let player = selected.as_ref().map(|a| a.name.clone())
            .unwrap_or_else(|| "Preview skins offline".to_owned());
        let viewer = self.skin_preview_dress(cx);
        let dragging = self.skin_preview_dragging;

        let header = div().flex().flex_wrap().items_center().justify_between().gap(px(12.))
            .child(div().flex().items_center().gap(px(13.))
                .child(gpui::svg().path("valtic/cherry-emblem.svg").size(px(44.)))
                .child(shell::text(theme::night::TITLE, t.ink)
                    .text_size(px(27.)).child(tr("Skin studio").to_string())))
            .child(button("skin-pick-upload", "Import PNG", Kind::Primary, &t)
                .on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                    this.choose_minecraft_skin(cx);
                })));

        let left = skin_surface()
            .w(px(330.)).flex_none()
            .flex().flex_col().gap(px(10.)).p(px(20.))
            .child(div().flex().items_center().justify_between()
                .child(shell::text(theme::night::TITLE, t.ink).truncate().max_w(px(206.)).child(player))
                .child(shell::text(theme::MICRO, gpui::rgb(0xffbad7).into())
                    .child(tr("Preview").to_string())))
            .child(div().relative().overflow_hidden()
                .w_full().h(px(393.)).rounded(px(19.))
                .border_1().border_color(gpui::rgb(0x694260))
                .bg(gpui::linear_gradient(
                    180.,
                    gpui::linear_color_stop(gpui::rgb(0x584365), 0.),
                    gpui::linear_color_stop(gpui::rgb(0x171929), 1.),
                ))
                .child(gpui::svg().path("valtic/cherry-scene.svg")
                    .absolute().left(px(-205.)).bottom_0()
                    .w(px(700.)).h(px(325.)).opacity(0.26))
                .child(div().absolute().left(px(49.)).top(px(62.))
                    .size(px(190.)).rounded_full().bg(gpui::rgb(0xffc7d9)).opacity(0.10))
                .child(div().absolute().left(px(63.)).top(px(76.))
                    .size(px(162.)).rounded_full().border_1()
                    .border_color(gpui::rgb(0xffd0e7)).opacity(0.26))
                .child(div().absolute().bottom(px(26.)).left(px(45.))
                    .w(px(198.)).h(px(28.)).rounded_full()
                    .bg(gpui::rgb(0x161224)).border_1().border_color(gpui::rgb(0xb678a3)))
                .child(div().absolute().bottom(px(37.)).left(px(57.))
                    .w(px(174.)).h(px(18.)).rounded_full().bg(gpui::rgb(0x815773)))
                .child(skin_petal("skin-preview-petal-a", 34., 40., 310.))
                .child(skin_petal("skin-preview-petal-b", 242., 3., 345.))

                .child(div().absolute().top(px(17.)).left(px(14.))
                    .children(viewer.map(|preview| {
                        wardrobe_page::viewer::frame(
                            preview, (260., 360.), dragging, Self::skin_preview_drag(cx)
                        )
                    }))))
            .child(shell::text(theme::MICRO, t.ink_soft)
                .child("Drag to rotate  ·  Scroll to zoom"))
            .child(self.skin_controls(cx));

        let mut cards = div().flex().flex_wrap().gap(px(13.));
        if selected.is_some() {
            cards = cards.child(self.skin_card("current".into(), tr("Current skin").to_string(), None, cx));
        }
        if selected.is_none() && saved.is_empty() {
            cards = cards.child(shell::text(theme::night::UI, t.ink_soft)
                .child(tr("Import a skin PNG to preview it offline.").to_string()));
        }
        for path in &saved {
            let name = path.file_stem().and_then(|s| s.to_str())
                .unwrap_or("Custom skin").to_owned();
            let id = path.to_string_lossy().into_owned();
            cards = cards.child(self.skin_card(id, name, skin_face(path), cx));
        }

        let mut right = div().flex().flex_col().gap(px(14.)).flex_1().min_w(px(350.));
        let library = skin_surface().flex().flex_col().gap(px(18.)).p(px(21.))
                .child(div().flex().items_center().justify_between()
                    .child(div().flex().flex_col().gap(px(5.))
                        .child(shell::text(theme::night::TITLE, t.ink)
                            .child(tr("Skin library").to_string()))
                        .child(shell::text(theme::MICRO, t.ink_soft)
                            .child(tr("Click a skin to preview it.").to_string())))
                    .child(div().px(px(11.)).py(px(6.)).rounded_full()
                        .bg(gpui::rgb(0x50334c))
                        .child(shell::text(theme::MICRO, t.ink)
                            .child(format!("{} saved", saved.len())))))
                .child(cards);

        if let Some(ref editing) = self.skin_editing {
            let name = if editing == "current" {
                "Current skin".to_owned()
            } else {
                Path::new(editing).file_stem().and_then(|s| s.to_str())
                    .unwrap_or("Custom skin").to_owned()
            };
            let wide = button("skin-wide", "Wide (Steve)",
                if self.skin_slim { Kind::Ghost } else { Kind::Primary }, &t)
                .on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                    this.skin_slim = false; cx.notify();
                }));
            let slim = button("skin-slim", "Slim (Alex)",
                if self.skin_slim { Kind::Primary } else { Kind::Ghost }, &t)
                .on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                    this.skin_slim = true; cx.notify();
                }));
            let apply = button("skin-apply",
                if self.skin_uploading { "Applying…" } else if selected.is_none() {
                    "Sign in to apply"
                } else { "✓ Apply Skin" },
                Kind::Primary, &t);
            let apply = if self.skin_uploading || selected.is_none() {
                disabled(apply)
            } else {
                apply.on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                    this.skin_apply(cx);
                }))
            };
            right = right.child(skin_surface()
                .flex().flex_col().gap(px(13.)).p(px(21.))
                .child(div().flex().items_center().gap(px(10.))
                    .child(shell::text(theme::night::TITLE, t.ink)
                        .max_w(px(275.)).truncate().child(name)))
                .child(shell::text(theme::MICRO, t.ink_soft)
                    .child("Preview both arm styles, then apply to your Java profile."))
                .child(div().flex().flex_wrap().items_center().gap(px(10.))
                    .child(shell::text(theme::night::UI, t.ink).child("Arm Style"))
                    .child(wide).child(slim).child(apply)));
        }

        right = right.child(library);
        let mut capes = div().flex().flex_wrap().gap(px(12.));
        let none_equipped = !self.skin_capes.iter().any(|c| c.active);
        let no_cape = button("cape-none",
            if none_equipped { "✓ No cape" } else { "No cape" },
            if none_equipped { Kind::Primary } else { Kind::Secondary }, &t);
        capes = capes.child(if self.skin_cape_busy || selected.is_none() {
            disabled(no_cape)
        } else {
            no_cape.on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                this.skin_equip_cape(None, cx);
            }))
        });
        for cape in self.skin_capes.clone() {
            let id = cape.id.clone();
            let label = if cape.active {
                format!("✓ {}", cape.name)
            } else { cape.name };
            let btn = button(SharedString::from(format!("cape-{}", cape.id)),
                label, if cape.active { Kind::Primary } else { Kind::Secondary }, &t);
            capes = capes.child(if self.skin_cape_busy {
                disabled(btn)
            } else {
                btn.on_click(cx.listener(move |this, _: &ClickEvent, _, cx| {
                    this.skin_equip_cape(Some(id.clone()), cx);
                }))
            });
        }
        let refresh = button("cape-refresh",
            if self.skin_cape_busy { "Syncing…" } else { "↻ Sync Capes" },
            Kind::Ghost, &t);
        let refresh = if self.skin_cape_busy || selected.is_none() {
            disabled(refresh)
        } else {
            refresh.on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                this.skin_refresh_capes(cx);
            }))
        };
        right = right.child(skin_surface().flex().flex_col().gap(px(13.)).p(px(21.))
            .child(div().flex().items_center().justify_between()
                .child(shell::text(theme::night::TITLE, t.ink)
                    .child("Minecraft capes"))
                .child(shell::text(theme::MICRO, t.ink_soft)
                    .child(format!("{} owned", self.skin_capes.len()))))

            .child(if selected.is_none() {
                shell::text(theme::night::UI, t.ink_soft)
                    .child("Sign in to sync and equip your capes.")
                    .into_any_element()
            } else if self.skin_cape_busy {
                shell::text(theme::night::UI, t.ink_soft)
                    .child("Checking your Minecraft capes…")
                    .into_any_element()
            } else if self.skin_capes.is_empty() {
                shell::text(theme::night::UI, t.ink_soft)
                    .child("No official capes found for this account.")
                    .into_any_element()
            } else { div().into_any_element() })
            .child(capes)
            .child(refresh));
        if let Some(status) = self.skin_status.clone() {
            right = right.child(skin_surface().p(px(13.))
                .child(shell::text(theme::night::UI, t.ink_soft).child(status)));
        }

        div().flex().flex_col().gap(px(18.)).pt(px(13.))
            .child(header)
            .child(div().flex().flex_wrap().items_start()
                .gap(px(20.)).child(left).child(right))
    }
}

#[cfg(test)]
mod studio_tests {
    use super::{SkinLoop, SkinMotion::*};
    use horizon_cosmetics::viewer::BodyMotion;

    #[test]
    fn smooth_preview_keeps_game_time_and_still_has_no_pose() {
        use horizon_cosmetics::viewer::{Stage, MOVE_FRAME};
        use std::{sync::Arc, time::Instant};

        let mut stage = Stage::default();
        let now = Instant::now();
        stage.play(Arc::new(SkinLoop(Run, false)), now);
        assert_eq!(stage.frame(now, 1., true).wake, Some(MOVE_FRAME));
        let next = stage.frame(now + MOVE_FRAME, 1., true).shot.unwrap();
        assert!((next.ticks - MOVE_FRAME.as_secs_f32() * 20.).abs() < 0.001);
        SkinLoop(Still, false).pose(1., &mut |_, _| panic!("unexpected motion"));
    }

    #[test]
    fn poses_loop_and_keep_both_arm_models_aligned() {
        for slim in [false, true] {
            for mode in [Idle, Walk, Run, Wave, Dance, Jump, Cheer, Stretch] {
                let cycle = mode.period();
                let sample = |tick| {
                    let mut bones = std::collections::BTreeMap::new();
                    SkinLoop(mode, slim).pose(tick, &mut |name, pose| {
                        bones.insert(name.to_owned(), pose);
                    });
                    bones
                };
                assert_eq!(sample(0.), sample(cycle));
                // Compare incoming and outgoing motion, not just identical endpoints.
                let before = sample(cycle - 0.01);
                let after = sample(0.01);
                for (bone, at) in sample(0.) {
                    for i in 0..at.len() {
                        let delta = before[&bone][i] + after[&bone][i] - 2. * at[i];
                        assert!(delta.abs() < 0.001, "{mode:?} {bone} axis {i}");
                    }
                }
                let pose = sample(cycle / 4.);
                assert_eq!(pose.len(), 6);
                assert!(pose.values().flatten().all(|n| n.is_finite()));
                assert_eq!(pose["right_arm"][1], pose["left_arm"][1]);
                if matches!(mode, Walk | Run) {
                    assert!(pose["right_arm"][3] * pose["right_leg"][3] < 0.);
                    assert_eq!(pose["left_leg"][3], -pose["right_leg"][3]);
                }
            }
        }
    }
}
