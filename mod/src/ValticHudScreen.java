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

    // ---- Add friend (bottom of the friends list) ----
    private static final StringBuilder addDraft = new StringBuilder();
    private static boolean addTyping, addBusy;
    private static volatile String addMsg = "";
    private static volatile long addMsgAt;
    private static final java.util.Map<Integer, Long> addKeys = new java.util.HashMap<>();
    private static final boolean[] addOut = new boolean[2];
    private static final boolean[] addSel = new boolean[1];

    private void drawAddFriend(GG g, int fx, int y, int fw) {
        int x = fx + 6, w = fw - 12, h = 16;
        boolean hov = in(x, y, w, h);
        if (hov && click) { addTyping = !addTyping; addKeys.clear(); ValticScreen.typeKeys(addKeys, addOut); }
        else if (click && addTyping) addTyping = false;
        if (addTyping) {
            String t = ValticScreen.typeKeys(addKeys, addOut);
            if (ValticScreen.ctrlEdit(addDraft, addSel, addKeys, 16, true)) { t = ""; addOut[0] = false; }
            if (addSel[0] && (!t.isEmpty() || addOut[0])) { addDraft.setLength(0); addSel[0] = false; addOut[0] = false; }
            for (char ch : t.toCharArray())
                if ((Character.isLetterOrDigit(ch) || ch == '_') && addDraft.length() < 16) addDraft.append(ch);
            if (addOut[0] && addDraft.length() > 0) addDraft.setLength(addDraft.length() - 1);
            if (addOut[1] && addDraft.length() > 0 && !addBusy) {
                String name = addDraft.toString();
                addDraft.setLength(0);
                addBusy = true;
                addMsg = "Sending request to " + name + "...";
                addMsgAt = System.currentTimeMillis();
                Thread th = new Thread(() -> {
                    String m;
                    try {
                        HttpResponse<String> r = Bridge.get("/social/addfriend?name=" + java.net.URLEncoder.encode(name, java.nio.charset.StandardCharsets.UTF_8));
                        m = r != null && r.statusCode() == 200 ? r.body() : "Request failed: launcher not reachable";
                    } catch (Throwable e) {
                        m = "Request failed: " + e.getMessage();
                    }
                    System.out.println("[Valtic] add friend " + name + ": " + m);
                    addMsg = m;
                    addMsgAt = System.currentTimeMillis();
                    addBusy = false;
                    friendsAt = 0;
                }, "valtic-addfriend");
                th.setDaemon(true);
                th.start();
            }
        }
        g.fill(x, y, x + w, y + h, addTyping ? 0x334F8CFF : hov ? 0x30FFFFFF : 0x18FFFFFF);
        if (addTyping) {
            int c = 0xFF4F8CFF;
            g.fill(x, y, x + w, y + 1, c); g.fill(x, y + h - 1, x + w, y + h, c);
            g.fill(x, y, x + 1, y + h, c); g.fill(x + w - 1, y, x + w, y + h, c);
            if (addSel[0] && addDraft.length() > 0) g.fill(x + 4, y + 3, x + 6 + font.width(clip(addDraft.toString(), w - 10)), y + 13, 0xAA3B66F5);
            String t = addDraft.toString() + (!addSel[0] && (System.currentTimeMillis() / 500) % 2 == 0 ? "_" : "");
            if (addDraft.length() == 0) str(g, (System.currentTimeMillis() / 500) % 2 == 0 ? "_" : "", x + 5, y + 4, 0xFFFFFFFF);
            else str(g, clip(t, w - 10), x + 5, y + 4, 0xFFFFFFFF);
        } else {
            str(g, "+ Add friend", x + 5, y + 4, 0xFFB4BCD3);
        }
        String m = addMsg;
        if (!m.isEmpty() && System.currentTimeMillis() - addMsgAt < 8000) {
            int col = m.startsWith("Request failed") ? 0xFFFF8A8A : m.startsWith("Request sent") ? 0xFF7FE0A0 : 0xFF8892AE;
            str(g, clip(m, w), x, y - 11, col);
        } else if (addTyping) {
            str(g, clip("Type a name, Enter to send", w), x, y - 11, 0xFF6E7690);
        }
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
        // Right Shift closes the menu, but not while typing a name (it's also the Shift key for capitals)
        if (ValticScreen.rightShiftTapped() && listening == null && !addTyping) { onClose(); return; }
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
            if (ry + 24 > fy + fh - 42) break;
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

        if (fl.signedIn) drawAddFriend(g, fx, fy + fh - 22, fw);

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
            int w = font.width(c) + 10;
            boolean act = c.equals(cat), hov = in(tx, tyy, w, 14);
            g.fill(tx, tyy, tx + w, tyy + 14, act ? 0xFF3B66F5 : hov ? 0x30FFFFFF : 0x14FFFFFF);
            str(g, c, tx + 5, tyy + 3, act ? 0xFFFFFFFF : 0xFFB4BCD3);
            if (hov && click) { cat = c; page = 0; opt = null; subPage = 0; }
            tx += w + 3;
        }

        List<String> shown = new ArrayList<>();
        boolean special = SPECIAL.contains(cat);
        if (!special) for (String[] r : ValticHud.LIST) if (cat.equals("All") || r[2].equals(cat)) shown.add(r[0]);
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

        if (cat.equals("Voice")) drawVolumes(g, px, gy + ch + gap + 2, pw);

        // settings for one element
        int oy = gy + rows * (ch + gap) + 14;
        if (!special) g.fill(px + 10, oy, px + pw - 10, oy + 1, 0x20FFFFFF);
        if (special) {
            // the tab draws its own page below
        } else if ("zoom".equals(opt)) {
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
        if (cat.equals("Crosshair")) drawCrosshair(g, px, py, pw);
        if (cat.equals("Map")) drawMap(g, px, py, pw);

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
        if (System.currentTimeMillis() - capesAsked > 5000 && !ValticCapes.busy) { capesAsked = System.currentTimeMillis(); ValticCapes.refreshMine(); }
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
            int rh = 58;
            g.fill(px + 10, y, px + pw - 10, y + rh, on ? 0x333B66F5 : 0x14FFFFFF);
            if (on) g.fill(px + 10, y, px + 12, y + rh, 0xFF3B66F5);
            // a picture of the cape
            int cx = px + 20, cy = y + 5;
            g.fill(cx - 1, cy - 1, cx + 31, cy + 49, 0x80000000);
            ValticCapes.Preview pv = ValticCapes.preview(id);
            if (pv != null) {
                for (int j = 0; j < pv.h; j++) {
                    int i = 0;
                    while (i < pv.w) {
                        int c = pv.px[j * pv.w + i], e = i + 1;
                        while (e < pv.w && pv.px[j * pv.w + e] == c) e++;
                        if ((c >>> 24) != 0) g.fill(cx + i, cy + j, cx + e, cy + j + 1, c);
                        i = e;
                    }
                }
            }
            String name = id.equals("og") ? "OG Cape" : id.equals("xmas26") ? "Christmas 2026" : id;
            int tx = px + 60;
            str(g, name, tx, y + 10, 0xFFFFFFFF);
            if (id.equals("og") && m.rank > 0) str(g, "#" + m.rank + " of 10  ·  only 10 exist", tx, y + 22, 0xFF8892AE);
            if (id.equals("xmas26")) str(g, "Only given out on 25 Dec 2026", tx, y + 22, 0xFF8892AE);
            str(g, on ? "Wearing" : "Not wearing", tx, y + 38, on ? 0xFF7FA0FF : 0xFF6E7690);
            String label = ValticCapes.busy ? "..." : on ? "Take off" : "Equip";
            if (button(g, px + pw - 96, y + 20, 78, 16, label, !on) && !ValticCapes.busy) ValticCapes.set(on ? "" : id);
            y += rh + 4;
        }
        String st = ValticCapes.status;
        if (!st.isEmpty() && System.currentTimeMillis() - ValticCapes.statusAt < 8000) {
            str(g, clip(st, pw - 36), px + 18, y + 2, st.startsWith("Couldn't") ? 0xFFFF7A7A : 0xFF7FE0A0);
            y += 12;
        }
        String hint = ValticCapes.SHOWS_HERE ? "Other Valtic players see your cape. Turn on Cape in Skin Customization if you can't see it."
                : "Capes show on 1.20.2 and newer. Equipping still works here.";
        str(g, clip(hint, pw - 36), px + 18, y + 4, 0xFF6E7690);
    }

    private static String listening;      // hotkey waiting for a key press
    private static boolean waitRelease;   // the click that started listening must let go first

    private void drawHotkeys(GG g, int px, int py, int pw) {
        int y = py + 48;
        g.fill(px + 10, py + 46, px + pw - 10, py + 47, 0x1AFFFFFF);
        for (Object[] h : ValticHud.HOTKEYS) {
            String id = (String) h[0];
            boolean on = id.equals(listening);
            g.fill(px + 10, y, px + pw - 10, y + 20, 0x14FFFFFF);
            str(g, (String) h[1], px + 18, y + 6, 0xFFFFFFFF);
            String label = on ? "Press a key..." : ValticHud.keyName(id);
            int bw = Math.max(70, font.width(label) + 16), bx = px + pw - 18 - bw;
            if (button(g, bx, y + 2, bw, 16, label, on)) { listening = on ? null : id; waitRelease = true; }
            y += 23;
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

    private static final String[] CATS = {"All", "HUD", "PvP", "Utility", "Voice", "Crosshair", "Map", "Hotkeys", "Capes"};
    private static final java.util.Set<String> SPECIAL = new java.util.HashSet<>(java.util.Arrays.asList("Crosshair", "Map", "Hotkeys", "Capes"));
    private static int subPage;

    // ---------------------------------------------------------------- Voice: volume for each player
    private void drawVolumes(GG g, int px, int y, int pw) {
        ValticHud.VoiceState vs = ValticHud.VoiceState.cur;
        str(g, "Player volume", px + 12, y + 2, 0xFFFFFFFF);
        List<String> ps = vs.players == null ? new ArrayList<>() : vs.players;
        if (ps.isEmpty()) {
            str(g, clip("Valtic players on this server show up here so you can turn them up or down.", pw - 24), px + 12, y + 16, 0xFF6E7690);
            return;
        }
        int per = 3, pages = (ps.size() + per - 1) / per;
        subPage = Math.min(subPage, pages - 1);
        if (pages > 1) {
            if (button(g, px + pw - 58, y, 16, 12, "<", false)) subPage = (subPage + pages - 1) % pages;
            if (button(g, px + pw - 28, y, 16, 12, ">", false)) subPage = (subPage + 1) % pages;
        }
        int ry = y + 14;
        for (int i = subPage * per; i < Math.min(ps.size(), subPage * per + per); i++) {
            String n = ps.get(i), key = n.toLowerCase(java.util.Locale.ROOT);
            Integer v0 = vs.vols == null ? null : vs.vols.get(key);
            int v = v0 == null ? 100 : v0;
            g.fill(px + 10, ry, px + pw - 10, ry + 18, 0x14FFFFFF);
            str(g, clip(n, pw - 200), px + 16, ry + 5, v == 0 ? 0xFF8892AE : 0xFFFFFFFF);
            int bx = px + pw - 176;
            int nv = v;
            if (button(g, bx, ry + 2, 14, 14, "-", false)) nv = Math.max(0, v - 10);
            String pct = v + "%";
            // little bar showing the level (0-200%)
            g.fill(bx + 18, ry + 8, bx + 78, ry + 10, 0x30FFFFFF);
            g.fill(bx + 18, ry + 8, bx + 18 + v * 60 / 200, ry + 10, v == 0 ? 0xFFFF6B6B : 0xFF3B66F5);
            str(g, pct, bx + 82, ry + 5, 0xFFB4BCD3);
            if (button(g, bx + 108, ry + 2, 14, 14, "+", false)) nv = Math.min(200, v + 10);
            if (button(g, bx + 126, ry + 2, 40, 14, v == 0 ? "Unmute" : "Mute", false)) nv = v == 0 ? 100 : 0;
            if (nv != v) {
                java.util.Map<String, Integer> m = vs.vols == null ? new java.util.HashMap<>() : new java.util.HashMap<>(vs.vols);
                m.put(key, nv);
                vs.vols = m;
                Bridge.action("pvvol:" + n + ":" + nv);
            }
            ry += 21;
        }
    }

    // ---------------------------------------------------------------- Crosshair editor
    private void drawCrosshair(GG g, int px, int py, int pw) {
        ValticCross.load();
        ValticCross.Cfg c = ValticCross.cfg;
        int y = py + 48;
        // preview
        int pv = 92;
        g.fill(px + 12, y, px + 12 + pv, y + pv, 0xFF5A7A4A);
        g.fill(px + 12, y + pv / 2, px + 12 + pv, y + pv, 0xFF6B5A44);
        g.fill(px + 12, y, px + 12 + pv, y + 1, 0x30FFFFFF);
        ValticCross.drawAt(g, px + 12 + pv / 2, y + pv / 2, c);
        str(g, "Preview", px + 12 + (pv - font.width("Preview")) / 2, y + pv + 4, 0xFF6E7690);

        int lx = px + 20 + pv, bw = 62, rx = px + pw - 12 - bw;
        String[][] rows = {
                {"Valtic crosshair", c.on ? "On" : "Off"},
                {"Style", ValticCross.STYLES[Math.floorMod(c.style, ValticCross.STYLES.length)]},
                {"Size", String.valueOf(c.size)},
                {"Gap", String.valueOf(c.gap)},
                {"Thickness", String.valueOf(c.thick)},
                {"Colour", ValticCross.COLOR_NAMES[Math.floorMod(c.color, ValticCross.COLORS.length)]},
                {"Outline", c.outline ? "On" : "Off"},
                {"Centre dot", c.dot ? "On" : "Off"},
        };
        boolean changed = false, tweak = false;
        for (int i = 0; i < rows.length; i++) {
            int ry = y + i * 19;
            g.fill(lx, ry, px + pw - 10, ry + 17, 0x14FFFFFF);
            str(g, rows[i][0], lx + 6, ry + 5, 0xFFFFFFFF);
            boolean num = i >= 2 && i <= 4;
            if (num) {
                if (button(g, rx, ry + 2, 14, 13, "-", false)) { step(c, i, -1); changed = tweak = true; }
                str(g, rows[i][1], rx + 31 - font.width(rows[i][1]) / 2, ry + 5, 0xFFFFFFFF);
                if (button(g, rx + bw - 14, ry + 2, 14, 13, "+", false)) { step(c, i, 1); changed = tweak = true; }
            } else {
                if (button(g, rx, ry + 2, bw, 13, rows[i][1], i == 0 && c.on)) {
                    if (i == 0) c.on = !c.on;
                    else if (i == 1) c.style = (c.style + 1) % ValticCross.STYLES.length;
                    else if (i == 5) c.color = (c.color + 1) % ValticCross.COLORS.length;
                    else if (i == 6) c.outline = !c.outline;
                    else if (i == 7) c.dot = !c.dot;
                    changed = true;
                    tweak = i != 0;
                }
                if (i == 5) g.fill(rx + 2, ry + 13, rx + bw - 2, ry + 15, ValticCross.COLORS[Math.floorMod(c.color, ValticCross.COLORS.length)]);
            }
        }
        if (changed) { if (tweak) c.on = true; ValticCross.save(); }
        if (button(g, px + 12, y + pv + 16, pv, 15, "Reset", false)) ValticCross.reset();
    }

    private static void step(ValticCross.Cfg c, int row, int d) {
        if (row == 2) c.size = Math.max(1, Math.min(20, c.size + d));
        if (row == 3) c.gap = Math.max(0, Math.min(12, c.gap + d));
        if (row == 4) c.thick = Math.max(1, Math.min(4, c.thick + d));
    }

    // ---------------------------------------------------------------- Map: minimap + waypoints
    private void drawMap(GG g, int px, int py, int pw) {
        int y = py + 48;
        ValticHud.Mod mm = ValticHud.mods.get("minimap"), wm = ValticHud.mods.get("waypoints");
        if (button(g, px + 12, y, 86, 15, mm != null && mm.on ? "Minimap: On" : "Minimap: Off", mm != null && mm.on)) {
            if (mm != null) { mm.on = !mm.on; ValticHud.save(); }
        }
        if (button(g, px + 102, y, 100, 15, wm != null && wm.on ? "Markers: On" : "Markers: Off", wm != null && wm.on)) {
            if (wm != null) { wm.on = !wm.on; ValticHud.save(); }
        }
        if (button(g, px + pw - 92, y, 80, 15, "+ Add here", true)) ValticMap.addHere();
        y += 22;
        String w = ValticMap.world();
        str(g, clip(w == null ? "Join a world to use waypoints" : "Waypoints  ·  " + w.replace("world:", "") + "  ·  " + ValticHud.keyName("waypoint") + " adds one", pw - 24), px + 12, y, 0xFF8892AE);
        y += 12;
        if (w == null) return;
        List<ValticMap.Waypoint> l = ValticMap.here();
        if (l.isEmpty()) { str(g, clip("No waypoints yet. Press " + ValticHud.keyName("waypoint") + " in game or click Add here.", pw - 24), px + 12, y + 6, 0xFF6E7690); return; }
        int per = 6, pages = (l.size() + per - 1) / per;
        subPage = Math.min(subPage, pages - 1);
        if (pages > 1) {
            String pg = (subPage + 1) + "/" + pages;
            if (button(g, px + pw - 70, y - 12, 14, 11, "<", false)) subPage = (subPage + pages - 1) % pages;
            str(g, pg, px + pw - 52, y - 10, 0xFFB4BCD3);
            if (button(g, px + pw - 26, y - 12, 14, 11, ">", false)) subPage = (subPage + 1) % pages;
        }
        String d = ValticMap.dim();
        ValticMap.Waypoint del = null;
        for (int i = subPage * per; i < Math.min(l.size(), subPage * per + per); i++) {
            ValticMap.Waypoint wp = l.get(i);
            int ry = y + (i - subPage * per) * 20;
            g.fill(px + 10, ry, px + pw - 10, ry + 18, 0x14FFFFFF);
            int col = ValticMap.COLORS[Math.floorMod(wp.color, ValticMap.COLORS.length)];
            // colour swatch: click to change
            boolean sh = in(px + 14, ry + 4, 10, 10);
            g.fill(px + 14, ry + 4, px + 24, ry + 14, sh ? 0xFFFFFFFF : 0xFF000000);
            g.fill(px + 15, ry + 5, px + 23, ry + 13, col);
            if (sh && click) { wp.color = (wp.color + 1) % ValticMap.COLORS.length; ValticMap.save(); }
            // name: click to pick another name
            boolean nh = in(px + 28, ry, 90, 18);
            str(g, clip(wp.name, 88), px + 30, ry + 5, nh ? 0xFF9FB8FF : 0xFFFFFFFF);
            if (nh && click) { wp.name = nextName(wp.name); ValticMap.save(); }
            String where = wp.x + ", " + wp.y + ", " + wp.z + (d.equals(wp.dim) ? "  ·  " + Math.round(ValticMap.distance(wp)) + "m" : "  ·  " + wp.dim.replace("the_", ""));
            str(g, clip(where, pw - 240), px + 122, ry + 5, 0xFF8892AE);
            if (button(g, px + pw - 84, ry + 2, 44, 14, wp.show ? "Shown" : "Hidden", wp.show)) { wp.show = !wp.show; ValticMap.save(); }
            if (button(g, px + pw - 36, ry + 2, 22, 14, "x", false)) del = wp;
        }
        if (del != null) ValticMap.remove(del);
        str(g, clip("Click a name to rename it, the square to change colour.", pw - 24), px + 12, y + per * 20 + 2, 0xFF5E6683);
    }

    private static String nextName(String cur) {
        String[] n = ValticMap.NAMES;
        for (int i = 0; i < n.length; i++) if (n[i].equals(cur)) return n[(i + 1) % n.length];
        return n[0];
    }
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
            case "ptt": return "Hold " + ValticHud.keyName("ptt") + " to talk";
            default: return ValticHud.info(id)[3];
        }
    }
}
