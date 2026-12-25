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
    // Xaero-style: a square map that turns with you (your arrow always points up), compass letters
    // round the edge, dots for nearby players and mobs, waypoint markers, coordinates underneath.
    static final int VIEW = 32;                 // blocks from the centre to the edge of the map
    static final int R = 46;                    // sampled radius (covers the corners when turned)
    static final int N = R * 2 + 1;
    private static final int[] cells = new int[N * N];
    private static long sampledAt;
    private static int cx0, cz0;
    private static boolean sampledOnce;

    static void tick(long now) {
        if (!ValticHud.on("minimap") || now - sampledAt < 250) return;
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
                    y = py + 2;
                    st = null;
                    for (int d = 0; d < 40; d++, y--) {
                        p.set(x, y, z);
                        BlockState s2 = mc.level.getBlockState(p);
                        if (!s2.isAir()) { st = s2; break; }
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
                // water: darker the deeper it is
                boolean water = false;
                try { water = !st.getFluidState().isEmpty(); } catch (Throwable ignored) {}
                if (water) {
                    int depth = 0;
                    for (int d = 1; d <= 12; d++) {
                        p.set(x, y - d, z);
                        BlockState b = mc.level.getBlockState(p);
                        boolean wet = false;
                        try { wet = !b.getFluidState().isEmpty(); } catch (Throwable ignored) {}
                        if (!wet) break;
                        depth = d;
                    }
                    c = 0xFF000000 | shade(c, 1.08f - depth * 0.045f);
                }
                cells[k] = 0xFF000000 | c;
                h[k] = y;
            }
        }
        // shade by height (light from the north-west) so hills read as hills
        int[] out = cells.clone();
        for (int j = 1; j < N; j++)
            for (int i = 1; i < N; i++) {
                int k = j * N + i, nw = (j - 1) * N + i - 1;
                if (h[k] == Integer.MIN_VALUE || h[nw] == Integer.MIN_VALUE || out[k] == 0) continue;
                int dh = h[k] - h[nw];
                float f = dh > 0 ? Math.min(1.25f, 1f + dh * 0.08f) : dh < 0 ? Math.max(0.7f, 1f + dh * 0.08f) : 1f;
                if (f != 1f) out[k] = shade(out[k], f);
            }
        System.arraycopy(out, 0, cells, 0, cells.length);
        cx0 = px;
        cz0 = pz;
        sampledOnce = true;
    }

    private static int shade(int c, float f) {
        int r = Math.min(255, (int) (((c >> 16) & 255) * f)), g = Math.min(255, (int) (((c >> 8) & 255) * f)), b = Math.min(255, (int) ((c & 255) * f));
        return 0xFF000000 | (r << 16) | (g << 8) | b;
    }

    /** Terrain colour at a world offset from the last sample centre (0 = unknown). */
    private static int at(double wx, double wz) {
        int i = (int) Math.floor(wx) - cx0 + R, j = (int) Math.floor(wz) - cz0 + R;
        if (i < 0 || j < 0 || i >= N || j >= N) return 0;
        return cells[j * N + i];
    }

    /** Draws the minimap at (0,0) of the current transform; returns its size. */
    static int[] drawMinimap(GG g, boolean bg, int accent) {
        Minecraft mc = Minecraft.getInstance();
        int cells2 = 64, cs = 2, size = cells2 * cs, frame = 2, w = size + frame * 2, h = size + frame * 2 + 12;
        // frame like Xaero's: dark border, thin light edge
        g.fill(0, 0, w, size + frame * 2, 0xFF0B0F1A);
        g.fill(1, 1, w - 1, size + frame * 2 - 1, 0xFF262C3D);
        g.fill(frame, frame, frame + size, frame + size, 0xFF0F131D);
        if (mc.player == null) return new int[]{w, h};
        if (!sampledOnce || ValticHud.editingNow) sample();
        double yaw = Math.toRadians(mc.player.getYRot());
        // screen up = the way you face: world = player + R(yaw) * screen
        double cos = Math.cos(yaw), sin = Math.sin(yaw);
        double ppx = mc.player.getX(), ppz = mc.player.getZ();
        double scale = (double) VIEW / (cells2 / 2.0);  // blocks per cell
        for (int j = 0; j < cells2; j++) {
            double sy = (j - cells2 / 2.0 + 0.5) * scale;
            int runStart = 0, prev = -1;
            for (int i = 0; i <= cells2; i++) {
                int c = -2;
                if (i < cells2) {
                    double sx = (i - cells2 / 2.0 + 0.5) * scale;
                    // screen x right, screen y down; facing direction is screen up
                    double wx = ppx - (sx * cos - sy * sin);
                    double wz = ppz - (sx * sin + sy * cos);
                    c = at(wx, wz);
                }
                if (c != prev) {
                    if (prev != -1 && prev != 0 && i > runStart)
                        g.fill(frame + runStart * cs, frame + j * cs, frame + i * cs, frame + (j + 1) * cs, prev);
                    prev = c;
                    runStart = i;
                }
            }
        }
        int cx = frame + size / 2, cy = frame + size / 2;
        // dots: nearby players and mobs
        try {
            net.minecraft.world.phys.AABB box = mc.player.getBoundingBox().inflate(VIEW * 1.45, 32, VIEW * 1.45);
            for (net.minecraft.world.entity.Entity e : mc.level.getEntities(mc.player, box)) {
                int col;
                if (e instanceof net.minecraft.world.entity.player.Player) col = 0xFFFFFFFF;
                else if (e instanceof net.minecraft.world.entity.Mob)
                    col = e.getType().getCategory() == net.minecraft.world.entity.MobCategory.MONSTER ? 0xFFFF4A4A : 0xFFFFD54A;
                else continue;
                int[] sp = toScreen(e.getX() - ppx, e.getZ() - ppz, cos, sin, scale, cs);
                int x = cx + sp[0], y = cy + sp[1];
                if (Math.abs(sp[0]) > size / 2 - 2 || Math.abs(sp[1]) > size / 2 - 2) continue;
                g.fill(x - 2, y - 2, x + 2, y + 2, 0xFF000000);
                g.fill(x - 1, y - 1, x + 1, y + 1, col);
            }
        } catch (Throwable ignored) {
        }
        // waypoints (clamped to the edge when far away)
        String d = dim();
        for (Waypoint wp : here()) {
            if (!wp.show || !d.equals(wp.dim)) continue;
            int[] sp = toScreen(wp.x + 0.5 - ppx, wp.z + 0.5 - ppz, cos, sin, scale, cs);
            double m = Math.max(Math.abs(sp[0]), Math.abs(sp[1])), lim = size / 2.0 - 5;
            int sx = sp[0], sy = sp[1];
            if (m > lim) { sx = (int) Math.round(sp[0] / m * lim); sy = (int) Math.round(sp[1] / m * lim); }
            int x = cx + sx, y = cy + sy, col = COLORS[Math.floorMod(wp.color, COLORS.length)];
            g.fill(x - 4, y - 4, x + 5, y + 5, 0xFF000000);
            g.fill(x - 3, y - 3, x + 4, y + 4, col);
            String ini = wp.name == null || wp.name.isEmpty() ? "?" : wp.name.substring(0, 1).toUpperCase(java.util.Locale.ROOT);
            ValticHud.text(g, ini, x - mc.font.width(ini) / 2 + 1, y - 3, 0xFF000000, false);
        }
        // compass letters round the edge, turning with the map
        String[] L = {"N", "E", "S", "W"};
        double[] wdx = {0, 1, 0, -1}, wdz = {-1, 0, 1, 0};
        for (int k = 0; k < 4; k++) {
            int[] sp = toScreen(wdx[k] * 1000, wdz[k] * 1000, cos, sin, scale, cs);
            double m = Math.max(Math.abs(sp[0]), Math.abs(sp[1])), lim = size / 2.0 - 6;
            int x = cx + (int) Math.round(sp[0] / m * lim), y = cy + (int) Math.round(sp[1] / m * lim);
            int lw = mc.font.width(L[k]);
            g.fill(x - lw / 2 - 2, y - 5, x + lw / 2 + 3, y + 5, 0xC00B0F1A);
            ValticHud.text(g, L[k], x - lw / 2 + 1, y - 4, k == 0 ? 0xFFFF6B6B : 0xFFFFFFFF, false);
        }
        // the player: arrow pointing up
        for (int r = 0; r < 7; r++) {
            int half = r / 2;
            g.fill(cx - half - 1, cy - 4 + r, cx + half + 2, cy - 3 + r, 0xFF000000);
        }
        for (int r = 0; r < 5; r++) {
            int half = r / 2;
            g.fill(cx - half, cy - 3 + r, cx + half + 1, cy - 2 + r, 0xFFFFFFFF);
        }
        // coordinates under the map
        String xyz = mc.player.getBlockX() + ", " + mc.player.getBlockY() + ", " + mc.player.getBlockZ();
        int ty = size + frame * 2 + 2;
        ValticHud.text(g, xyz, (w - mc.font.width(xyz)) / 2, ty, accent, true);
        return new int[]{w, h};
    }

    /** World offset (dx, dz) to a screen offset on the turning map. */
    private static int[] toScreen(double dx, double dz, double cos, double sin, double scale, int cs) {
        // inverse of world = player - R * screen
        double sx = -(dx * cos + dz * sin), sy = -(-dx * sin + dz * cos);
        return new int[]{(int) Math.round(sx / scale * cs), (int) Math.round(sy / scale * cs)};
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
