//! Signed-out Home action for the native title screen. All normal Play and
//! Join actions still use the owner gate, including Java and Valtic SMP.
use super::*;
use backend::menu;

impl Launcher {
    pub(super) fn offers_menu(&self) -> bool {
        menu::supported() && self.owner == Some(false)
    }

    fn menu_tag(&self) -> Option<&String> {
        self.installed.iter().find(|t| menu::release_tag(t))
    }

    fn menu_busy(&self) -> bool {
        self.starting_client.is_some() || self.preparing || self.installing.is_some()
    }

    pub(super) fn menu_controls(&self, cx: &mut Context<Self>) -> Div {
        let t = self.theme;
        let label = if self.client.is_some() {
            "Stop"
        } else if self.installing.is_some() {
            "Installing Valtic…"
        } else if self.menu_busy() {
            "Preparing menu…"
        } else if self.menu_tag().is_none() {
            "Install & open menu"
        } else {
            "Launch menu"
        };
        let open = button("launch-menu", label, Kind::Primary, &t)
            .w_full()
            .h(px(52.))
            .text_size(px(17.));
        let open = if self.client.is_none() && self.menu_busy() {
            disabled(open)
        } else {
            open.on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                if let Some(client) = &this.client {
                    client.kill();
                } else {
                    this.open_menu();
                }
                cx.notify();
            }))
        };
        div()
            .flex()
            .flex_col()
            .gap(px(8.))
            .child(open)
            .child(
                text(theme::CAPTION)
                    .text_color(t.muted)
                    .text_center()
                    .child(trf(
                        "Valtic {version} · Settings and resource packs",
                        &[("version", horizon_platform::version::VANILLA_VERSION)],
                    )),
            )
            .child(
                button("menu-sign-in", "Sign in to play", Kind::Secondary, &t)
                    .w_full()
                    .on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                        this.sign_in_to_play();
                        cx.notify();
                    })),
            )
    }

    pub(super) fn open_menu(&mut self) {
        if !self.offers_menu() || self.client.is_some() || self.menu_busy() {
            return;
        }
        self.picker.open = false;
        self.home_menu = glass_home::HomeMenu::None;
        self.quick_play = None;
        self.joining = None;
        self.starting_pack = None;
        self.play_when_prepared = None;
        self.prepare_error = None;
        self.client_error = None;
        self.crash = None;
        let Some(tag) = self.menu_tag().cloned() else {
            // Use the ordinary hash-verified game installer, never a guest executable.
            let release = match &self.releases {
                Load::Ready(list) => list
                    .iter()
                    .find(|r| {
                        menu::release_tag(&r.tag)
                            && r.asset.is_some()
                            && !r.prerelease
                            && !self.removing.contains(&r.tag)
                    })
                    .cloned(),
                _ => None,
            };
            if let Some(release) = release {
                self.menu_install = Some(release.tag.clone());
                self.install(&release);
            } else {
                self.prepare_error = Some(match &self.releases {
                    Load::Failed(reason) => reason.clone(),
                    Load::Loading => {
                        tr("Checking for Valtic builds. Try again in a moment.").into()
                    }
                    _ => tr("No compatible Valtic game build is available. Check Versions.").into(),
                });
            }
            return;
        };
        self.prepare_log.clear();
        self.starting_client = Some(tag.clone());
        let minecraft = self.settings.minecraft_dir.clone();
        let tx = self.tx.clone();
        std::thread::spawn(move || {
            let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
                menu::launch(&tag, minecraft, &|line| {
                    let _ = tx.send(Msg::Line(Job::Prepare, line));
                })
            }))
            .unwrap_or_else(|_| Err(tr("Menu preparation stopped unexpectedly.").into()));
            let _ = tx.send(Msg::MenuReady(result));
        });
    }

    pub(super) fn menu_ready(
        &mut self,
        result: Result<std::process::Command, String>,
        cx: &mut Context<Self>,
    ) {
        self.starting_client = None;
        if self.client.is_some() {
            return;
        }
        match result.and_then(|cmd| backend::spawn(Job::Client, cmd, self.tx.clone())) {
            Ok(running) => {
                self.client = Some(running);
                self.client_started = Some(std::time::SystemTime::now());
                self.client_home = Some(menu::home());
                self.client_run = None;
                self.client_vars.clear();
                self.step_aside(cx);
            }
            Err(error) => self.prepare_error = Some(error),
        }
    }
}
