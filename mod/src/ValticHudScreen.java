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
        if (ValticScreen.rightShiftTapped()) { onClose(); return; }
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
        if (button(g, fx + 6, fy + fh - 22, fw - 12, 16, "Open chat", true)) {
            ValticScreen.open(new ValticScreen(true, this));
            return;
        }

        // mods in the middle
        int area = fx - 12;
        int pw = Math.min(360, area - 12), ph = 214;
        int px = Math.max(6, (area - pw) / 2 + 6), py = Math.max(6, (height - ph) / 2);
        panel(g, px, py, pw, ph);
        g.fill(px + 10, py + 10, px + 13, py + 20, 0xFF3B66F5);
        str(g, "VALTIC", px + 18, py + 11, 0xFFFFFFFF);
        str(g, "Mods", px + 18 + font.width("VALTIC") + 6, py + 11, 0xFF8892AE);
        str(g, "Right Shift to close", px + pw - 10 - font.width("Right Shift to close"), py + 11, 0xFF5E6683);

        int cols = 4, gap = 6, cw = (pw - 20 - gap * (cols - 1)) / cols, ch = 44;
        for (int i = 0; i < ValticHud.IDS.length; i++) {
            String id = ValticHud.IDS[i];
            ValticHud.Mod m = ValticHud.mods.get(id);
            int cx = px + 10 + (i % cols) * (cw + gap), cy = py + 30 + (i / cols) * (ch + gap);
            boolean hov = in(cx, cy, cw, ch);
            boolean isOpt = id.equals(opt);
            g.fill(cx, cy, cx + cw, cy + ch, isOpt ? 0x553B66F5 : hov ? 0x30FFFFFF : 0x1AFFFFFF);
            if (m.on) g.fill(cx, cy, cx + 2, cy + ch, 0xFF3B66F5);
            str(g, ValticHud.NAMES[i], cx + 7, cy + 7, 0xFFFFFFFF);
            str(g, preview(id), cx + 7, cy + 18, 0xFF8892AE);
            toggle(g, cx + 7, cy + ch - 13, m.on);
            // settings dots
            boolean cog = in(cx + cw - 16, cy + ch - 15, 12, 12);
            for (int d = 0; d < 3; d++) g.fill(cx + cw - 14 + d * 4, cy + ch - 9, cx + cw - 12 + d * 4, cy + ch - 7, cog ? 0xFFFFFFFF : 0xFF8892AE);
            if (click && cog) {
                opt = isOpt ? null : id;
                m.on = true;
            } else if (click && hov) {
                m.on = !m.on;
                ValticHud.save();
            }
        }

        // settings for one element
        int oy = py + 30 + 2 * (ch + gap) + 2;
        g.fill(px + 10, oy, px + pw - 10, oy + 1, 0x20FFFFFF);
        if (opt != null) {
            ValticHud.Mod m = ValticHud.mods.get(opt);
            String name = ValticHud.NAMES[java.util.Arrays.asList(ValticHud.IDS).indexOf(opt)];
            str(g, name, px + 12, oy + 10, 0xFFFFFFFF);
            int bx = px + 12 + font.width(name) + 12;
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
            str(g, "Click a box to switch it on or off, or the dots for size and colour.", px + 12, oy + 10, 0xFF6E7690);
        }

        int by = py + ph - 26;
        if (button(g, px + 10, by, 110, 16, "Edit HUD layout", true)) { editing = true; opt = null; }
        if (button(g, px + 126, by, 60, 16, "Reset", false)) { ValticHud.mods = ValticHud.defaults(); ValticHud.save(); }
        if (button(g, px + pw - 70, by, 60, 16, "Done", false)) { onClose(); }
    }

    private void renderEditor(GG g, boolean down, boolean released) {
        ValticHud.drawAll(g, true, mx, my, sel);
        // start a drag
        if (click) {
            sel = null;
            for (String id : ValticHud.IDS) {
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

    private static String preview(String id) {
        Minecraft mc = Minecraft.getInstance();
        switch (id) {
            case "fps": return ValticHud.fps() + " FPS";
            case "keys": return "WASD + mouse";
            case "cps": return "Clicks per sec";
            case "armour": return "Durability";
            case "coords": return mc.player == null ? "X Y Z" : mc.player.getBlockX() + ", " + mc.player.getBlockY() + ", " + mc.player.getBlockZ();
            case "ping": return "Server ping";
            case "clock": return java.time.LocalTime.now().format(java.time.format.DateTimeFormatter.ofPattern("HH:mm"));
            case "speed": return "Blocks per sec";
            default: return "";
        }
    }
}
