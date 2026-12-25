package gg.valtic.menu;

// Valtic crosshair: your own crosshair (style, size, gap, thickness, colour, outline, dot),
// edited in Right Shift > Crosshair. The game's crosshair is hidden while it's on (CrosshairMixin).

import com.google.gson.Gson;
import com.google.gson.GsonBuilder;
import net.minecraft.client.Minecraft;
//#if MC>=260100
import net.minecraft.client.gui.GuiGraphicsExtractor;
//#else
import net.minecraft.client.gui.GuiGraphics;
//#endif

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;

public final class ValticCross {
    private ValticCross() {}

    public static final class Cfg {
        public boolean on;
        public int style;          // see STYLES
        public int size = 5;       // arm length
        public int gap = 2;        // space in the middle
        public int thick = 1;
        public int color;          // see COLORS
        public boolean outline = true;
        public boolean dot;
    }

    public static final String[] STYLES = {"Cross", "Dot", "Circle", "T-shape", "X", "Square"};
    public static final int[] COLORS = {0xFFFFFFFF, 0xFF4ADE80, 0xFFFF4D4D, 0xFF5FE1F0, 0xFFFFE14D, 0xFFFF7AB6, 0xFF6FA0FF, 0xFFB57BFF};
    public static final String[] COLOR_NAMES = {"White", "Green", "Red", "Cyan", "Yellow", "Pink", "Blue", "Purple"};

    public static Cfg cfg = new Cfg();
    private static boolean loaded;

    private static File file() {
        String app = System.getenv("APPDATA");
        File d = app != null ? new File(app, "ValticLauncher/hud") : new File(Minecraft.getInstance().gameDirectory, "config/valtic-hud");
        d.mkdirs();
        return new File(d, "crosshair.json");
    }

    public static void load() {
        if (loaded) return;
        loaded = true;
        // log where the game's crosshair is drawn (helps when a new version moves it)
        try {
            StringBuilder sb = new StringBuilder();
            for (String cn : new String[]{"net.minecraft.client.gui.Gui", "net.minecraft.client.gui.Hud", "net.minecraft.client.renderer.GameRenderer", "net.minecraft.client.Camera"}) {
                try {
                    for (java.lang.reflect.Method m : Class.forName(cn).getDeclaredMethods())
                        if (m.getName().toLowerCase().contains("crosshair") || m.getName().toLowerCase().contains("fov")) sb.append(cn.substring(cn.lastIndexOf('.') + 1)).append('.').append(m.getName()).append(' ');
                } catch (ClassNotFoundException ignored) {
                }
            }
            System.out.println("[Valtic] crosshair methods: " + sb);
        } catch (Throwable t) {
            System.out.println("[Valtic] crosshair methods: " + t);
        }
        try {
            File f = file();
            if (f.exists()) {
                Cfg c = new Gson().fromJson(new String(Files.readAllBytes(f.toPath()), StandardCharsets.UTF_8), Cfg.class);
                if (c != null) cfg = c;
            }
        } catch (Throwable ignored) {
        }
    }

    public static void save() {
        try {
            Files.write(file().toPath(), new GsonBuilder().setPrettyPrinting().create().toJson(cfg).getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {
        }
    }

    public static void reset() { cfg = new Cfg(); cfg.on = true; save(); }

    /** True when the game's own crosshair should be hidden. */
    public static boolean active() {
        load();
        return cfg.on;
    }

    /** HUD hook: our crosshair in the middle of the screen. */
    static void draw(GG g) {
        if (!active()) return;
        Minecraft mc = Minecraft.getInstance();
        if (mc.player == null) return;
        try {
            if (!mc.options.getCameraType().isFirstPerson()) return;
        } catch (Throwable ignored) {
        }
        drawAt(g, ValticHud.guiW() / 2, ValticHud.guiH() / 2, cfg);
    }

    private static void rect(GG g, int x0, int y0, int x1, int y1, int col, boolean outline) {
        if (outline) g.fill(x0 - 1, y0 - 1, x1 + 1, y1 + 1, 0xC0000000);
        g.fill(x0, y0, x1, y1, col);
    }

    /** Draws a crosshair centred on (cx, cy): also used for the preview in the menu. */
    public static void drawAt(GG g, int cx, int cy, Cfg c) {
        int col = COLORS[Math.floorMod(c.color, COLORS.length)];
        int t = Math.max(1, Math.min(4, c.thick)), s = Math.max(1, Math.min(20, c.size)), gp = Math.max(0, Math.min(12, c.gap));
        int a = t / 2, b = t - a;   // thickness either side of the centre line
        boolean o = c.outline;
        // outlines first, then colour, so overlapping arms don't draw black over colour
        for (int pass = 0; pass < (o ? 2 : 1); pass++) {
            boolean ol = o && pass == 0;
            int cc = ol ? 0xC0000000 : col;
            int e = ol ? 1 : 0;
            switch (Math.floorMod(c.style, STYLES.length)) {
                case 0: // cross
                case 3: // T (no top arm)
                    if (c.style != 3) fillE(g, cx - a, cy - gp - s, cx + b, cy - gp, cc, e);
                    fillE(g, cx - a, cy + gp + 1, cx + b, cy + gp + 1 + s, cc, e);
                    fillE(g, cx - gp - s, cy - a, cx - gp, cy + b, cc, e);
                    fillE(g, cx + gp + 1, cy - a, cx + gp + 1 + s, cy + b, cc, e);
                    break;
                case 1: // dot only
                    break;
                case 2: { // circle
                    int r = gp + s / 2 + 1;
                    int steps = Math.max(16, r * 8);
                    for (int i = 0; i < steps; i++) {
                        double ang = i * Math.PI * 2 / steps;
                        int px = cx + (int) Math.round(Math.cos(ang) * r), py = cy + (int) Math.round(Math.sin(ang) * r);
                        fillE(g, px - a, py - a, px + b, py + b, cc, e);
                    }
                    break;
                }
                case 4: // X
                    for (int i = gp; i < gp + s; i++) {
                        int d = i + 1;
                        fillE(g, cx - d - a, cy - d - a, cx - d + b, cy - d + b, cc, e);
                        fillE(g, cx + d - a, cy - d - a, cx + d + b, cy - d + b, cc, e);
                        fillE(g, cx - d - a, cy + d - a, cx - d + b, cy + d + b, cc, e);
                        fillE(g, cx + d - a, cy + d - a, cx + d + b, cy + d + b, cc, e);
                    }
                    break;
                case 5: { // square outline
                    int r = gp + s / 2 + 1;
                    fillE(g, cx - r, cy - r, cx + r + 1, cy - r + t, cc, e);
                    fillE(g, cx - r, cy + r + 1 - t, cx + r + 1, cy + r + 1, cc, e);
                    fillE(g, cx - r, cy - r, cx - r + t, cy + r + 1, cc, e);
                    fillE(g, cx + r + 1 - t, cy - r, cx + r + 1, cy + r + 1, cc, e);
                    break;
                }
            }
            if (c.dot || c.style == 1) fillE(g, cx - a, cy - a, cx + b, cy + b, cc, e);
        }
    }

    private static void fillE(GG g, int x0, int y0, int x1, int y1, int col, int e) {
        g.fill(x0 - e, y0 - e, x1 + e, y1 + e, col);
    }
}
