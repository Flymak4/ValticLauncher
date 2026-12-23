package gg.valtic.menu;

// Valtic minimap + waypoints. The minimap is a HUD element (move/resize it in Edit HUD layout);
// waypoints are saved per server / world and show on the minimap and at the top of the screen.
// Drawn with plain rectangles so it works the same on every version.

import com.google.gson.Gson;
import com.google.gson.GsonBuilder;
import com.google.gson.reflect.TypeToken;
import net.minecraft.client.Minecraft;
//#if MC>=260100
import net.minecraft.client.gui.GuiGraphicsExtractor;
//#else
import net.minecraft.client.gui.GuiGraphics;
//#endif
import net.minecraft.core.BlockPos;
import net.minecraft.world.level.block.state.BlockState;
import net.minecraft.world.level.levelgen.Heightmap;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

public final class ValticMap {
    private ValticMap() {}

    public static final class Waypoint {
        public String name;
        public int x, y, z;
        public String dim;
        public int color;
        public boolean show = true;
    }

    public static final int[] COLORS = {0xFF6FA0FF, 0xFF4ADE80, 0xFFFF5C5C, 0xFFFFC857, 0xFFFF7AB6, 0xFF5FE1F0, 0xFFB57BFF, 0xFFFFFFFF};
    public static final String[] NAMES = {"Home", "Base", "Farm", "Portal", "Mine", "Village", "Spawn", "Shop", "Loot", "Waypoint"};

    // ---------------------------------------------------------------- saving
    private static Map<String, List<Waypoint>> all;

    private static File file() {
        String app = System.getenv("APPDATA");
        File d = app != null ? new File(app, "ValticLauncher/hud") : new File(Minecraft.getInstance().gameDirectory, "config/valtic-hud");
        d.mkdirs();
        return new File(d, "waypoints.json");
    }

    private static Map<String, List<Waypoint>> all() {
        if (all == null) {
            all = new LinkedHashMap<>();
            try {
                File f = file();
                if (f.exists()) {
                    Map<String, List<Waypoint>> m = new Gson().fromJson(new String(Files.readAllBytes(f.toPath()), StandardCharsets.UTF_8),
                            new TypeToken<LinkedHashMap<String, List<Waypoint>>>() {}.getType());
                    if (m != null) all = m;
                }
            } catch (Throwable ignored) {
            }
        }
        return all;
    }

    public static void save() {
        try {
            Files.write(file().toPath(), new GsonBuilder().setPrettyPrinting().create().toJson(all()).getBytes(StandardCharsets.UTF_8));
        } catch (Throwable ignored) {
        }
    }

    /** Which server or singleplayer world we're in (waypoints are kept per world). */
    public static String world() {
        Minecraft mc = Minecraft.getInstance();
        if (mc.level == null) return null;
        try {
            net.minecraft.client.multiplayer.ServerData sd = mc.getCurrentServer();
            if (sd != null && !mc.isLocalServer()) {
                String s = sd.ip.trim().toLowerCase(java.util.Locale.ROOT);
                return s.endsWith(":25565") ? s.substring(0, s.length() - 6) : s;
            }
//#if MC<260100
            if (mc.getSingleplayerServer() != null) return "world:" + mc.getSingleplayerServer().getWorldData().getLevelName();
//#else
            if (mc.getSingleplayerServer() != null) {
                Object wd = mc.getSingleplayerServer().getClass().getMethod("getWorldData").invoke(mc.getSingleplayerServer());
                return "world:" + wd.getClass().getMethod("getLevelName").invoke(wd);
            }
//#endif
        } catch (Throwable ignored) {
        }
        return "singleplayer";
    }

    /** Short dimension name: overworld, the_nether, the_end... */
    public static String dim() {
        Minecraft mc = Minecraft.getInstance();
        if (mc.level == null) return "";
        String s = String.valueOf(mc.level.dimension());
        int i = s.lastIndexOf('/');
        if (i >= 0) s = s.substring(i + 1);
        s = s.replace("]", "").trim();
        if (s.startsWith("minecraft:")) s = s.substring(10);
        return s;
    }

    public static List<Waypoint> here() {
        String w = world();
        if (w == null) return new ArrayList<>();
        return all().computeIfAbsent(w, k -> new ArrayList<>());
    }

    static String flash;
    static long flashAt;

    /** Adds a waypoint where the player is standing (hotkey N, or the menu). */
    public static Waypoint addHere() {
        Minecraft mc = Minecraft.getInstance();
        if (mc.player == null) return null;
        List<Waypoint> l = here();
        Waypoint w = new Waypoint();
        w.x = mc.player.getBlockX();
        w.y = mc.player.getBlockY();
        w.z = mc.player.getBlockZ();
        w.dim = dim();
        w.color = l.size() % COLORS.length;
        w.name = l.isEmpty() ? "Home" : "Waypoint " + (l.size() + 1);
        l.add(w);
        save();
        flash = w.name + " added at " + w.x + ", " + w.y + ", " + w.z;
        flashAt = System.currentTimeMillis();
        return w;
    }

    public static void remove(Waypoint w) { here().remove(w); save(); }

    public static double distance(Waypoint w) {
        Minecraft mc = Minecraft.getInstance();
        if (mc.player == null) return 0;
        return Math.sqrt(Math.pow(w.x + 0.5 - mc.player.getX(), 2) + Math.pow(w.y - mc.player.getY(), 2) + Math.pow(w.z + 0.5 - mc.player.getZ(), 2));
    }

    // ---------------------------------------------------------------- minimap terrain
    static final int R = 24;            // blocks each side of the player
    static final int N = R * 2;         // cells across
    private static final int[] cells = new int[N * N];
    private static long sampledAt;
    private static int cx0, cz0;

    static void tick(long now) {
        if (!ValticHud.on("minimap") || now - sampledAt < 300) return;
        sampledAt = now;
        sample();
    }

    private static void sample() {
        Minecraft mc = Minecraft.getInstance();
        if (mc.level == null || mc.player == null) return;
        int px = mc.player.getBlockX(), pz = mc.player.getBlockZ(), py = mc.player.getBlockY();
        boolean roof = dim().contains("nether");
        BlockPos.MutableBlockPos p = new BlockPos.MutableBlockPos();
        int[] h = new int[N * N];
        for (int j = 0; j < N; j++) {
            for (int i = 0; i < N; i++) {
                int x = px - R + i, z = pz - R + j, k = j * N + i;
                if (!mc.level.hasChunk(x >> 4, z >> 4)) { cells[k] = 0; h[k] = Integer.MIN_VALUE; continue; }
                int y;
                BlockState st;
                if (roof) {
                    // under a ceiling: the first floor below the player
                    y = py + 2;
                    st = null;
                    for (int d = 0; d < 40; d++, y--) {
                        p.set(x, y, z);
                        BlockState s = mc.level.getBlockState(p);
                        if (!s.isAir()) { st = s; break; }
                    }
                    if (st == null) { cells[k] = 0xFF101010; h[k] = y; continue; }
                } else {
                    y = mc.level.getHeight(Heightmap.Types.WORLD_SURFACE, x, z) - 1;
                    p.set(x, y, z);
                    st = mc.level.getBlockState(p);
                }
                int c = 0;
                try { c = st.getMapColor(mc.level, p).col; } catch (Throwable ignored) {}
                if (c == 0 || st.isAir()) c = 0x202020;
                cells[k] = 0xFF000000 | c;
                h[k] = y;
            }
        }
        // shade by height so hills read as hills (like a vanilla map)
        for (int j = 1; j < N; j++)
            for (int i = 0; i < N; i++) {
                int k = j * N + i, up = (j - 1) * N + i;
                if (h[k] == Integer.MIN_VALUE || h[up] == Integer.MIN_VALUE) continue;
                float f = h[k] > h[up] ? 1.12f : h[k] < h[up] ? 0.84f : 1f;
                if (f != 1f) cells[k] = shade(cells[k], f);
            }
        cx0 = px;
        cz0 = pz;
    }

    private static int shade(int c, float f) {
        int r = Math.min(255, (int) (((c >> 16) & 255) * f)), g = Math.min(255, (int) (((c >> 8) & 255) * f)), b = Math.min(255, (int) ((c & 255) * f));
        return 0xFF000000 | (r << 16) | (g << 8) | b;
    }

    /** Draws the minimap at (0,0) of the current transform; returns its size. */
    static int[] drawMinimap(GG g, boolean bg, int accent) {
        Minecraft mc = Minecraft.getInstance();
        int cs = 2, size = N * cs, pad = 3, w = size + pad * 2, h = size + pad * 2 + 11;
        g.fill(0, 0, w, h, bg ? 0xB00B0F1A : 0x600B0F1A);
        g.fill(0, 0, w, 1, 0x40FFFFFF);
        if (mc.player == null) return new int[]{w, h};
        if (sampledAt == 0 || ValticHud.editingNow) sample();
        // terrain, merging runs of the same colour into one rectangle
        for (int j = 0; j < N; j++) {
            int i = 0;
            while (i < N) {
                int c = cells[j * N + i], e = i + 1;
                while (e < N && cells[j * N + e] == c) e++;
                if (c != 0) g.fill(pad + i * cs, pad + j * cs, pad + e * cs, pad + (j + 1) * cs, c);
                i = e;
            }
        }
        // waypoints
        String d = dim();
        for (Waypoint wp : here()) {
            if (!wp.show || !d.equals(wp.dim)) continue;
            double dx = wp.x + 0.5 - mc.player.getX(), dz = wp.z + 0.5 - mc.player.getZ();
            double m = Math.max(Math.abs(dx), Math.abs(dz));
            if (m > R - 1) { dx = dx / m * (R - 1); dz = dz / m * (R - 1); }
            int x = pad + size / 2 + (int) Math.round(dx * cs), y = pad + size / 2 + (int) Math.round(dz * cs);
            g.fill(x - 2, y - 2, x + 3, y + 3, 0xFF000000);
            g.fill(x - 1, y - 1, x + 2, y + 2, COLORS[Math.floorMod(wp.color, COLORS.length)]);
        }
        // the player: white dot with a nose pointing where you look (north is up)
        int c = pad + size / 2;
        double yaw = Math.toRadians(mc.player.getYRot());
        double fx = -Math.sin(yaw), fz = Math.cos(yaw);
        for (int s = 2; s <= 5; s++) {
            int x = c + (int) Math.round(fx * s), y = c + (int) Math.round(fz * s);
            g.fill(x - 1, y - 1, x + 1, y + 1, 0xFFFFFFFF);
        }
        g.fill(c - 2, c - 2, c + 2, c + 2, 0xFF000000);
        g.fill(c - 1, c - 1, c + 1, c + 1, 0xFFFFFFFF);
        ValticHud.text(g, "N", pad + size / 2 - 2, pad + 1, 0xFFFFFFFF, true);
        String xyz = mc.player.getBlockX() + ", " + mc.player.getBlockY() + ", " + mc.player.getBlockZ();
        ValticHud.text(g, xyz, (w - mc.font.width(xyz)) / 2, size + pad + 2, accent, true);
        return new int[]{w, h};
    }

    // ---------------------------------------------------------------- markers at the top of the screen
    static void drawMarkers(GG g) {
        Minecraft mc = Minecraft.getInstance();
        if (mc.player == null) return;
        int sw = ValticHud.guiW();
        long now = System.currentTimeMillis();
        if (flash != null && now - flashAt < 2500) {
            int fw = mc.font.width(flash) + 14, fx = (sw - fw) / 2, fy = ValticHud.guiH() / 2 + 24;
            g.fill(fx, fy, fx + fw, fy + 14, 0xD00B0F1A);
            g.fill(fx, fy, fx + 2, fy + 14, 0xFF3B66F5);
            ValticHud.text(g, flash, fx + 8, fy + 3, 0xFFFFFFFF, false);
        }
        if (!ValticHud.on("waypoints")) return;
        String d = dim();
        double yaw = mc.player.getYRot();
        int half = Math.min(140, sw / 3), cx = sw / 2, y = 22;
        for (Waypoint wp : here()) {
            if (!wp.show || !d.equals(wp.dim)) continue;
            double dx = wp.x + 0.5 - mc.player.getX(), dz = wp.z + 0.5 - mc.player.getZ();
            double bearing = Math.toDegrees(Math.atan2(-dx, dz));
            double rel = ((bearing - yaw) % 360 + 540) % 360 - 180;
            if (Math.abs(rel) > 70) continue;
            int x = cx + (int) Math.round(rel / 70.0 * half);
            int col = COLORS[Math.floorMod(wp.color, COLORS.length)];
            g.fill(x - 3, y - 3, x + 4, y + 4, 0xFF000000);
            g.fill(x - 2, y - 2, x + 3, y + 3, col);
            int dist = (int) Math.round(distance(wp));
            String label = wp.name + "  " + (dist >= 1000 ? String.format("%.1fk", dist / 1000.0) : dist + "m");
            int lw = mc.font.width(label);
            if (Math.abs(rel) < 12) {   // looking at it: show the label
                g.fill(x - lw / 2 - 3, y + 6, x + lw / 2 + 3, y + 17, 0xA00B0F1A);
                ValticHud.text(g, label, x - lw / 2, y + 8, col, false);
            }
        }
    }
}
