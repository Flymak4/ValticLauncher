package gg.valtic.menu;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

/**
 * Draws the player's skin in 3D (orthographic, like the inventory view) into a pixel
 * buffer, every frame, so the head can follow the mouse smoothly and the arms can sway.
 * Version-independent: the screen only uploads the pixels.
 */
public final class PlayerRaster {
    public final int w, h;
    /** Output pixels, ABGR (NativeImage's layout). */
    public final int[] px;
    private int[] skin;      // ARGB
    private int sw, sh;
    private boolean slim;

    // smoothed angles (radians)
    private double yaw, pitch;
    private long last = System.nanoTime();
    private double time;

    public PlayerRaster(int w, int h) {
        this.w = w;
        this.h = h;
        this.px = new int[w * h];
    }

    public void setSkin(int[] argb, int sw, int sh, boolean slim) {
        this.skin = argb;
        this.sw = sw;
        this.sh = sh;
        this.slim = slim;
    }

    public boolean hasSkin() { return skin != null; }

    /** Extra turn of the whole body (wardrobe: drag to spin, walking sideways). */
    public double spin;
    /** 0 = standing, 1 = walking (legs and arms swing). */
    public double walk;
    /** false: keep the head straight (while walking on/off). */
    public boolean follow = true;

    private int[] cape;   // ARGB, 64x32 (or a multiple)
    private int cw, ch;

    public void setCape(int[] argb, int w, int h) { cape = argb; cw = w; ch = h; }

    /**
     * Advances the animation toward where the mouse is and draws a frame.
     * (mx,my) and the head point are in the same units (window pixels).
     */
    public void update(double mx, double my, double headX, double headY, double screenW) {
        long now = System.nanoTime();
        double dt = Math.min(0.1, (now - last) / 1e9);
        last = now;
        time += dt;
        double ty = Math.atan2(mx - headX, screenW * 0.35);   // look left/right
        double tp = Math.atan2(my - headY, screenW * 0.35);   // look up/down
        ty = clamp(ty, -1.0, 1.0);
        tp = clamp(tp, -0.6, 0.6);
        if (!follow) { ty = 0; tp = 0; }
        double k = 1 - Math.exp(-dt * 9);                     // smooth follow
        yaw += (ty - yaw) * k;
        pitch += (tp - pitch) * k;
        draw();
    }

    private static double clamp(double v, double a, double b) { return Math.max(a, Math.min(b, v)); }

    // ---- model ----

    private static final class Face {
        double[] p00, p10, p01, n;
        int u, v, fw, fh;
        double shade;
        int part;
    }

    private static final int HEAD = 0, BODY = 1, RARM = 2, LARM = 3, RLEG = 4, LLEG = 5, CAPE = 6;

    private static void box(List<Face> out, int part, double x0, double y0, double z0, double w, double h, double d, int tu, int tv, double inf) {
        int W = (int) w, H = (int) h, D = (int) d;
        x0 -= inf; y0 -= inf; z0 -= inf;
        double x1 = x0 + w + 2 * inf, y1 = y0 + h + 2 * inf, z1 = z0 + d + 2 * inf;
        add(out, part, new double[]{x0, y1, z1}, new double[]{x1, y1, z1}, new double[]{x0, y0, z1}, new double[]{0, 0, 1}, tu + D, tv + D, W, H, 1.0);
        add(out, part, new double[]{x1, y1, z0}, new double[]{x0, y1, z0}, new double[]{x1, y0, z0}, new double[]{0, 0, -1}, tu + 2 * D + W, tv + D, W, H, 0.8);
        add(out, part, new double[]{x0, y1, z0}, new double[]{x0, y1, z1}, new double[]{x0, y0, z0}, new double[]{-1, 0, 0}, tu, tv + D, D, H, 0.78);
        add(out, part, new double[]{x1, y1, z1}, new double[]{x1, y1, z0}, new double[]{x1, y0, z1}, new double[]{1, 0, 0}, tu + D + W, tv + D, D, H, 0.78);
        add(out, part, new double[]{x0, y1, z0}, new double[]{x1, y1, z0}, new double[]{x0, y1, z1}, new double[]{0, 1, 0}, tu + D, tv, W, D, 1.08);
        add(out, part, new double[]{x0, y0, z1}, new double[]{x1, y0, z1}, new double[]{x0, y0, z0}, new double[]{0, -1, 0}, tu + D + W, tv, W, D, 0.6);
    }

    private static void add(List<Face> out, int part, double[] a, double[] b, double[] c, double[] n, int u, int v, int fw, int fh, double sh) {
        Face f = new Face();
        f.p00 = a; f.p10 = b; f.p01 = c; f.n = n; f.u = u; f.v = v; f.fw = fw; f.fh = fh; f.shade = sh; f.part = part;
        out.add(f);
    }

    private List<Face> model;
    private boolean modelSlim, modelLegacy;

    private List<Face> model() {
        boolean legacy = sh == 32;
        if (model != null && modelSlim == slim && modelLegacy == legacy) return model;
        double aw = slim ? 3 : 4;
        List<Face> m = new ArrayList<>();
        box(m, HEAD, -4, 24, -4, 8, 8, 8, 0, 0, 0);
        box(m, HEAD, -4, 24, -4, 8, 8, 8, 32, 0, 0.5);
        box(m, BODY, -4, 12, -2, 8, 12, 4, 16, 16, 0);
        box(m, RARM, -4 - aw, 12, -2, aw, 12, 4, 40, 16, 0);
        box(m, RLEG, -4, 0, -2, 4, 12, 4, 0, 16, 0);
        if (legacy) {
            box(m, LARM, 4, 12, -2, aw, 12, 4, 40, 16, 0);
            box(m, LLEG, 0, 0, -2, 4, 12, 4, 0, 16, 0);
        } else {
            box(m, LARM, 4, 12, -2, aw, 12, 4, 32, 48, 0);
            box(m, LLEG, 0, 0, -2, 4, 12, 4, 16, 48, 0);
            box(m, BODY, -4, 12, -2, 8, 12, 4, 16, 32, 0.25);
            box(m, RARM, -4 - aw, 12, -2, aw, 12, 4, 40, 32, 0.25);
            box(m, LARM, 4, 12, -2, aw, 12, 4, 48, 48, 0.25);
            box(m, RLEG, -4, 0, -2, 4, 12, 4, 0, 32, 0.25);
            box(m, LLEG, 0, 0, -2, 4, 12, 4, 0, 48, 0.25);
        }
        // cape: 10x16x1 hanging from the shoulders at the back (its own texture)
        box(m, CAPE, -5, 8, 2, 10, 16, 1, 0, 0, 0);
        model = m;
        modelSlim = slim;
        modelLegacy = legacy;
        return m;
    }

    // ---- transforms ----

    private static double[] rotX(double[] p, double a) {
        double s = Math.sin(a), c = Math.cos(a);
        return new double[]{p[0], p[1] * c - p[2] * s, p[1] * s + p[2] * c};
    }

    private static double[] rotY(double[] p, double a) {
        double s = Math.sin(a), c = Math.cos(a);
        return new double[]{p[0] * c + p[2] * s, p[1], -p[0] * s + p[2] * c};
    }

    private static double[] rotZ(double[] p, double a) {
        double s = Math.sin(a), c = Math.cos(a);
        return new double[]{p[0] * c - p[1] * s, p[0] * s + p[1] * c, p[2]};
    }

    private double bodyYaw;
    private double[] limbX = new double[7], limbZ = new double[7];
    private double headYaw, headPitch;

    private double[] xf(double[] p, int part, boolean normal) {
        double[] q = p;
        double px = 0, py = 0;
        switch (part) {
            case HEAD -> { py = 24; }
            case RARM -> { px = slim ? -5.5 : -6; py = 22; }
            case LARM -> { px = slim ? 5.5 : 6; py = 22; }
            case RLEG -> { px = -2; py = 12; }
            case LLEG -> { px = 2; py = 12; }
            case CAPE -> { py = 24; }
            default -> { }
        }
        if (!normal) q = new double[]{q[0] - px, q[1] - py, q[2]};
        if (part == HEAD) {
            q = rotX(q, headPitch);
            q = rotY(q, headYaw);
        } else if (part == CAPE) {
            if (!normal) q = new double[]{q[0], q[1], q[2] - 2};
            q = rotX(q, -limbX[CAPE]);
            if (!normal) q = new double[]{q[0], q[1], q[2] + 2};
            q = rotY(q, Math.PI);   // built in front, turned round to hang at the back
        } else if (part != BODY) {
            q = rotX(q, limbX[part]);
            q = rotZ(q, limbZ[part]);
        }
        if (!normal) q = new double[]{q[0] + px, q[1] + py, q[2]};
        q = rotY(q, bodyYaw);
        return rotX(q, 0.12);
    }

    private void draw() {
        Arrays.fill(px, 0);
        if (skin == null) return;
        // pose: body turns a bit toward the mouse, the head does the rest
        bodyYaw = -0.45 + yaw * 0.25 + spin;
        headYaw = yaw * 0.75;
        headPitch = pitch;
        double sway = Math.sin(time * 1.15);
        limbZ[RARM] = -0.05 - 0.03 * sway;
        limbZ[LARM] = 0.05 + 0.03 * sway;
        limbX[RARM] = 0.04 * Math.sin(time * 0.9);
        limbX[LARM] = -0.04 * Math.sin(time * 0.9);
        double step = Math.sin(time * 9) * 0.7 * walk;
        limbX[RLEG] = step;
        limbX[LLEG] = -step;
        limbX[RARM] += -step * 0.8;
        limbX[LARM] += step * 0.8;
        limbX[CAPE] = 0.12 + 0.35 * walk + 0.04 * Math.sin(time * 1.3);

        double ppu = h / 36.0;
        double ox = w / 2.0, oy = h - 2 * ppu;
        List<Face> faces = model();
        List<Object[]> list = new ArrayList<>();
        for (Face f : faces) {
            if (f.part == CAPE && cape == null) continue;
            double[] n = xf(f.n, f.part, true);
            if (n[2] <= 0.001 || f.fw == 0 || f.fh == 0) continue;
            double[] a = xf(f.p00, f.part, false), b = xf(f.p10, f.part, false), c = xf(f.p01, f.part, false);
            double depth = (b[2] + c[2]) / 2;
            double light = (0.55 + 0.45 * Math.max(0, n[2] * 0.8 + n[1] * 0.5 + n[0] * 0.1)) * f.shade;
            list.add(new Object[]{depth, f, a, b, c, light});
        }
        list.sort((p, q) -> Double.compare((double) p[0], (double) q[0]));
        for (Object[] o : list) {
            Face f = (Face) o[1];
            double[] a = (double[]) o[2], b = (double[]) o[3], c = (double[]) o[4];
            double light = (double) o[5];
            boolean isCape = f.part == CAPE;
            int[] tex = isCape ? cape : skin;
            int tw = isCape ? cw : sw, th = isCape ? ch : sh;
            int ts = isCape ? Math.max(1, cw / 64) : 1;
            double x0 = ox + a[0] * ppu, y0 = oy - a[1] * ppu;
            double x1 = ox + b[0] * ppu, y1 = oy - b[1] * ppu;
            double x2 = ox + c[0] * ppu, y2 = oy - c[1] * ppu;
            double e1x = x1 - x0, e1y = y1 - y0, e2x = x2 - x0, e2y = y2 - y0;
            double det = e1x * e2y - e1y * e2x;
            if (Math.abs(det) < 1e-6) continue;
            double x3 = x1 + x2 - x0, y3 = y1 + y2 - y0;
            int minx = (int) Math.floor(Math.min(Math.min(x0, x1), Math.min(x2, x3)));
            int maxx = (int) Math.ceil(Math.max(Math.max(x0, x1), Math.max(x2, x3)));
            int miny = (int) Math.floor(Math.min(Math.min(y0, y1), Math.min(y2, y3)));
            int maxy = (int) Math.ceil(Math.max(Math.max(y0, y1), Math.max(y2, y3)));
            minx = Math.max(minx, 0); miny = Math.max(miny, 0);
            maxx = Math.min(maxx, w); maxy = Math.min(maxy, h);
            for (int py = miny; py < maxy; py++) {
                double qy = py + 0.5 - y0;
                int row = py * w;
                for (int pxx = minx; pxx < maxx; pxx++) {
                    double qx = pxx + 0.5 - x0;
                    double u = (qx * e2y - qy * e2x) / det;
                    if (u < 0 || u >= 1) continue;
                    double v = (e1x * qy - e1y * qx) / det;
                    if (v < 0 || v >= 1) continue;
                    int tu = (f.u + (int) (u * f.fw)) * ts, tv = (f.v + (int) (v * f.fh)) * ts;
                    if (tu < 0 || tv < 0 || tu >= tw || tv >= th) continue;
                    int argb = tex[tv * tw + tu];
                    if ((argb >>> 24) < 128) continue;
                    int r = Math.min(255, (int) (((argb >> 16) & 255) * light));
                    int g = Math.min(255, (int) (((argb >> 8) & 255) * light));
                    int bl = Math.min(255, (int) ((argb & 255) * light));
                    px[row + pxx] = 0xFF000000 | (bl << 16) | (g << 8) | r;
                }
            }
        }
    }
}
