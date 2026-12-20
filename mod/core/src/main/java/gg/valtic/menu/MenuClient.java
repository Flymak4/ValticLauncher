package gg.valtic.menu;

import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.google.gson.JsonParser;

import java.net.http.HttpResponse;

/**
 * Version-independent part of the Valtic menu. The launcher draws the menu as two
 * pictures (scene + interface) and a strip of player frames; this class fetches them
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
        public boolean bg;
        public Rect[] rects = new Rect[0];
        public int px, py, pw, ph, frames = 1;
        public byte[] base, ui, player;
    }

    /** Newest complete frame; the screen uploads it when gen changes. */
    public static volatile Frame frame;
    public static volatile int gen;

    private static volatile int wantW, wantH;
    private static volatile boolean started;

    private MenuClient() {}

    public static void want(int w, int h) { wantW = w; wantH = h; start(); }

    public static synchronized void start() {
        if (started || !Bridge.available()) return;
        started = true;
        Thread t = new Thread(MenuClient::loop, "valtic-menu");
        t.setDaemon(true);
        t.start();
    }

    private static void loop() {
        int haveW = 0, haveH = 0, haveRev = -1;
        while (true) {
            try {
                int w = wantW, h = wantH;
                if (w > 0 && h > 0) {
                    HttpResponse<String> rv = Bridge.get("/menu/rev");
                    int rev = rv != null && rv.statusCode() == 200 ? Integer.parseInt(rv.body().trim()) : -1;
                    if (rev != -1 && (rev != haveRev || w != haveW || h != haveH)) {
                        Frame f = fetch(w, h);
                        if (f != null) {
                            frame = f;
                            gen++;
                            haveW = w; haveH = h; haveRev = f.rev;
                        }
                    }
                }
            } catch (Exception ignored) {
            }
            try { Thread.sleep(400); } catch (InterruptedException e) { return; }
        }
    }

    private static Frame fetch(int w, int h) throws Exception {
        String q = "?w=" + w + "&h=" + h;
        HttpResponse<String> lr = Bridge.get("/menu/layout" + q);
        if (lr == null || lr.statusCode() != 200) return null;
        JsonObject o = JsonParser.parseString(lr.body()).getAsJsonObject();
        Frame f = new Frame();
        f.w = o.get("w").getAsInt();
        f.h = o.get("h").getAsInt();
        f.rev = o.get("rev").getAsInt();
        f.bg = o.has("bg") && o.get("bg").getAsBoolean();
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
        f.base = bytes("/menu/frame.png" + q + "&layer=base");
        f.ui = bytes("/menu/frame.png" + q + "&layer=ui");
        f.player = bytes("/menu/player.png?fw=" + f.pw + "&fh=" + f.ph);
        if (f.base == null || f.ui == null) return null;
        return f;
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

    /** Which player frame looks toward the mouse (window pixels). */
    public static int playerFrame(Frame f, double mx, double my) {
        if (f == null || f.frames <= 1) return 0;
        double cx = f.px + f.pw / 2.0;
        double t = Math.max(-1, Math.min(1, (mx - cx) / (f.w * 0.45)));
        return (int) Math.round((t + 1) / 2 * (f.frames - 1));
    }
}
