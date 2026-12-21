package gg.valtic.menu;

// Valtic HUD: FPS, keystrokes, CPS, armour, coordinates, ping, clock and speed, drawn by the
// game every frame. Every element can be switched on/off, moved, resized and recoloured from
// the Right Shift menu; settings live in config/valtic-hud.json.
// Drawn on every version (GG is GuiGraphics, or GuiGraphicsExtractor on 26.x: build_target.py swaps it).

import com.google.gson.Gson;
import com.google.gson.GsonBuilder;
import net.minecraft.client.Minecraft;
//#if MC>=260100
import net.minecraft.client.gui.GuiGraphicsExtractor;
//#else
import net.minecraft.client.gui.GuiGraphics;
//#endif
import net.minecraft.client.multiplayer.PlayerInfo;
import net.minecraft.world.entity.EquipmentSlot;
import net.minecraft.world.item.ItemStack;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

public final class ValticHud {
    private ValticHud() {}

    /** One HUD element's settings. x/y are fractions of the screen (top-left corner). */
    public static final class Mod {
        public boolean on;
        public float x, y;
        public float scale = 1f;
        public boolean bg = true;
        public int color;

        Mod() {}

        Mod(boolean on, float x, float y) {
            this.on = on;
            this.x = x;
            this.y = y;
        }
    }

    public static final String[] IDS = {"fps", "keys", "cps", "armour", "coords", "ping", "clock", "speed"};
    public static final String[] NAMES = {"FPS", "Keystrokes", "CPS", "Armour", "Coordinates", "Ping", "Clock", "Speed"};
    public static final int[] COLORS = {0xFFFFFFFF, 0xFF6FA0FF, 0xFF6BE38A, 0xFFFFC857, 0xFFFF7AB6, 0xFF5FE1F0};
    public static final String[] COLOR_NAMES = {"White", "Blue", "Green", "Gold", "Pink", "Cyan"};

    public static Map<String, Mod> mods = defaults();
    private static boolean loaded;

    static Map<String, Mod> defaults() {
        Map<String, Mod> m = new LinkedHashMap<>();
        m.put("fps", new Mod(true, 0.006f, 0.01f));
        m.put("keys", new Mod(false, 0.006f, 0.62f));
        m.put("cps", new Mod(false, 0.006f, 0.13f));
        m.put("armour", new Mod(true, 0.93f, 0.40f));
        m.put("coords", new Mod(false, 0.006f, 0.20f));
        m.put("ping", new Mod(false, 0.006f, 0.07f));
        m.put("clock", new Mod(false, 0.93f, 0.01f));
        m.put("speed", new Mod(false, 0.006f, 0.27f));
        return m;
    }

    private static File file() {
        return new File(Minecraft.getInstance().gameDirectory, "config/valtic-hud.json");
    }

    public static void load() {
        if (loaded) return;
        loaded = true;
        try {
            File f = file();
            if (!f.exists()) return;
            Mod[] dummy = null;
            Map<String, Mod> got = new Gson().fromJson(new String(Files.readAllBytes(f.toPath()), StandardCharsets.UTF_8),
                    new com.google.gson.reflect.TypeToken<LinkedHashMap<String, Mod>>() {}.getType());
            if (got != null) {
                Map<String, Mod> d = defaults();
                for (String id : IDS) if (got.containsKey(id) && got.get(id) != null) d.put(id, got.get(id));
                mods = d;
            }
        } catch (Throwable ignored) {
        }
    }

    public static void save() {
        try {
            File f = file();
            f.getParentFile().mkdirs();
            Files.write(f.toPath(), new GsonBuilder().setPrettyPrinting().create().toJson(mods).getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {
        }
    }

    // ------------------------------------------------------------ live numbers
    private static int frames, fps;
    private static long fpsAt;
    private static final long[] clicksL = new long[64], clicksR = new long[64];
    private static int nL, nR;
    private static boolean wasL, wasR;
    private static double lastX, lastZ, speed;
    private static long speedAt;

    /** Called once per frame from the HUD hook (and the menu, so numbers keep moving there). */
    static void tick() {
        long now = System.currentTimeMillis();
        frames++;
        if (now - fpsAt >= 500) {
            fps = (int) Math.round(frames * 1000.0 / Math.max(1, now - fpsAt));
            frames = 0;
            fpsAt = now;
        }
        boolean l = ValticScreen.mouseDown(0), r = ValticScreen.mouseDown(1);
        if (l && !wasL) clicksL[nL++ & 63] = now;
        if (r && !wasR) clicksR[nR++ & 63] = now;
        wasL = l;
        wasR = r;
        Minecraft mc = Minecraft.getInstance();
        if (mc.player != null && now - speedAt >= 250) {
            double x = mc.player.getX(), z = mc.player.getZ();
            if (speedAt != 0) speed = Math.hypot(x - lastX, z - lastZ) * 1000.0 / (now - speedAt);
            lastX = x;
            lastZ = z;
            speedAt = now;
        }
    }

    static int cps(long[] arr) {
        long now = System.currentTimeMillis();
        int c = 0;
        for (long t : arr) if (now - t < 1000) c++;
        return c;
    }

    public static int fps() { return fps; }

    // ------------------------------------------------------------ drawing
    /** Where each element was drawn last frame (gui px), for dragging in the editor. */
    public static final Map<String, int[]> bounds = new LinkedHashMap<>();

    /** HUD hook: draw every element that's switched on. */
    public static void render(GG g) {
        Minecraft mc = Minecraft.getInstance();
        if (mc.player == null || mc.options.hideGui) return;
        if (screen() instanceof ValticHudScreen) return;   // the menu draws its own preview
        load();
        tick();
        drawAll(g, false, -1, -1, null);
    }

    static void drawAll(GG g, boolean editing, int mx, int my, String selected) {
        int sw = guiW(), sh = guiH();
        for (String id : IDS) {
            Mod m = mods.get(id);
            if (m == null || (!m.on && !editing)) continue;
            if (!m.on) continue;
            int x = Math.round(m.x * sw), y = Math.round(m.y * sh);
            int[] wh = draw(g, id, m, x, y);
            int w = Math.round(wh[0] * m.scale), h = Math.round(wh[1] * m.scale);
            // keep it on screen
            if (x + w > sw) { m.x = Math.max(0, (sw - w) / (float) sw); }
            if (y + h > sh) { m.y = Math.max(0, (sh - h) / (float) sh); }
            bounds.put(id, new int[]{x, y, w, h});
            if (editing) {
                int c = id.equals(selected) ? 0xFF6FA0FF : 0x99FFFFFF;
                g.fill(x - 1, y - 1, x + w + 1, y, c);
                g.fill(x - 1, y + h, x + w + 1, y + h + 1, c);
                g.fill(x - 1, y, x, y + h, c);
                g.fill(x + w, y, x + w + 1, y + h, c);
            }
        }
    }

    private static void push(GG g, int x, int y, float s) {
//#if MC>=12106 || MC>=260100
        g.pose().pushMatrix();
        g.pose().translate(x, y);
        g.pose().scale(s, s);
//#else
        g.pose().pushPose();
        g.pose().translate(x, y, 0);
        g.pose().scale(s, s, 1);
//#endif
    }

    private static void pop(GG g) {
//#if MC>=12106 || MC>=260100
        g.pose().popMatrix();
//#else
        g.pose().popPose();
//#endif
    }

    private static void box(GG g, int w, int h, boolean bg) {
        if (!bg) return;
        g.fill(0, 0, w, h, 0x8C0B0F1A);
        g.fill(0, 0, w, 1, 0x30FFFFFF);
    }

    private static void str(GG g, String s, int x, int y, int col) {
        text(g, s, x, y, col, true);
    }

    private static int tw(String s) { return Minecraft.getInstance().font.width(s); }

    /** Draws one element at (x,y); returns its unscaled size. */
    static int[] draw(GG g, String id, Mod m, int x, int y) {
        Minecraft mc = Minecraft.getInstance();
        int col = COLORS[Math.floorMod(m.color, COLORS.length)];
        int w = 60, h = 14;
        push(g, x, y, m.scale);
        try {
            switch (id) {
                case "fps": {
                    String n = String.valueOf(fps);
                    int fc = fps >= 120 ? 0xFF6BE38A : fps >= 60 ? 0xFFFFC857 : 0xFFFF6B6B;
                    w = Math.max(54, tw(n) * 2 + 30);
                    h = 24;
                    box(g, w, h, m.bg);
                    g.fill(0, 0, 2, h, fc);
//#if MC>=12106 || MC>=260100
                    g.pose().pushMatrix();
                    g.pose().translate(7, 4);
                    g.pose().scale(2f, 2f);
//#else
                    g.pose().pushPose();
                    g.pose().translate(7, 4, 0);
                    g.pose().scale(2f, 2f, 1f);
//#endif
                    str(g, n, 0, 0, col);
                    pop(g);
                    str(g, "FPS", 9 + tw(n) * 2, 12, 0xFF9AA4BF);
                    break;
                }
                case "cps": {
                    String s = cps(clicksL) + " | " + cps(clicksR) + " CPS";
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "keys": {
                    int k = 18, gap = 2;
                    w = k * 3 + gap * 2;
                    h = k * 3 + gap * 2 + 14;
                    key(g, "W", k + gap, 0, k, k, ValticScreen.keyDown(new int[]{87, 26}), col);
                    key(g, "A", 0, k + gap, k, k, ValticScreen.keyDown(new int[]{65, 4}), col);
                    key(g, "S", k + gap, k + gap, k, k, ValticScreen.keyDown(new int[]{83, 22}), col);
                    key(g, "D", (k + gap) * 2, k + gap, k, k, ValticScreen.keyDown(new int[]{68, 7}), col);
                    int half = (w - gap) / 2;
                    key(g, "LMB " + cps(clicksL), 0, (k + gap) * 2, half, k, ValticScreen.mouseDown(0), col);
                    key(g, "RMB " + cps(clicksR), half + gap, (k + gap) * 2, w - half - gap, k, ValticScreen.mouseDown(1), col);
                    key(g, "SPACE", 0, (k + gap) * 3, w, 12, ValticScreen.keyDown(new int[]{32, 44}), col);
                    break;
                }
                case "armour": {
                    w = 58;
                    h = 4 * 18 + 4;
                    box(g, w, h, m.bg);
                    EquipmentSlot[] slots = {EquipmentSlot.HEAD, EquipmentSlot.CHEST, EquipmentSlot.LEGS, EquipmentSlot.FEET};
                    for (int i = 0; i < 4; i++) {
                        ItemStack st = mc.player == null ? ItemStack.EMPTY : mc.player.getItemBySlot(slots[i]);
                        int yy = 2 + i * 18;
                        if (st.isEmpty()) {
                            g.fill(3, yy + 2, 17, yy + 16, 0x22FFFFFF);
                            continue;
                        }
//#if MC>=260100
                        String nm = st.getHoverName().getString();
                        str(g, nm.isEmpty() ? "?" : nm.substring(0, 1), 6, yy + 5, col);
//#else
                        g.renderItem(st, 2, yy);
//#endif
                        if (st.isDamageableItem()) {
                            int left = st.getMaxDamage() - st.getDamageValue();
                            float pct = left / (float) Math.max(1, st.getMaxDamage());
                            int dc = pct > 0.5f ? 0xFF6BE38A : pct > 0.2f ? 0xFFFFC857 : 0xFFFF6B6B;
                            str(g, String.valueOf(left), 21, yy + 5, dc);
                        } else {
                            str(g, "-", 21, yy + 5, col);
                        }
                    }
                    break;
                }
                case "coords": {
                    if (mc.player == null) break;
                    String a = "X " + mc.player.getBlockX() + "  Y " + mc.player.getBlockY() + "  Z " + mc.player.getBlockZ();
                    String b = facing(mc.player.getYRot());
                    w = tw(a) + 10;
                    h = 25;
                    box(g, w, h, m.bg);
                    str(g, a, 5, 3, col);
                    str(g, b, 5, 14, 0xFF9AA4BF);
                    break;
                }
                case "ping": {
                    int p = 0;
                    try {
                        PlayerInfo pi = mc.getConnection() == null || mc.player == null ? null : mc.getConnection().getPlayerInfo(mc.player.getUUID());
                        if (pi != null) p = pi.getLatency();
                    } catch (Throwable ignored) {
                    }
                    String s = mc.isLocalServer() ? "Singleplayer" : p + " ms";
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "clock": {
                    String s = java.time.LocalTime.now().format(java.time.format.DateTimeFormatter.ofPattern("HH:mm"));
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "speed": {
                    String s = String.format("%.1f m/s", speed);
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                default:
                    break;
            }
        } finally {
            pop(g);
        }
        return new int[]{w, h};
    }

    private static void key(GG g, String label, int x, int y, int w, int h, boolean down, int col) {
        g.fill(x, y, x + w, y + h, down ? 0xCCF1F3FA : 0x8C0B0F1A);
        int c = down ? 0xFF0B0F1A : col;
        text(g, label, x + (w - tw(label)) / 2, y + (h - 8) / 2, c, !down);
    }

    static String facing(float yaw) {
        String[] d = {"South", "South-West", "West", "North-West", "North", "North-East", "East", "South-East"};
        int i = Math.floorMod(Math.round(yaw / 45f), 8);
        return "Facing " + d[i];
    }

    static int guiW() { return Minecraft.getInstance().getWindow().getGuiScaledWidth(); }

    static int guiH() { return Minecraft.getInstance().getWindow().getGuiScaledHeight(); }

    /** Text on any version. */
    static void text(GG g, String s, int x, int y, int col, boolean shadow) {
//#if MC>=260100
        g.text(Minecraft.getInstance().font, s, x, y, col);
//#else
        g.drawString(Minecraft.getInstance().font, s, x, y, col, shadow);
//#endif
    }

    static net.minecraft.client.gui.screens.Screen screen() {
//#if MC>=260200
        return Minecraft.getInstance().gui.screen();
//#else
        return Minecraft.getInstance().screen;
//#endif
    }
}
