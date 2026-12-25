package gg.valtic.menu;

// Valtic HUD: FPS, keystrokes, CPS, armour, potions, item counter, combo, reach, coordinates,
// compass, ping, server, clock, playtime, speed, saturation, memory and voice, drawn by the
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
import net.minecraft.network.chat.Component;
import net.minecraft.network.chat.MutableComponent;
import net.minecraft.world.effect.MobEffectInstance;
import net.minecraft.world.item.Items;
import net.minecraft.world.phys.EntityHitResult;
import net.minecraft.world.phys.HitResult;
import net.minecraft.world.entity.EquipmentSlot;
import net.minecraft.world.item.ItemStack;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.lang.reflect.Field;
import java.lang.reflect.Modifier;
import java.net.http.HttpResponse;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.Set;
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
        // zoom settings (Zoomify-style)
        public float zoom = 4f;
        public boolean smooth = true, scroll = true, slowAim = true, toggle;

        Mod() {}

        Mod(boolean on, float x, float y) {
            this.on = on;
            this.x = x;
            this.y = y;
        }
    }

    // id, name, category, what it does. HUD elements can be moved and styled; the rest are switches.
    public static final String[][] LIST = {
            {"fps", "FPS", "HUD", "Frames per second"},
            {"keys", "Keystrokes", "PvP", "WASD, mouse and space"},
            {"cps", "CPS", "PvP", "Clicks per second"},
            {"armour", "Armour Status", "PvP", "Armour durability"},
            {"potions", "Potion Effects", "PvP", "Active effects and time"},
            {"items", "Item Counter", "PvP", "Arrows, pearls, gaps, totems"},
            {"combo", "Combo Counter", "PvP", "Hits in a row"},
            {"reach", "Reach Display", "PvP", "Distance of your last hit"},
            {"coords", "Coordinates", "HUD", "X Y Z and facing"},
            {"direction", "Direction HUD", "HUD", "Compass bar"},
            {"ping", "Ping", "HUD", "Server latency"},
            {"server", "Server Address", "HUD", "Which server you're on"},
            {"clock", "Clock", "HUD", "Real time"},
            {"playtime", "Playtime", "HUD", "Time this session"},
            {"speed", "Speed", "HUD", "Blocks per second"},
            {"food", "Saturation", "HUD", "Hunger and saturation"},
            {"memory", "Memory Usage", "HUD", "RAM the game is using"},
            {"minimap", "Minimap", "HUD", "Map of what's around you"},
            {"sprint", "Toggle Sprint", "Utility", "Always sprint when moving"},
            {"zoom", "Zoom", "Utility", "Smooth zoom, scroll to zoom further"},
            {"bright", "Fullbright", "Utility", "See in the dark"},
            {"badges", "Valtic Badges", "Utility", "V next to Valtic players in Tab"},
            {"waypoints", "Waypoint Markers", "Utility", "Waypoints at the top of your screen"},
            {"wavycape", "Wavy Capes", "Utility", "Capes ripple like cloth"},
            {"voicechat", "Valtic Voice", "Voice", "Proximity chat with Valtic players"},
            {"mic", "Microphone", "Voice", "Mute or unmute yourself"},
            {"ptt", "Push to Talk", "Voice", "Only send your voice while a key is held"},
            {"voice", "Voice HUD", "Voice", "Shows voice status on screen"},
    };
    public static final String[] IDS = new String[LIST.length];
    public static final String[] NAMES = new String[LIST.length];
    static {
        for (int i = 0; i < LIST.length; i++) { IDS[i] = LIST[i][0]; NAMES[i] = LIST[i][1]; }
    }
    static final Set<String> SWITCHES = new HashSet<>(java.util.Arrays.asList("sprint", "zoom", "bright", "badges", "voicechat", "mic", "ptt", "waypoints", "wavycape"));

    public static boolean isHud(String id) { return !SWITCHES.contains(id); }

    static String[] info(String id) {
        for (String[] r : LIST) if (r[0].equals(id)) return r;
        return new String[]{id, id, "", ""};
    }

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
        m.put("potions", new Mod(false, 0.006f, 0.34f));
        m.put("items", new Mod(false, 0.85f, 0.75f));
        m.put("combo", new Mod(false, 0.45f, 0.60f));
        m.put("reach", new Mod(false, 0.45f, 0.65f));
        m.put("direction", new Mod(false, 0.42f, 0.01f));
        m.put("server", new Mod(false, 0.006f, 0.48f));
        m.put("playtime", new Mod(false, 0.93f, 0.06f));
        m.put("food", new Mod(false, 0.006f, 0.53f));
        m.put("memory", new Mod(false, 0.93f, 0.11f));
        m.put("voice", new Mod(true, 0.006f, 0.92f));
        m.put("minimap", new Mod(false, 0.86f, 0.17f));
        for (String id : new String[]{"sprint", "zoom", "bright", "voicechat", "mic", "ptt"}) m.put(id, new Mod(false, 0, 0));
        m.put("badges", new Mod(true, 0, 0));
        m.put("waypoints", new Mod(true, 0, 0));
        m.put("wavycape", new Mod(true, 0, 0));
        return m;
    }

    // ------------------------------------------------------------ saving + profiles
    // Shared by every version and instance: %APPDATA%/ValticLauncher/hud/<profile>.json
    private static File dir() {
        String app = System.getenv("APPDATA");
        File d = app != null ? new File(app, "ValticLauncher/hud") : new File(Minecraft.getInstance().gameDirectory, "config/valtic-hud");
        d.mkdirs();
        return d;
    }

    private static String current = null;

    public static String profile() {
        if (current == null) {
            current = "Default";
            try {
                File c = new File(dir(), "current.txt");
                if (c.exists()) {
                    String n = new String(Files.readAllBytes(c.toPath()), StandardCharsets.UTF_8).trim();
                    if (!n.isEmpty() && new File(dir(), n + ".json").exists()) current = n;
                }
            } catch (Throwable ignored) {
            }
        }
        return current;
    }

    public static List<String> profiles() {
        List<String> out = new ArrayList<>();
        File[] fs = dir().listFiles((d, n) -> n.endsWith(".json"));
        if (fs != null) for (File f : fs) out.add(f.getName().substring(0, f.getName().length() - 5));
        if (!out.contains(profile())) out.add(profile());
        java.util.Collections.sort(out, (a, b) -> a.equals("Default") ? -1 : b.equals("Default") ? 1 : a.compareToIgnoreCase(b));
        return out;
    }

    private static File file() { return new File(dir(), profile() + ".json"); }

    private static void setCurrent(String n) {
        current = n;
        try { Files.write(new File(dir(), "current.txt").toPath(), n.getBytes(StandardCharsets.UTF_8)); } catch (Throwable ignored) {}
    }

    /** Switches to the next profile in the list. */
    public static void nextProfile() {
        save();
        List<String> ps = profiles();
        int i = ps.indexOf(profile());
        setCurrent(ps.get((i + 1) % ps.size()));
        loaded = false;
        load();
    }

    /** Makes a new profile, starting as a copy of the current one, and switches to it. */
    public static void newProfile() {
        save();
        int n = 2;
        while (new File(dir(), "Profile " + n + ".json").exists()) n++;
        setCurrent("Profile " + n);
        save();
    }

    /** Deletes the current profile (Default can't be deleted) and goes back to the first one. */
    public static void deleteProfile() {
        if (profile().equals("Default")) return;
        new File(dir(), profile() + ".json").delete();
        setCurrent("Default");
        loaded = false;
        load();
    }

    public static void load() {
        if (loaded) return;
        loaded = true;
        try {
            File f = file();
            if (!f.exists() && profile().equals("Default")) {
                // older versions kept it in this game folder's config
                File old = new File(Minecraft.getInstance().gameDirectory, "config/valtic-hud.json");
                if (old.exists()) f = old;
            }
            if (!f.exists()) { mods = defaults(); return; }
            Map<String, Mod> got = new Gson().fromJson(new String(Files.readAllBytes(f.toPath()), StandardCharsets.UTF_8),
                    new com.google.gson.reflect.TypeToken<LinkedHashMap<String, Mod>>() {}.getType());
            Map<String, Mod> d = defaults();
            if (got != null) for (String id : IDS) if (got.containsKey(id) && got.get(id) != null) d.put(id, got.get(id));
            mods = d;
        } catch (Throwable e) {
            MenuClient.logOnce("hud load", e);
        }
    }

    public static void save() {
        try {
            Files.write(file().toPath(), new GsonBuilder().setPrettyPrinting().create().toJson(mods).getBytes(StandardCharsets.UTF_8));
        } catch (Throwable e) {
            MenuClient.logOnce("hud save", e);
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
        if (now - fpsAt >= 250) {
            // Minecraft's own frame counter (what F3 shows): the HUD isn't redrawn every frame on newer versions
            fps = Minecraft.getInstance().getFps();
            frames = 0;
            fpsAt = now;
        }
        boolean l = ValticScreen.mouseDown(0), r = ValticScreen.mouseDown(1);
        Minecraft mc0 = Minecraft.getInstance();
        if (l && !wasL) {
            clicksL[nL++ & 63] = now;
            try {
                HitResult hr = mc0.hitResult;
                if (screen() == null && mc0.player != null && hr instanceof EntityHitResult) {
                    reach = mc0.player.getEyePosition().distanceTo(hr.getLocation());
                    reachAt = now;
                    combo = now - comboAt > 3000 ? 1 : combo + 1;
                    comboAt = now;
                }
            } catch (Throwable ignored) {
            }
        }
        try {
            if (mc0.player != null) {
                int ht = mc0.player.hurtTime;
                if (ht > 0 && lastHurt == 0) combo = 0;
                lastHurt = ht;
            }
        } catch (Throwable ignored) {
        }
        features(now);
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

    private static double reach;
    private static long reachAt, comboAt, sessionStart = System.currentTimeMillis();
    private static int combo, lastHurt;

    // ------------------------------------------------------------ switches (toggle sprint, zoom, fullbright, badges)
    private static boolean zooming, brightSet, zoomOn, zoomKeyHeld;
    private static double zoomFactor = 1, zoomAmt = 4;
    private static long zoomAt;
    private static int zoomSlot = -1;
    private static Object sensOrig;

    /** Zoomify-style zoom: smooth in/out, scroll wheel zooms further, slower aim while zoomed, hold or toggle. */
    private static void zoomTick(Minecraft mc) {
        Mod z = mods.get("zoom");
        if (z == null) return;
        boolean keyNow = on("zoom") && screen() == null && mc.player != null && ValticScreen.keyDown(key("zoom"));
        if (z.toggle) { if (keyNow && !zoomKeyHeld) zoomOn = !zoomOn; } else zoomOn = keyNow;
        zoomKeyHeld = keyNow;
        if (!on("zoom") || mc.player == null) zoomOn = false;

        if (zoomOn && !zooming) {
            sensOrig = mc.options.sensitivity().get();
            zoomAmt = Math.max(1.5, z.zoom);
            zoomSlot = selectedSlot(mc);
            zooming = true;
        }
        if (!zooming) return;

        // scroll wheel while zoomed: Minecraft turns it into a hotbar change, so read that and undo it
        if (zoomOn && z.scroll) {
            int s = selectedSlot(mc);
            if (zoomSlot >= 0 && s >= 0 && s != zoomSlot) {
                int d = s - zoomSlot;
                if (d > 4) d -= 9;
                if (d < -4) d += 9;
                zoomAmt = Math.max(1.5, Math.min(50, zoomAmt * Math.pow(1.25, -d)));
                setSelectedSlot(mc, zoomSlot);
            } else if (s >= 0) zoomSlot = s;
        }

        zoomTarget = zoomOn ? zoomAmt : 1;
        zoomSmooth = z.smooth;
        // if this version's FOV hook isn't firing, zoom by changing the FOV setting instead
        boolean noHook = System.currentTimeMillis() - fovHookAt > 1500;
        if (noHook) {
            double f = zoomScale();
            try {
                if (fovOrig == null) fovOrig = mc.options.fov().get();
                int base = fovOrig instanceof Integer ? (Integer) fovOrig : 70;
                setRaw(mc.options.fov(), Integer.valueOf((int) Math.max(1, Math.round(base / f))));
            } catch (Throwable ignored) {
            }
        }
        if (!zoomOn && Math.abs(zoomFactor - 1) < 0.01) {
            if (fovOrig != null) { try { setRaw(mc.options.fov(), fovOrig); } catch (Throwable ignored) {} fovOrig = null; }
            if (sensOrig != null) setRaw(mc.options.sensitivity(), sensOrig);
            zoomFactor = 1;
            zoomAt = 0;
            zooming = false;
            return;
        }
        if (sensOrig instanceof Double) {
            double sens = z.slowAim ? (Double) sensOrig * Math.pow(1 / zoomFactor, 0.4) : (Double) sensOrig;
            setRaw(mc.options.sensitivity(), Double.valueOf(sens));
        }
    }

    /** Set by the FOV mixin every time the game asks for the field of view. */
    public static volatile long fovHookAt;
    /** Set when NeoForge's FOV event zoomed this frame (so the mixins don't zoom twice). */
    public static volatile long fovEventAt;

    public static boolean fovEventFresh() { return System.nanoTime() - fovEventAt < 200_000_000L; }

    /** NeoForge's ComputeFov event: zoom the FOV there (works on every NeoForge version). */
    public static double fovFromEvent(double fov) {
        fovEventAt = System.nanoTime();
        fovHookAt = System.currentTimeMillis();
        double z = zoomScale();
        return z != 1 ? fov / z : fov;
    }

    private static boolean zoomScrollOn() {
        Mod z = mods.get("zoom");
        return zooming && zoomOn && z != null && z.scroll;
    }

    /** One wheel notch while zoomed (d = -1 up, +1 down). True = swallow it (don't move the hotbar). */
    public static boolean zoomScroll(int d) {
        if (!zoomScrollOn()) return false;
        zoomAmt = Math.max(1.5, Math.min(50, zoomAmt * Math.pow(1.25, -d)));
        return true;
    }

    /** The game wants to change hotbar slot while zoomed: treat a wheel-sized step as zoom. */
    public static boolean zoomScrollTo(int s) {
        if (!zoomScrollOn() || zoomSlot < 0 || s == zoomSlot) return false;
        int d = s - zoomSlot;
        if (d > 4) d -= 9;
        if (d < -4) d += 9;
        if (Math.abs(d) != 1) return false;   // number keys still pick a slot
        return zoomScroll(d);
    }

    private static volatile double zoomTarget = 1;
    private static volatile boolean zoomSmooth = true;

    /**
     * How much to divide the field of view by, eased every rendered frame (called from the
     * FOV mixin), so zoom glides at full frame rate instead of stepping by whole degrees.
     */
    public static double zoomScale() {
        if (!zooming && zoomFactor == 1) return 1;
        long now = System.nanoTime();
        double dt = zoomAt == 0 ? 0.016 : Math.min(0.1, (now - zoomAt) / 1e9);
        zoomAt = now;
        double t = zoomTarget;
        if (zoomSmooth) {
            // ease in log space so 2x->4x feels the same as 10x->20x
            double a = Math.log(zoomFactor), b = Math.log(t);
            zoomFactor = Math.exp(a + (b - a) * (1 - Math.exp(-dt * 14)));
        } else zoomFactor = t;
        return zoomFactor;
    }

    private static int selectedSlot(Minecraft mc) {
        try {
//#if MC>=12105
            return mc.player.getInventory().getSelectedSlot();
//#else
            return mc.player.getInventory().selected;
//#endif
        } catch (Throwable t) {
            return -1;
        }
    }

    private static void setSelectedSlot(Minecraft mc, int s) {
        try {
//#if MC>=12105
            mc.player.getInventory().setSelectedSlot(s);
//#else
            mc.player.getInventory().selected = s;
//#endif
        } catch (Throwable ignored) {
        }
    }
    private static Object fovOrig, gammaOrig;
    private static long badgeAt, playersAt, tabAt;
    private static volatile Set<String> valticNames = new HashSet<>();

    /** Wavy capes (WavyCapeMixin): on unless switched off. */
    public static boolean wavyCapes() { Mod m = mods.get("wavycape"); return m == null || m.on; }

    static boolean on(String id) {
        Mod m = mods.get(id);
        return m != null && m.on;
    }

    /** Sets an option's value directly (lets zoom go past 30 FOV and fullbright past 100%). */
    private static void setRaw(Object opt, Object v) {
        try {
            for (Class<?> c = opt.getClass(); c != null; c = c.getSuperclass())
                for (Field f : c.getDeclaredFields())
                    if (f.getType() == Object.class && !Modifier.isStatic(f.getModifiers()) && !Modifier.isFinal(f.getModifiers())) {
                        f.setAccessible(true);
                        f.set(opt, v);
                        return;
                    }
        } catch (Throwable ignored) {
        }
    }

    private static void features(long now) {
        Minecraft mc = Minecraft.getInstance();
        try {
            if (mc.player != null && on("sprint") && mc.options.keyUp.isDown() && !mc.player.isShiftKeyDown()
                    && !mc.player.isUsingItem() && !mc.player.isSprinting()
                    && (mc.player.getFoodData().getFoodLevel() > 6 || mc.player.getAbilities().mayfly))
                mc.player.setSprinting(true);
        } catch (Throwable ignored) {
        }
        try {
            zoomTick(mc);
        } catch (Throwable ignored) {
        }
        try {
            if (on("bright") && !brightSet) {
                gammaOrig = mc.options.gamma().get();
                setRaw(mc.options.gamma(), Double.valueOf(15.0));
                brightSet = true;
            } else if (!on("bright") && brightSet) {
                setRaw(mc.options.gamma(), gammaOrig);
                brightSet = false;
            }
        } catch (Throwable ignored) {
        }
        if (now - badgeAt > 1000) {
            badgeAt = now;
            badges(now);
        }
        VoiceState.poll();
        Notices.poll();
        Pos.send(now);
        ValticCapes.tick(now);
        try { ValticMap.tick(now); } catch (Throwable ignored) {}
    }

    // ------------------------------------------------------------ position for Valtic Voice and the V badges
    static final class Pos {
        private static long at;
        private static volatile boolean busy;

        static void send(long now) {
            Minecraft mc = Minecraft.getInstance();
            if (now - at < 500 || busy || mc.player == null || mc.level == null || !Bridge.available()) return;
            at = now;
            net.minecraft.client.multiplayer.ServerData sd = mc.getCurrentServer();
            if (sd == null || mc.isLocalServer()) return;
            String srv = sd.ip.trim().toLowerCase();
            if (srv.endsWith(":25565")) srv = srv.substring(0, srv.length() - 6);
            String q = "/pos?srv=" + enc(srv) + "&dim=" + enc(String.valueOf(mc.level.dimension()))
                    + "&x=" + mc.player.getX() + "&y=" + mc.player.getY() + "&z=" + mc.player.getZ()
                    + "&yaw=" + mc.player.getYRot();
            busy = true;
            Thread t = new Thread(() -> { try { Bridge.get(q); } catch (Throwable ignored) {} finally { busy = false; } }, "valtic-pos");
            t.setDaemon(true);
            t.start();
        }

        static String enc(String s) { return java.net.URLEncoder.encode(s, java.nio.charset.StandardCharsets.UTF_8); }
    }

    // ------------------------------------------------------------ notifications (messages, calls, friend requests)
    static final class Notice { int id; String kind, title, sub; transient long shownAt; }
    static final class NoticeList { int last; List<Notice> items; }

    static final class Notices {
        static final List<Notice> showing = new java.util.concurrent.CopyOnWriteArrayList<>();
        private static volatile int lastId = -1;
        private static long at;

        static void poll() {
            long now = System.currentTimeMillis();
            if (now - at < 2000 || !Bridge.available()) return;
            at = now;
            Thread t = new Thread(() -> {
                HttpResponse<String> r = Bridge.get("/notify?after=" + Math.max(0, lastId));
                if (r == null || r.statusCode() != 200) return;
                try {
                    NoticeList l = new Gson().fromJson(r.body(), NoticeList.class);
                    if (l == null) return;
                    if (lastId >= 0 && l.items != null) {
                        for (Notice n : l.items) {
                            n.shownAt = System.currentTimeMillis();
                            showing.add(n);
                        }
                    }
                    lastId = l.last;   // the first answer only sets where we are, so old ones don't pop up
                } catch (Throwable ignored) {
                }
            }, "valtic-notify");
            t.setDaemon(true);
            t.start();
        }

        static void draw(GG g) {
            if (showing.isEmpty()) return;
            long now = System.currentTimeMillis();
            int sw = guiW(), y = 30;
            for (Notice n : showing) {
                long life = "call".equals(n.kind) ? 12000 : 6000;
                long age = now - n.shownAt;
                if (age > life) { showing.remove(n); continue; }
                float in = Math.min(1f, age / 250f), out = Math.min(1f, (life - age) / 300f);
                float k = Math.min(in, out);
                int w = 180, h = 30;
                int x = sw - 6 - (int) (w * (1 - (1 - k) * (1 - k)) );
                int bar = "call".equals(n.kind) ? 0xFF4ADE80 : "friend".equals(n.kind) ? 0xFFFFC857 : 0xFF3B66F5;
                g.fill(x, y, x + w, y + h, 0xE60B0F1A);
                g.fill(x, y, x + 3, y + h, bar);
                g.fill(x, y, x + w, y + 1, 0x30FFFFFF);
                String head = "call".equals(n.kind) ? "Incoming call" : "friend".equals(n.kind) ? "Friend request" : "Message";
                text(g, head, x + 9, y + 4, 0xFF8892AE, false);
                String line = n.title + " " + n.sub;
                Minecraft mc = Minecraft.getInstance();
                while (line.length() > 4 && mc.font.width(line) > w - 16) line = line.substring(0, line.length() - 4) + "...";
                text(g, line, x + 9, y + 16, 0xFFFFFFFF, false);
                if ("call".equals(n.kind) && (now / 500) % 2 == 0) g.fill(x + w - 10, y + 6, x + w - 5, y + 11, 0xFF4ADE80);
                y += h + 6;
            }
        }
    }

    // ------------------------------------------------------------ hotkeys (Right Shift > Hotkeys)
    /** {id, label, default glfw key, default SDL scancode, default name} */
    static final Object[][] HOTKEYS = {
            {"menu", "Open Valtic menu", 344, 229, "R-SHIFT"},
            {"mute", "Mute voice chat", 86, 25, "V"},
            {"zoom", "Zoom", 67, 6, "C"},
            {"ptt", "Push to talk (hold)", 66, 5, "B"},
            {"waypoint", "Add waypoint here", 78, 17, "N"},
    };
    static final Map<String, int[]> keys = new LinkedHashMap<>();
    static final Map<String, String> keyNames = new LinkedHashMap<>();

    /** The key for an action, as {glfw key, SDL scancode}. */
    public static int[] key(String id) {
        loadKeys();
        int[] k = keys.get(id);
        if (k != null) return k;
        for (Object[] h : HOTKEYS) if (h[0].equals(id)) return new int[]{(Integer) h[2], (Integer) h[3]};
        return new int[]{-1, -1};
    }

    public static String keyName(String id) {
        loadKeys();
        String n = keyNames.get(id);
        if (n != null) return n;
        for (Object[] h : HOTKEYS) if (h[0].equals(id)) return (String) h[4];
        return "?";
    }

    public static void setKey(String id, int glfw, int sdl, String name) {
        keys.put(id, new int[]{glfw, sdl});
        keyNames.put(id, name);
        saveKeys();
    }

    public static void resetKeys() { keys.clear(); keyNames.clear(); saveKeys(); }

    private static boolean keysLoaded;
    private static File keysFile() { return new File(dir(), "hotkeys.json"); }

    static final class KeyEntry { String id, name; int glfw, sdl; }

    private static void loadKeys() {
        if (keysLoaded) return;
        keysLoaded = true;
        try {
            File f = keysFile();
            if (!f.exists()) return;
            KeyEntry[] es = new Gson().fromJson(new String(java.nio.file.Files.readAllBytes(f.toPath()), java.nio.charset.StandardCharsets.UTF_8), KeyEntry[].class);
            if (es != null) for (KeyEntry e : es) if (e != null && e.id != null) { keys.put(e.id, new int[]{e.glfw, e.sdl}); keyNames.put(e.id, e.name); }
        } catch (Throwable ignored) {
        }
    }

    private static void saveKeys() {
        try {
            List<KeyEntry> out = new ArrayList<>();
            for (Map.Entry<String, int[]> e : keys.entrySet()) {
                KeyEntry k = new KeyEntry(); k.id = e.getKey(); k.glfw = e.getValue()[0]; k.sdl = e.getValue()[1]; k.name = keyNames.get(e.getKey());
                out.add(k);
            }
            File f = keysFile();
            f.getParentFile().mkdirs();
            java.nio.file.Files.write(f.toPath(), new Gson().toJson(out).getBytes(java.nio.charset.StandardCharsets.UTF_8));
        } catch (Throwable ignored) {
        }
    }

    static final String BADGE = "\uE9A1";
    static final String BADGE_OWNER = "\uE9A2";   // gold V: Valtic's owner

    static String badgeFor(String name) { return "Flymak".equalsIgnoreCase(name) ? BADGE_OWNER : BADGE; }
    static boolean hasBadge(Component c) { if (c == null) return false; String s = c.getString(); return s.startsWith(BADGE) || s.startsWith(BADGE_OWNER); }

    static String profName(com.mojang.authlib.GameProfile p) {
//#if MC>=12109
        return p.name();
//#else
        return p.getName();
//#endif
    }

    /** Puts the Valtic V next to everyone on this server who plays through Valtic. */
    private static void badges(long now) {
        Minecraft mc = Minecraft.getInstance();
        if (mc.getConnection() == null || mc.player == null) return;
        if (on("badges") && now - playersAt > 5000 && Bridge.available()) {
            playersAt = now;
            Thread t = new Thread(() -> {
                HttpResponse<String> r = Bridge.get("/valtic/players");
                if (r == null || r.statusCode() != 200) return;
                try {
                    Names n = new Gson().fromJson(r.body(), Names.class);
                    Set<String> s = new HashSet<>();
                    if (n != null && n.names != null) for (String x : n.names) s.add(x.toLowerCase());
                    valticNames = s;
                } catch (Throwable ignored) {
                }
            }, "valtic-players");
            t.setDaemon(true);
            t.start();
        }
        // tell the launcher who is actually in this world/lobby, so voice only links people who can see each other
        if (now - tabAt > 3000 && Bridge.available()) {
            tabAt = now;
            try {
                StringBuilder sb = new StringBuilder();
                for (PlayerInfo pi : mc.getConnection().getOnlinePlayers()) {
                    if (sb.length() > 6000) break;
                    if (sb.length() > 0) sb.append(',');
                    sb.append(profName(pi.getProfile()));
                }
                String q = "/voice/tab?names=" + java.net.URLEncoder.encode(sb.toString(), java.nio.charset.StandardCharsets.UTF_8);
                Thread t = new Thread(() -> Bridge.get(q), "valtic-tab");
                t.setDaemon(true);
                t.start();
            } catch (Throwable ignored) {
            }
        }
        try {
            String me = profName(mc.player.getGameProfile()).toLowerCase();
            Set<String> names = valticNames;
            boolean show = on("badges");
            for (PlayerInfo pi : mc.getConnection().getOnlinePlayers()) {
                String n = profName(pi.getProfile());
                Component cur = pi.getTabListDisplayName();
                boolean has = hasBadge(cur);
                boolean want = show && (n.toLowerCase().equals(me) || names.contains(n.toLowerCase()));
                if (want && !has) {
                    MutableComponent nc = Component.literal(badgeFor(n) + " ");
                    nc.append(cur != null ? cur : Component.literal(n));
                    pi.setTabListDisplayName(nc);
                } else if (!want && has && !cur.getSiblings().isEmpty()) {
                    Component inner = cur.getSiblings().get(0);
                    pi.setTabListDisplayName(inner.getString().equals(n) ? null : inner);
                }
            }
        } catch (Throwable ignored) {
        }
    }

    static final class Names { List<String> names; }

    /** The name above a Valtic player's head, with the V in front (before any rank). Null = leave it. */
    public static Component badged(com.mojang.authlib.GameProfile p, Component cur) {
        if (cur == null || p == null) return null;
        String s = cur.getString();
        if (s.startsWith(SPEAKING) || hasBadge(cur)) return null;
        Minecraft mc = Minecraft.getInstance();
        String n = profName(p).toLowerCase();
        boolean me = mc.player != null && profName(mc.player.getGameProfile()).equalsIgnoreCase(n);
        boolean badge = on("badges") && (me || valticNames.contains(n));
        boolean talk = talking(n, me);
        if (!badge && !talk) return null;
        String pre = (talk ? SPEAKING + " " : "") + (badge ? badgeFor(n) + " " : "");
        return Component.literal(pre).append(cur);
    }

    static final String SPEAKING = "\uE9A3";   // speaker icon over someone talking in Valtic Voice

    static boolean talking(String lowerName, boolean me) {
        VoiceState v = VoiceState.cur;
        if (v == null || !v.on) return false;
        if (me) return v.meTalking;
        if (v.talking != null) for (String t : v.talking) if (t.equalsIgnoreCase(lowerName)) return true;
        return false;
    }

    /** Valtic Voice state from the launcher. */
    static final class VoiceState {
        boolean on = true, muted, meTalking;
        int near;
        List<String> players, talking;
        Map<String, Integer> vols;
        static volatile VoiceState cur = new VoiceState();
        private static long at;

        static void poll() {
            long now = System.currentTimeMillis();
            if (now - at < 300 || busy || !Bridge.available()) return;   // fast enough for the talking icon
            at = now;
            busy = true;
            Thread t = new Thread(() -> {
                try { fetch(); } finally { busy = false; }
            }, "valtic-voice");
            t.setDaemon(true);
            t.start();
        }

        private static volatile boolean busy;

        private static void fetch() {
            {
                HttpResponse<String> r = Bridge.get("/voice/state");
                if (r == null || r.statusCode() != 200) return;
                try {
                    VoiceState v = new Gson().fromJson(r.body(), VoiceState.class);
                    if (v != null) cur = v;
                } catch (Throwable ignored) {
                }
            }
        }
    }

    static String roman(int n) {
        String[] r = {"", "", " II", " III", " IV", " V", " VI", " VII", " VIII", " IX", " X"};
        return n < r.length ? r[n] : " " + n;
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
        load();   // settings are on screen from the first frame, not only after opening Right Shift
        try { Notices.draw(g); } catch (Throwable ignored) {}
        Minecraft mc = Minecraft.getInstance();
        if (mc.player == null) return;
//#if MC<260100
        if (mc.options.hideGui) return;
//#endif
        if (screen() instanceof ValticHudScreen) return;   // the menu draws its own preview
        load();
        tick();
        drawAll(g, false, -1, -1, null);
        try { ValticMap.drawMarkers(g); } catch (Throwable ignored) {}
        try { ValticCross.draw(g); } catch (Throwable ignored) {}
    }

    static boolean editingNow;

    static void drawAll(GG g, boolean editing, int mx, int my, String selected) {
        editingNow = editing;
        int sw = guiW(), sh = guiH();
        for (String id : IDS) {
            if (!isHud(id)) continue;
            Mod m = mods.get(id);
            if (m == null || (!m.on && !editing)) continue;
            if (!m.on) continue;
            int x = Math.round(m.x * sw), y = Math.round(m.y * sh);
            // keep it on screen for this frame only: the saved spot stays the same, so going
            // out of fullscreen and back doesn't move your widgets
            int[] last = bounds.get(id);
            if (last != null) {
                if (x + last[2] > sw) x = Math.max(0, sw - last[2]);
                if (y + last[3] > sh) y = Math.max(0, sh - last[3]);
            }
            int[] wh = draw(g, id, m, x, y);
            int w = Math.round(wh[0] * m.scale), h = Math.round(wh[1] * m.scale);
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
                        g.fakeItem(st, 2, yy);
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
                case "potions": {
                    List<String> lines = new ArrayList<>();
                    if (mc.player != null) {
                        for (MobEffectInstance e : mc.player.getActiveEffects()) {
//#if MC>=12005
                            String nm = e.getEffect().value().getDisplayName().getString();
//#else
                            String nm = e.getEffect().getDisplayName().getString();
//#endif
                            int d = e.getDuration() / 20;
                            String tm = e.isInfiniteDuration() ? "**:**" : (d / 60) + ":" + String.format("%02d", d % 60);
                            lines.add(nm + roman(e.getAmplifier() + 1) + "  " + tm);
                        }
                    }
                    if (lines.isEmpty()) lines.add("No effects");
                    w = 20;
                    for (String l2 : lines) w = Math.max(w, tw(l2) + 12);
                    h = lines.size() * 11 + 5;
                    box(g, w, h, m.bg);
                    for (int i = 0; i < lines.size(); i++) {
                        String l2 = lines.get(i);
                        int sp = l2.lastIndexOf("  ");
                        g.fill(3, 5 + i * 11, 5, 11 + i * 11, col);
                        str(g, l2.substring(0, Math.max(0, sp)), 8, 3 + i * 11, col);
                        if (sp > 0) str(g, l2.substring(sp), 8 + tw(l2.substring(0, sp)), 3 + i * 11, 0xFF9AA4BF);
                        else str(g, l2, 8, 3 + i * 11, 0xFF9AA4BF);
                    }
                    break;
                }
                case "items": {
                    int ar = 0, pe = 0, ga = 0, to = 0;
                    if (mc.player != null) {
                        var inv = mc.player.getInventory();
                        for (int i = 0; i < inv.getContainerSize(); i++) {
                            ItemStack st = inv.getItem(i);
                            if (st.isEmpty()) continue;
                            if (st.is(Items.ARROW) || st.is(Items.SPECTRAL_ARROW) || st.is(Items.TIPPED_ARROW)) ar += st.getCount();
                            else if (st.is(Items.ENDER_PEARL)) pe += st.getCount();
                            else if (st.is(Items.GOLDEN_APPLE) || st.is(Items.ENCHANTED_GOLDEN_APPLE)) ga += st.getCount();
                            else if (st.is(Items.TOTEM_OF_UNDYING)) to += st.getCount();
                        }
                    }
                    String[] ls = {"Arrows " + ar, "Pearls " + pe, "Gapples " + ga, "Totems " + to};
                    w = 20;
                    for (String l2 : ls) w = Math.max(w, tw(l2) + 12);
                    h = 4 * 11 + 5;
                    box(g, w, h, m.bg);
                    int[] dots = {0xFFE8E8E8, 0xFF3FD6A8, 0xFFFFC857, 0xFFFFE27A};
                    for (int i = 0; i < 4; i++) {
                        g.fill(3, 5 + i * 11, 5, 11 + i * 11, dots[i]);
                        str(g, ls[i], 8, 3 + i * 11, col);
                    }
                    break;
                }
                case "combo": {
                    long now = System.currentTimeMillis();
                    int c = now - comboAt > 3000 ? 0 : combo;
                    String s = c + " Combo";
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, c >= 3 ? 0xFFFFC857 : col);
                    break;
                }
                case "reach": {
                    long now = System.currentTimeMillis();
                    String s = now - reachAt > 3000 ? "Reach -" : String.format("%.2f blocks", reach);
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "direction": {
                    w = 150;
                    h = 16;
                    box(g, w, h, m.bg);
                    float yaw = mc.player == null ? 0 : mc.player.getYRot();
                    float head = ((yaw + 180) % 360 + 360) % 360;   // 0 = north
                    String[] lab = {"N", "NE", "E", "SE", "S", "SW", "W", "NW"};
                    for (int i = 0; i < 24; i++) {
                        float deg = i * 15;
                        float off = ((deg - head + 540) % 360) - 180;
                        if (Math.abs(off) > 68) continue;
                        int px = Math.round(w / 2f + off);
                        if (i % 3 == 0) {
                            String l2 = lab[i / 3];
                            str(g, l2, px - tw(l2) / 2, 4, i == 0 ? 0xFFFF6B6B : col);
                        } else {
                            g.fill(px, 7, px + 1, 10, 0x80FFFFFF);
                        }
                    }
                    g.fill(w / 2, 0, w / 2 + 1, 3, 0xFF6FA0FF);
                    break;
                }
                case "server": {
                    String s = mc.isLocalServer() || mc.getCurrentServer() == null ? "Singleplayer" : mc.getCurrentServer().ip;
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "playtime": {
                    long sec = (System.currentTimeMillis() - sessionStart) / 1000;
                    String s = String.format("Playtime %d:%02d:%02d", sec / 3600, sec / 60 % 60, sec % 60);
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "food": {
                    if (mc.player == null) break;
                    String s = "Food " + mc.player.getFoodData().getFoodLevel() + "  Sat " + String.format("%.1f", mc.player.getFoodData().getSaturationLevel());
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "memory": {
                    Runtime rt = Runtime.getRuntime();
                    long used = (rt.totalMemory() - rt.freeMemory()) >> 20, max = rt.maxMemory() >> 20;
                    String s = "Mem " + (used * 100 / Math.max(1, max)) + "%  " + used + "/" + max + " MB";
                    w = tw(s) + 10;
                    box(g, w, h, m.bg);
                    str(g, s, 5, 3, col);
                    break;
                }
                case "voice": {
                    // only on screen while Valtic Voice is on and someone is in range; gone otherwise
                    VoiceState v = VoiceState.cur;
                    boolean show = v.on && v.near > 0;
                    if (!show && !editingNow) { w = 0; h = 0; break; }
                    boolean ptt = on("ptt"), talking = ptt && ValticScreen.pttHeld;
                    String s = v.muted ? "Voice  ·  Mic muted"
                            : ptt && !talking ? "Voice  ·  Hold " + keyName("ptt") + " to talk"
                            : talking ? "Voice  ·  Talking" : "Voice  ·  " + Math.max(1, v.near) + " in range";
                    w = tw(s) + 16;
                    box(g, w, h, m.bg);
                    g.fill(5, 5, 9, 9, v.muted ? 0xFFFF6B6B : ptt && !talking ? 0xFFFFC857 : 0xFF4ADE80);
                    str(g, s, 12, 3, col);
                    break;
                }
                case "minimap": {
                    int[] wh = ValticMap.drawMinimap(g, m.bg, col);
                    w = wh[0];
                    h = wh[1];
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
