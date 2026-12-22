package gg.valtic.menu;

import com.google.gson.Gson;
import net.minecraft.client.Minecraft;
//#if MC>=260100
import net.minecraft.client.gui.GuiGraphicsExtractor;
//#else
import net.minecraft.client.gui.GuiGraphics;
//#endif
import net.minecraft.client.gui.screens.Screen;
import net.minecraft.network.chat.Component;

import java.net.http.HttpResponse;
import java.util.ArrayList;
import java.util.List;

/**
 * Right Shift menu: Valtic mods in the middle (switch each on/off, size, background, colour,
 * drag them around in "Edit HUD layout"), friends down the right side.
 * Clicks are read straight from the mouse every frame so it works the same on every version.
 */
public class ValticHudScreen extends Screen {
    private boolean editing, wasDown, keysReady;
    private String opt, sel, drag;
    private int dragDX, dragDY;

    static final class FriendRow { String id, name, where; boolean online; int unread; }
    static final class FriendList { boolean signedIn; List<FriendRow> friends = new ArrayList<>(); }
    private static volatile FriendList friends = new FriendList();
    private static volatile long friendsAt;

    public ValticHudScreen() {
        super(Component.literal("Valtic"));
        ValticHud.load();
        refreshFriends();
    }

    static FriendList friendList() { return friends; }

    static void refreshFriends() {
        if (System.currentTimeMillis() - friendsAt < 3000 || !Bridge.available()) return;
        friendsAt = System.currentTimeMillis();
        Thread t = new Thread(() -> {
            HttpResponse<String> r = Bridge.get("/social/friends");
            if (r != null && r.statusCode() == 200) {
                try {
                    FriendList f = new Gson().fromJson(r.body(), FriendList.class);
                    if (f != null) friends = f;
                } catch (Throwable ignored) {
                }
            }
        }, "valtic-friends");
        t.setDaemon(true);
        t.start();
    }

    @Override
    public boolean isPauseScreen() { return false; }

    @Override
    public void onClose() {
        listening = null;
        ValticHud.save();
        super.onClose();
    }

    // ---------------------------------------------------------------- tiny widgets
    private int mx, my;
    private boolean click;

    private boolean in(int x, int y, int w, int h) { return mx >= x && my >= y && mx < x + w && my < y + h; }

    private void str(GG g, String s, int x, int y, int c) { ValticHud.text(g, s, x, y, c, false); }

    private void panel(GG g, int x, int y, int w, int h) {
        g.fill(x, y, x + w, y + h, 0xE00B0F1A);
        g.fill(x, y, x + w, y + 1, 0x40FFFFFF);
        g.fill(x, y + h - 1, x + w, y + h, 0x20FFFFFF);
    }

    private boolean button(GG g, int x, int y, int w, int h, String label, boolean primary) {
        boolean hov = in(x, y, w, h);
        int bg = primary ? (hov ? 0xFF4F7BFF : 0xFF3B66F5) : (hov ? 0x40FFFFFF : 0x22FFFFFF);
        g.fill(x, y, x + w, y + h, bg);
        str(g, label, x + (w - font.width(label)) / 2, y + (h - 8) / 2, 0xFFFFFFFF);
        return hov && click;
    }

    private void toggle(GG g, int x, int y, boolean on) {
        g.fill(x, y, x + 18, y + 9, on ? 0xFF3B66F5 : 0x40FFFFFF);
        int kx = on ? x + 10 : x + 1;
        g.fill(kx, y + 1, kx + 7, y + 8, 0xFFFFFFFF);
    }

    // ---------------------------------------------------------------- frame
//#if MC>=260400
    @Override
    public void extractRenderState(GG g) {
        super.extractRenderState(g);
        int mouseX = g.mouseX(), mouseY = g.mouseY();
//#elif MC>=260100
    @Override
    public void extractRenderState(GG g, int mouseX, int mouseY, float partialTick) {
        super.extractRenderState(g, mouseX, mouseY, partialTick);
//#else
    @Override
    public void render(GG g, int mouseX, int mouseY, float partialTick) {
        super.render(g, mouseX, mouseY, partialTick);
//#endif
//#if MC<12002
        g.fill(0, 0, width, height, 0x66000000);
//#endif
        mx = mouseX;
        my = mouseY;
        boolean down = ValticScreen.mouseDown(0);
        click = down && !wasDown && keysReady;
        boolean released = !down && wasDown;
        wasDown = down;
        keysReady = true;
        if (ValticScreen.rightShiftTapped() && listening == null) { onClose(); return; }
        ValticHud.tick();
        refreshFriends();
        if (editing) {
            renderEditor(g, down, released);
            return;
        }
        ValticHud.drawAll(g, false, mx, my, null);

        // friends down the right
        int fw = Math.min(150, width / 4), fx = width - fw - 6, fy = 6, fh = height - 12;
        panel(g, fx, fy, fw, fh);
        FriendList fl = friends;
        int online = 0;
        for (FriendRow f : fl.friends) if (f.online) online++;
        str(g, "Friends", fx + 8, fy + 8, 0xFFFFFFFF);
        str(g, online + " online", fx + 8, fy + 19, 0xFF8892AE);
        int ry = fy + 34;
        if (!fl.signedIn) {
            str(g, "Sign in in the", fx + 8, ry, 0xFF8892AE);
            str(g, "launcher to see", fx + 8, ry + 10, 0xFF8892AE);
            str(g, "your friends.", fx + 8, ry + 20, 0xFF8892AE);
        }
        for (FriendRow f : fl.friends) {
            if (ry + 24 > fy + fh - 26) break;
            boolean hov = in(fx + 4, ry, fw - 8, 22);
            if (hov) g.fill(fx + 4, ry, fx + fw - 4, ry + 22, 0x22FFFFFF);
            g.fill(fx + 9, ry + 8, fx + 13, ry + 12, f.online ? 0xFF4ADE80 : 0xFF5B6275);
            str(g, clip(f.name, fw - 30), fx + 18, ry + 3, 0xFFFFFFFF);
            str(g, clip(f.where, fw - 30), fx + 18, ry + 12, f.online ? 0xFF7FD69B : 0xFF6E7690);
            if (f.unread > 0) {
                String u = String.valueOf(f.unread);
                g.fill(fx + fw - 16, ry + 6, fx + fw - 6, ry + 16, 0xFF3B66F5);
                str(g, u, fx + fw - 11 - font.width(u) / 2, ry + 7, 0xFFFFFFFF);
            }
            if (hov && click) {
                Bridge.action("s:sel:" + f.id);
                ValticScreen.open(new ValticScreen(true, this));
                return;
            }
            ry += 24;
        }

        // mods in the middle
        int area = fx - 12;
        int pw = Math.min(430, area - 12), ph = Math.min(262, height - 12);
        int px = Math.max(6, (area - pw) / 2 + 6), py = Math.max(6, (height - ph) / 2);
        panel(g, px, py, pw, ph);
        g.fill(px + 10, py + 10, px + 13, py + 20, 0xFF3B66F5);
        str(g, "VALTIC", px + 18, py + 11, 0xFFFFFFFF);
        str(g, "Mods", px + 18 + font.width("VALTIC") + 6, py + 11, 0xFF8892AE);
        str(g, "Right Shift to close", px + pw - 10 - font.width("Right Shift to close"), py + 11, 0xFF5E6683);

        // category tabs
        int tx = px + 10, tyy = py + 26;
        for (String c : CATS) {
            int w = font.width(c) + 14;
            boolean act = c.equals(cat), hov = in(tx, tyy, w, 14);
            g.fill(tx, tyy, tx + w, tyy + 14, act ? 0xFF3B66F5 : hov ? 0x30FFFFFF : 0x14FFFFFF);
            str(g, c, tx + 7, tyy + 3, act ? 0xFFFFFFFF : 0xFFB4BCD3);
            if (hov && click) { cat = c; page = 0; opt = null; }
            tx += w + 4;
        }

        List<String> shown = new ArrayList<>();
        if (!cat.equals("Hotkeys") && !cat.equals("Capes")) for (String[] r : ValticHud.LIST) if (cat.equals("All") || r[2].equals(cat)) shown.add(r[0]);
        int cols = 4, rows = 3, gap = 5, per = cols * rows;
        int pages = Math.max(1, (shown.size() + per - 1) / per);
        page = Math.min(page, pages - 1);
        int cw = (pw - 20 - gap * (cols - 1)) / cols, ch = 40;
        int gy = py + 46;
        ValticHud.VoiceState vs = ValticHud.VoiceState.cur;
        for (int k = 0; k < per && page * per + k < shown.size(); k++) {
            String id = shown.get(page * per + k);
            String[] inf = ValticHud.info(id);
            ValticHud.Mod m = ValticHud.mods.get(id);
            boolean on = id.equals("voicechat") ? vs.on : id.equals("mic") ? vs.on && !vs.muted : m.on;
            int cx = px + 10 + (k % cols) * (cw + gap), cy = gy + (k / cols) * (ch + gap);
            boolean hov = in(cx, cy, cw, ch);
            boolean isOpt = id.equals(opt);
            g.fill(cx, cy, cx + cw, cy + ch, isOpt ? 0x553B66F5 : hov ? 0x30FFFFFF : 0x1AFFFFFF);
            if (on) g.fill(cx, cy, cx + 2, cy + ch, 0xFF3B66F5);
            str(g, clip(inf[1], cw - 12), cx + 7, cy + 6, 0xFFFFFFFF);
            str(g, clip(preview(id, vs), cw - 12), cx + 7, cy + 17, 0xFF8892AE);
            toggle(g, cx + 7, cy + ch - 12, on);
            boolean hud = ValticHud.isHud(id) || id.equals("zoom");
            boolean cog = hud && in(cx + cw - 16, cy + ch - 15, 12, 12);
            if (hud) for (int d = 0; d < 3; d++) g.fill(cx + cw - 14 + d * 4, cy + ch - 8, cx + cw - 12 + d * 4, cy + ch - 6, cog ? 0xFFFFFFFF : 0xFF8892AE);
            if (click && cog) {
                opt = isOpt ? null : id;
                m.on = true;
                ValticHud.save();
            } else if (click && hov) {
                if (id.equals("voicechat")) {
                    Bridge.action(vs.on ? "pvoff" : "pvon");
                    vs.on = !vs.on;
                } else if (id.equals("mic")) {
                    if (vs.on) { Bridge.action("pvmute"); vs.muted = !vs.muted; }
                } else {
                    m.on = !m.on;
                    ValticHud.save();
                }
            }
        }
        if (pages > 1) {
            int ay = gy + rows * (ch + gap) - 2;
            String pg = (page + 1) + " / " + pages;
            int cxm = px + pw / 2;
            if (button(g, cxm - 46, ay, 16, 12, "<", false)) page = (page + pages - 1) % pages;
            str(g, pg, cxm - font.width(pg) / 2, ay + 2, 0xFFB4BCD3);
            if (button(g, cxm + 30, ay, 16, 12, ">", false)) page = (page + 1) % pages;
        }

        // settings for one element
        int oy = gy + rows * (ch + gap) + 14;
        g.fill(px + 10, oy, px + pw - 10, oy + 1, 0x20FFFFFF);
        if ("zoom".equals(opt)) {
            ValticHud.Mod m = ValticHud.mods.get(opt);
            str(g, "Zoom", px + 12, oy + 10, 0xFFFFFFFF);
            int bx = px + 12 + font.width("Zoom") + 10;
            float[] lv = {2, 3, 4, 6, 8, 10, 15, 25, 50};
            String amt = (m.zoom == Math.round(m.zoom) ? String.valueOf(Math.round(m.zoom)) : String.valueOf(m.zoom)) + "x";
            if (button(g, bx, oy + 6, 36, 15, amt, false)) {
                int i = 0; while (i < lv.length && lv[i] <= m.zoom + 0.01f) i++;
                m.zoom = lv[i % lv.length]; ValticHud.save();
            }
            bx += 40;
            String[][] opts = {{"Smooth", m.smooth ? "on" : "off"}, {"Scroll", m.scroll ? "on" : "off"}, {"Slow aim", m.slowAim ? "on" : "off"}, {m.toggle ? "Toggle" : "Hold", ""}};
            for (int i = 0; i < opts.length; i++) {
                String lab = opts[i][1].isEmpty() ? opts[i][0] : opts[i][0] + ": " + opts[i][1];
                int w = font.width(lab) + 10;
                if (bx + w > px + pw - 10) break;
                if (button(g, bx, oy + 6, w, 15, lab, false)) {
                    if (i == 0) m.smooth = !m.smooth; else if (i == 1) m.scroll = !m.scroll; else if (i == 2) m.slowAim = !m.slowAim; else m.toggle = !m.toggle;
                    ValticHud.save();
                }
                bx += w + 4;
            }
        } else if (opt != null) {
            ValticHud.Mod m = ValticHud.mods.get(opt);
            String name = ValticHud.info(opt)[1];
            str(g, clip(name, 80), px + 12, oy + 10, 0xFFFFFFFF);
            int bx = px + 12 + Math.min(80, font.width(name)) + 10;
            str(g, "Size", bx, oy + 10, 0xFF8892AE);
            bx += font.width("Size") + 6;
            if (button(g, bx, oy + 6, 14, 15, "-", false)) { m.scale = Math.max(0.5f, m.scale - 0.1f); ValticHud.save(); }
            String pct = Math.round(m.scale * 100) + "%";
            str(g, pct, bx + 18, oy + 10, 0xFFFFFFFF);
            bx += 22 + font.width("100%");
            if (button(g, bx, oy + 6, 14, 15, "+", false)) { m.scale = Math.min(3f, m.scale + 0.1f); ValticHud.save(); }
            bx += 22;
            if (button(g, bx, oy + 6, 74, 15, m.bg ? "Background: On" : "Background: Off", false)) { m.bg = !m.bg; ValticHud.save(); }
            bx += 80;
            int col = ValticHud.COLORS[Math.floorMod(m.color, ValticHud.COLORS.length)];
            if (bx + 60 < px + pw) {
                if (button(g, bx, oy + 6, 56, 15, ValticHud.COLOR_NAMES[Math.floorMod(m.color, ValticHud.COLORS.length)], false)) {
                    m.color = (m.color + 1) % ValticHud.COLORS.length;
                    ValticHud.save();
                }
                g.fill(bx + 2, oy + 19, bx + 54, oy + 20, col);
            }
        } else {
            str(g, clip("Click a box to switch it on or off. Dots: size and colour. Edit layout: move them.", pw - 24), px + 12, oy + 10, 0xFF6E7690);
        }

        if (cat.equals("Hotkeys")) drawHotkeys(g, px, py, pw);
        if (cat.equals("Capes")) drawCapes(g, px, py, pw);

        int by = py + ph - 24;
        if (button(g, px + 10, by, 110, 16, "Edit HUD layout", true)) { editing = true; opt = null; }
        if (button(g, px + 126, by, 46, 16, "Reset", false)) { ValticHud.mods = ValticHud.defaults(); ValticHud.save(); }
        // profiles: click the name to switch, + to make a new one (a copy of this one), x to delete it
        String pn = "Profile: " + ValticHud.profile();
        int pw2 = Math.min(120, Math.max(90, font.width(pn) + 14));
        if (button(g, px + 178, by, pw2, 16, clip(pn, pw2 - 10), false)) { ValticHud.nextProfile(); opt = null; }
        if (button(g, px + 182 + pw2, by, 16, 16, "+", false)) { ValticHud.newProfile(); }
        if (!ValticHud.profile().equals("Default") && button(g, px + 202 + pw2, by, 16, 16, "x", false)) { ValticHud.deleteProfile(); opt = null; }
        if (button(g, px + pw - 70, by, 60, 16, "Done", false)) { onClose(); }
    }

    private static long capesAsked;

    private void drawCapes(GG g, int px, int py, int pw) {
        if (System.currentTimeMillis() - capesAsked > 5000) { capesAsked = System.currentTimeMillis(); ValticCapes.refreshMine(); }
        int y = py + 48;
        str(g, "Valtic Capes", px + 18, y, 0xFFFFFFFF);
        y += 16;
        ValticCapes.Mine m = ValticCapes.mine;
        if (m == null || m.owned == null || m.owned.isEmpty()) {
            str(g, clip(m == null ? "Loading your capes..." : "No Valtic capes yet. The first 10 players get the OG Cape.", pw - 36), px + 18, y + 4, 0xFF8892AE);
            return;
        }
        for (String id : m.owned) {
            boolean on = id.equals(m.equipped);
            g.fill(px + 10, y, px + pw - 10, y + 26, on ? 0x333B66F5 : 0x14FFFFFF);
            if (on) g.fill(px + 10, y, px + 12, y + 26, 0xFF3B66F5);
            String name = id.equals("og") ? "OG Cape" : id;
            str(g, name, px + 20, y + 5, 0xFFFFFFFF);
            if (id.equals("og") && m.rank > 0) str(g, "#" + m.rank + " of 10  ·  only 10 exist", px + 20, y + 15, 0xFF8892AE);
            if (button(g, px + pw - 96, y + 5, 78, 16, on ? "Take off" : "Equip", !on)) ValticCapes.set(on ? "" : id);
            y += 30;
        }
        str(g, clip("Other Valtic players see your cape. Turn on Cape in Skin Customization if you can't see it.", pw - 36), px + 18, y + 4, 0xFF6E7690);
    }

    private static String listening;      // hotkey waiting for a key press
    private static boolean waitRelease;   // the click that started listening must let go first

    private void drawHotkeys(GG g, int px, int py, int pw) {
        int y = py + 48;
        g.fill(px + 10, py + 46, px + pw - 10, py + 47, 0x1AFFFFFF);
        for (Object[] h : ValticHud.HOTKEYS) {
            String id = (String) h[0];
            boolean on = id.equals(listening);
            g.fill(px + 10, y, px + pw - 10, y + 22, 0x14FFFFFF);
            str(g, (String) h[1], px + 18, y + 7, 0xFFFFFFFF);
            String label = on ? "Press a key..." : ValticHud.keyName(id);
            int bw = Math.max(70, font.width(label) + 16), bx = px + pw - 18 - bw;
            if (button(g, bx, y + 3, bw, 16, label, on)) { listening = on ? null : id; waitRelease = true; }
            y += 26;
        }
        str(g, clip(listening != null ? "Press the key you want." : "Click a key to change it.", pw - 140), px + 18, y + 6, 0xFF6E7690);
        if (button(g, px + pw - 88, y + 2, 70, 16, "Reset keys", false)) { ValticHud.resetKeys(); listening = null; }
        if (listening != null) {
            Object[] k = ValticScreen.heldKey();
            if (k == null) { waitRelease = false; return; }
            if (waitRelease) return;
            int[] code = (int[]) k[0];
            if (code[0] != 256) ValticHud.setKey(listening, code[0], code[1], (String) k[1]);
            listening = null;
        }
    }

    private static final String[] CATS = {"All", "HUD", "PvP", "Utility", "Voice", "Hotkeys", "Capes"};
    private static String cat = "All";
    private static int page;

    private void renderEditor(GG g, boolean down, boolean released) {
        ValticHud.drawAll(g, true, mx, my, sel);
        // start a drag
        if (click) {
            sel = null;
            for (String id : ValticHud.IDS) {
                if (!ValticHud.isHud(id)) continue;
                int[] b = ValticHud.bounds.get(id);
                ValticHud.Mod m = ValticHud.mods.get(id);
                if (b != null && m.on && in(b[0], b[1], b[2], b[3])) {
                    sel = drag = id;
                    dragDX = mx - b[0];
                    dragDY = my - b[1];
                }
            }
        }
        if (drag != null && down) {
            ValticHud.Mod m = ValticHud.mods.get(drag);
            m.x = Math.max(0, Math.min(0.98f, (mx - dragDX) / (float) width));
            m.y = Math.max(0, Math.min(0.98f, (my - dragDY) / (float) height));
        }
        if (released && drag != null) {
            drag = null;
            ValticHud.save();
        }
        // toolbar
        int tw = 300, tx = (width - tw) / 2, ty = 6;
        panel(g, tx, ty, tw, 26);
        str(g, sel == null ? "Drag anything to move it" : "Size", tx + 8, ty + 9, 0xFFFFFFFF);
        if (sel != null) {
            ValticHud.Mod m = ValticHud.mods.get(sel);
            if (button(g, tx + 36, ty + 5, 16, 16, "-", false)) { m.scale = Math.max(0.5f, m.scale - 0.1f); ValticHud.save(); }
            str(g, Math.round(m.scale * 100) + "%", tx + 58, ty + 9, 0xFFFFFFFF);
            if (button(g, tx + 90, ty + 5, 16, 16, "+", false)) { m.scale = Math.min(3f, m.scale + 0.1f); ValticHud.save(); }
            if (button(g, tx + 112, ty + 5, 70, 16, m.bg ? "Background" : "No background", false)) { m.bg = !m.bg; ValticHud.save(); }
        }
        if (button(g, tx + tw - 60, ty + 5, 54, 16, "Done", true)) { editing = false; sel = null; ValticHud.save(); }
    }

    private String clip(String s, int w) {
        if (s == null) return "";
        if (font.width(s) <= w) return s;
        while (s.length() > 1 && font.width(s + "…") > w) s = s.substring(0, s.length() - 1);
        return s + "…";
    }

    private static String preview(String id, ValticHud.VoiceState vs) {
        Minecraft mc = Minecraft.getInstance();
        switch (id) {
            case "fps": return ValticHud.fps() + " FPS";
            case "coords": return mc.player == null ? "X Y Z" : mc.player.getBlockX() + ", " + mc.player.getBlockY() + ", " + mc.player.getBlockZ();
            case "clock": return java.time.LocalTime.now().format(java.time.format.DateTimeFormatter.ofPattern("HH:mm"));
            case "voicechat": return !vs.on ? "Off: nobody can hear you" : vs.near + " Valtic players nearby";
            case "mic": return !vs.on ? "Valtic Voice is off" : vs.muted ? "Muted (or press V)" : "Live (V to mute)";
            default: return ValticHud.info(id)[3];
        }
    }
}
