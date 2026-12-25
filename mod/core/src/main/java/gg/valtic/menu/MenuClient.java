package gg.valtic.menu;

import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.google.gson.JsonParser;

import java.net.http.HttpResponse;

/**
 * Version-independent part of the Valtic menu. The launcher draws the menu as two
 * pictures (scene + interface); the game draws the fire loop and the live player. This class fetches them
 * whenever the window size or the menu changes. Coordinates are window pixels.
 */
public final class MenuClient {
    public static final class Rect {
        public int x, y, w, h, r, hover;
        public String action;
        public boolean contains(double px, double py) { return px >= x && py >= y && px < x + w && py < y + h; }
    }

    public static final class Frame {
        public int w, h, rev;
        public boolean bg, slim;
        public String baseKey = "", skinKey = "", animKey = "";
        public int ax, ay, aw, ah;
        public Rect[] rects = new Rect[0];
        public int px, py, pw, ph, frames = 1;
        public byte[] base, ui, panel;
        public String mode = "", panelKey = "", capeKey = "";
        public double zoom = 1;
        public int qx, qy, qw, qh;   // side panel spot
        public int ix, iy, iw, ih;   // friends screen: where the typed text goes
        public String inputAct = "", inputHint = "";  // what to send with it ("" = chat message), empty-box hint
    }

    /** The cape shown in the wardrobe, ARGB (null = none). */
    public static volatile int[] cape;
    public static volatile int capeW, capeH;
    public static volatile String capeKey = "";

    /** The player's skin, ARGB. */
    public static volatile int[] skin;
    public static volatile int skinW, skinH;
    public static volatile String skinKey = "";

    /** The fire/smoke loop: frames of ABGR pixels. */
    public static final class Anim {
        public int w, h, n, fps;
        public int[][] frames;
    }

    public static volatile Anim anim;
    private static volatile String animKey = "";
    private static final Object WAKE = new Object();

    /** Ask for a fresh menu right away (after a click). */
    public static void kick() { synchronized (WAKE) { WAKE.notifyAll(); } }

    /** Newest complete frame; the screen uploads it when gen changes. */
    public static volatile Frame frame;
    public static volatile int gen;

    private static volatile int wantW, wantH;
    private static volatile boolean started;

    private MenuClient() {}

    /** True while a Valtic screen is open; otherwise the loop sleeps (no work while you play). */
    public static volatile boolean visible;

    /** "/menu" for the title screen, "/social" for the friends screen. */
    private static volatile String prefix = "/menu";

    public static void want(int w, int h) { wantW = w; wantH = h; start(); }

    public static synchronized void use(String p) {
        if (p.equals(prefix)) return;
        prefix = p;
        frame = null;
        gen++;
        kick();
    }

    public static synchronized void start() {
        if (started || !Bridge.available()) return;
        started = true;
        Thread t = new Thread(MenuClient::loop, "valtic-menu");
        t.setDaemon(true);
        t.start();
    }

    private static void loop() {
        int haveW = 0, haveH = 0, haveRev = -1;
        String havePrefix = "";
        while (true) {
            try {
                if (!visible) {
                    synchronized (WAKE) { WAKE.wait(1000); }
                    continue;
                }
                int w = wantW, h = wantH;
                String pre = prefix;
                if (!pre.equals(havePrefix)) { haveRev = -1; havePrefix = pre; }
                if (w > 0 && h > 0) {
                    HttpResponse<String> rv = Bridge.get(pre + "/rev");
                    int rev = rv != null && rv.statusCode() == 200 ? Integer.parseInt(rv.body().trim()) : -1;
                    if (rev != -1 && (rev != haveRev || w != haveW || h != haveH)) {
                        Frame f = fetch(pre, w, h);
                        if (f != null && pre.equals(prefix)) {
                            frame = f;
                            gen++;
                            haveW = w; haveH = h; haveRev = f.rev;
                        }
                    }
                }
            } catch (Exception e) {
                logOnce("menu fetch " + prefix, e);
            }
            try { synchronized (WAKE) { WAKE.wait(70); } } catch (InterruptedException e) { return; }
        }
    }

    private static long lastLog;

    /** Writes a problem to the game log (at most every 5 s) so it can be found later. */
    public static void logOnce(String what, Throwable e) {
        long now = System.currentTimeMillis();
        if (now - lastLog < 5000) return;
        lastLog = now;
        System.out.println("[Valtic] " + what + " failed: " + e);
        e.printStackTrace(System.out);
    }

    public static void log(String msg) { System.out.println("[Valtic] " + msg); }

    private static Frame fetch(String pre, int w, int h) throws Exception {
        String q = "?w=" + w + "&h=" + h;
        HttpResponse<String> lr = Bridge.get(pre + "/layout" + q);
        if (lr == null || lr.statusCode() != 200) return null;
        JsonObject o = JsonParser.parseString(lr.body()).getAsJsonObject();
        Frame f = new Frame();
        f.w = o.get("w").getAsInt();
        f.h = o.get("h").getAsInt();
        f.rev = o.get("rev").getAsInt();
        f.bg = o.has("bg") && o.get("bg").getAsBoolean();
        f.slim = o.has("slim") && o.get("slim").getAsBoolean();
        if (o.has("baseKey")) f.baseKey = o.get("baseKey").getAsString();
        if (o.has("skinKey")) f.skinKey = o.get("skinKey").getAsString();
        if (o.has("mode")) f.mode = o.get("mode").getAsString();
        if (o.has("zoom")) f.zoom = Math.max(1, o.get("zoom").getAsDouble());
        if (o.has("capeKey")) f.capeKey = o.get("capeKey").getAsString();
        JsonObject pn = o.has("panel") ? o.getAsJsonObject("panel") : null;
        if (pn != null) {
            f.qx = pn.get("X").getAsInt(); f.qy = pn.get("Y").getAsInt();
            f.qw = pn.get("W").getAsInt(); f.qh = pn.get("H").getAsInt();
            f.panelKey = pn.has("key") ? pn.get("key").getAsString() : "";
        }
        JsonObject in = o.has("input") ? o.getAsJsonObject("input") : null;
        if (in != null) {
            f.ix = in.get("X").getAsInt(); f.iy = in.get("Y").getAsInt();
            f.iw = in.get("W").getAsInt(); f.ih = in.get("H").getAsInt();
        }
        if (o.has("inputAct") && !o.get("inputAct").isJsonNull()) f.inputAct = o.get("inputAct").getAsString();
        if (o.has("inputHint") && !o.get("inputHint").isJsonNull()) f.inputHint = o.get("inputHint").getAsString();
        JsonObject an = o.has("anim") ? o.getAsJsonObject("anim") : null;
        if (an != null) {
            f.ax = an.get("X").getAsInt(); f.ay = an.get("Y").getAsInt();
            f.aw = an.get("W").getAsInt(); f.ah = an.get("H").getAsInt();
            f.animKey = an.has("key") ? an.get("key").getAsString() : "";
        }
        JsonElement re = o.get("rects");
        if (re != null && re.isJsonArray()) {
            JsonArray a = re.getAsJsonArray();
            f.rects = new Rect[a.size()];
            for (int i = 0; i < a.size(); i++) {
                JsonObject r = a.get(i).getAsJsonObject();
                Rect x = new Rect();
                x.x = r.get("X").getAsInt(); x.y = r.get("Y").getAsInt();
                x.w = r.get("W").getAsInt(); x.h = r.get("H").getAsInt();
                x.r = r.get("r").getAsInt();
                x.hover = (int) r.get("hover").getAsLong();
                x.action = r.get("action").getAsString();
                f.rects[i] = x;
            }
        }
        JsonObject p = o.getAsJsonObject("player");
        f.px = p.get("X").getAsInt(); f.py = p.get("Y").getAsInt();
        f.pw = Math.max(1, p.get("W").getAsInt()); f.ph = Math.max(1, p.get("H").getAsInt());
        f.frames = Math.max(1, p.get("frames").getAsInt());
        Frame old = frame;
        if (old != null && old.baseKey.equals(f.baseKey) && old.base != null) f.base = old.base;
        else f.base = bytes(pre + "/frame.png" + q + "&layer=base");
        f.ui = bytes(pre + "/frame.png" + q + "&layer=ui");
        if (f.base == null || f.ui == null) {
            log(pre + " frame missing: base=" + (f.base == null ? "null" : f.base.length) + " ui=" + (f.ui == null ? "null" : f.ui.length));
            return null;
        }
        if (f.qw > 0 && !f.panelKey.isEmpty()) f.panel = bytes(pre + "/frame.png" + q + "&layer=panel");
        if (!pre.equals("/menu")) return f;
        if (!f.skinKey.equals(skinKey)) loadSkin(f.skinKey);
        if (!f.capeKey.equals(capeKey)) loadCape(f.capeKey);
        if (f.aw > 0 && !f.animKey.isEmpty() && !f.animKey.equals(animKey)) loadAnim(f.animKey);
        return f;
    }

    private static void loadSkin(String key) throws Exception {
        byte[] b = bytes("/menu/skin.raw");
        if (b == null || b.length < 8) return;
        java.nio.ByteBuffer bb = java.nio.ByteBuffer.wrap(b);
        int w = bb.getInt(), h = bb.getInt();
        if (w <= 0 || h <= 0 || b.length < 8 + w * h * 4) return;
        int[] px = new int[w * h];
        for (int i = 0; i < px.length; i++) px[i] = bb.getInt();   // A R G B
        skinW = w; skinH = h; skin = px; skinKey = key;
    }

    private static void loadCape(String key) throws Exception {
        if (key.isEmpty()) { cape = null; capeKey = ""; return; }
        byte[] b = bytes("/menu/cape.raw");
        if (b == null || b.length < 8) { cape = null; capeKey = key; return; }
        java.nio.ByteBuffer bb = java.nio.ByteBuffer.wrap(b);
        int w = bb.getInt(), h = bb.getInt();
        if (w <= 0 || h <= 0 || b.length < 8 + w * h * 4) return;
        int[] px = new int[w * h];
        for (int i = 0; i < px.length; i++) px[i] = bb.getInt();
        capeW = w; capeH = h; cape = px; capeKey = key;
    }

    private static void loadAnim(String key) throws Exception {
        byte[] b = bytes("/menu/anim.bin");
        if (b == null || b.length < 44 || b[0] != 'V' || b[1] != 'A') return;
        java.nio.ByteBuffer hb = java.nio.ByteBuffer.wrap(b, 4, 40);
        hb.getInt(); hb.getInt(); hb.getInt(); hb.getInt();   // picture size and spot (the launcher maps it)
        Anim a = new Anim();
        a.w = hb.getInt(); a.h = hb.getInt(); a.n = hb.getInt(); a.fps = Math.max(1, hb.getInt());
        java.io.DataInputStream in = new java.io.DataInputStream(new java.util.zip.GZIPInputStream(new java.io.ByteArrayInputStream(b, 44, b.length - 44), 1 << 16));
        byte[] row = new byte[a.w * a.h * 4];
        a.frames = new int[a.n][];
        for (int k = 0; k < a.n; k++) {
            in.readFully(row);
            int[] px = new int[a.w * a.h];
            for (int i = 0, j = 0; i < px.length; i++, j += 4) {
                int r = row[j] & 255, g = row[j + 1] & 255, bl = row[j + 2] & 255, al = row[j + 3] & 255;
                px[i] = (al << 24) | (bl << 16) | (g << 8) | r;   // ABGR
            }
            a.frames[k] = px;
        }
        anim = a;
        animKey = key;
    }

    private static byte[] bytes(String path) throws Exception {
        HttpResponse<byte[]> r = Bridge.getBytes(path);
        return r != null && r.statusCode() == 200 && r.body().length > 8 ? r.body() : null;
    }

    /** The clickable area under a window-pixel position, or null. */
    public static Rect hit(Frame f, double px, double py) {
        if (f == null) return null;
        for (Rect r : f.rects) if (r.contains(px, py)) return r;
        return null;
    }

}
