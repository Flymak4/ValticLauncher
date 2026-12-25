package gg.valtic.menu;

import com.google.gson.Gson;
import java.net.http.HttpResponse;
import java.util.HashMap;
import java.util.Map;
import net.minecraft.client.Minecraft;
//#if MC>=12000
//#if MC<12109
import com.mojang.blaze3d.platform.NativeImage;
import net.minecraft.client.renderer.texture.DynamicTexture;
import net.minecraft.resources.ResourceLocation;
//#endif
//#endif

/** Valtic capes: who wears which cape (from the launcher) and the cape textures in the game. */
public final class ValticCapes {
    private ValticCapes() {}

    static final class Players { Map<String, String> players; }
    static final class Mine { java.util.List<String> owned; String equipped; int rank; }

    private static volatile Map<String, String> wearing = new HashMap<>();
    static volatile Mine mine;
    private static long at, mineAt;

    /** Poll who wears what (every 15 s) and what this player owns (every 10 s). */
    static void tick(long now) {
        if (!Bridge.available()) return;
        if (now - at > 15000) {
            at = now;
            Thread t = new Thread(() -> {
                HttpResponse<String> r = Bridge.get("/capes");
                if (r == null || r.statusCode() != 200) return;
                try {
                    Players p = new Gson().fromJson(r.body(), Players.class);
                    if (p != null && p.players != null) wearing = p.players;
                } catch (Throwable ignored) {
                }
            }, "valtic-capes");
            t.setDaemon(true);
            t.start();
        }
        if (now - mineAt > 10000) { mineAt = now; refreshMine(); }
    }

    static void refreshMine() {
        Thread t = new Thread(() -> {
            HttpResponse<String> r = Bridge.get("/cape/mine");
            if (r == null || r.statusCode() != 200) return;
            try { mine = new Gson().fromJson(r.body(), Mine.class); } catch (Throwable ignored) {}
        }, "valtic-capes-mine");
        t.setDaemon(true);
        t.start();
    }

    /** Capes are drawn on players on these versions (CapeMixin); elsewhere you can still equip them. */
//#if MC>=12000
    public static final boolean SHOWS_HERE = true;
//#else
    public static final boolean SHOWS_HERE = false;
//#endif

    /** Last result of Equip / Take off, shown in the Capes tab. */
    static volatile String status = "";
    static volatile long statusAt;
    static volatile boolean busy;

    /** Wear a cape ("" takes it off). */
    static void set(String id) {
        busy = true;
        status = id.isEmpty() ? "Taking it off..." : "Equipping...";
        statusAt = System.currentTimeMillis();
        Thread t = new Thread(() -> {
            HttpResponse<String> r = Bridge.get("/cape/set?id=" + java.net.URLEncoder.encode(id, java.nio.charset.StandardCharsets.UTF_8));
            boolean ok = r != null && r.statusCode() / 100 == 2;
            if (ok) {
                Mine m = mine;
                if (m != null) m.equipped = id;
                // show it on yourself right away instead of waiting for the next poll
                try {
                    String me = ValticHud.profName(Minecraft.getInstance().player.getGameProfile()).toLowerCase();
                    Map<String, String> w = new HashMap<>(wearing);
                    if (id.isEmpty()) w.remove(me); else w.put(me, id);
                    wearing = w;
                } catch (Throwable ignored) {
                }
                status = id.isEmpty() ? "Cape taken off." : SHOWS_HERE ? "Equipped! Every Valtic player can see it." : "Equipped!";
            } else {
                String why = r == null ? "the launcher isn't answering" : r.body() == null || r.body().isBlank() ? "error " + r.statusCode() : r.body().trim();
                status = "Couldn't change your cape: " + why;
            }
            statusAt = System.currentTimeMillis();
            busy = false;
            at = 0;
            mineAt = System.currentTimeMillis();
        }, "valtic-capes-set");
        t.setDaemon(true);
        t.start();
    }

    // ---- small pictures of the capes for the menu (a grid of colours from the launcher) ----
    static final class Preview { int w, h; int[] px; }
    private static final Map<String, Preview> previews = new java.util.concurrent.ConcurrentHashMap<>();
    private static final java.util.Set<String> previewLoading = java.util.Collections.synchronizedSet(new java.util.HashSet<>());

    static Preview preview(String id) {
        Preview p = previews.get(id);
        if (p != null) return p;
        if (previewLoading.add(id)) {
            Thread t = new Thread(() -> {
                HttpResponse<String> r = Bridge.get("/cape/preview?id=" + id);
                try {
                    if (r != null && r.statusCode() == 200) {
                        Preview pv = new Gson().fromJson(r.body(), Preview.class);
                        if (pv != null && pv.px != null && pv.px.length == pv.w * pv.h) { previews.put(id, pv); return; }
                    }
                } catch (Throwable ignored) {
                }
                previewLoading.remove(id);
            }, "valtic-cape-preview");
            t.setDaemon(true);
            t.start();
        }
        return null;
    }

    /** Animated capes: how many frames each has (the texture files are <id>_<n>.png). */
    private static final Map<String, Integer> FRAMES = Map.of("xmas26", 8);

    /** The texture id to draw right now: for animated capes, the current frame. */
    public static String frameId(String id) {
        Integer n = id == null ? null : FRAMES.get(id);
        if (n == null) return id;
        return id + "_" + (int) ((System.currentTimeMillis() / 180L) % n);
    }

    /** True when this player (entity or render state) wears a Valtic cape: works on every version by
     *  looking for a cape texture in the "valtic" namespaces. Used to sit the elytra closer to the back. */
    public static boolean valticCapeOn(Object o) {
        if (o == null) return false;
        try {
            Object skin = null;
            for (String m : new String[]{"getSkin", "getCloakTextureLocation"}) {
                try { java.lang.reflect.Method mm = o.getClass().getMethod(m); Object r = mm.invoke(o); if (m.startsWith("getCloak")) return r != null && r.toString().contains("valtic"); skin = r; break; } catch (NoSuchMethodException ignored) {}
            }
            if (skin == null) {
                Class<?> c = o.getClass();
                while (c != null && skin == null) {
                    try { java.lang.reflect.Field f = c.getDeclaredField("skin"); f.setAccessible(true); skin = f.get(o); } catch (NoSuchFieldException e) { c = c.getSuperclass(); }
                }
            }
            if (skin == null) return false;
            for (String m : new String[]{"capeTexture", "cape"}) {
                try { Object r = skin.getClass().getMethod(m).invoke(skin); return r != null && r.toString().contains("valtic"); } catch (NoSuchMethodException ignored) {}
            }
        } catch (Throwable ignored) {
        }
        return false;
    }

    public static String wornBy(String name) {
        return name == null ? null : wearing.get(name.toLowerCase());
    }

//#if MC>=12000
//#if MC<12109
    private static final Map<String, ResourceLocation> textures = new HashMap<>();
    private static final java.util.Set<String> loading = java.util.Collections.synchronizedSet(new java.util.HashSet<>());

    /** The cape texture for this player, or null for none (loads it from the launcher the first time). */
    public static ResourceLocation capeFor(String name) {
        String id = frameId(wornBy(name));
        if (id == null) return null;
        ResourceLocation rl = textures.get(id);
        if (rl != null) return rl;
        if (loading.add(id)) {
            Thread t = new Thread(() -> {
                try {
                    HttpResponse<byte[]> r = Bridge.getBytes("/cape/tex?id=" + id);
                    if (r == null || r.statusCode() != 200) { loading.remove(id); return; }
                    byte[] png = r.body();
                    Minecraft.getInstance().execute(() -> {
                        try {
                            NativeImage img = NativeImage.read(new java.io.ByteArrayInputStream(png));
//#if MC>=12100
                            ResourceLocation loc = ResourceLocation.fromNamespaceAndPath("valtic_menu", "cape/" + id);
//#else
                            ResourceLocation loc = new ResourceLocation("valtic_menu", "cape/" + id);
//#endif
//#if MC>=12105
                            DynamicTexture dt = new DynamicTexture(() -> "valtic_cape_" + id, img);
//#else
                            DynamicTexture dt = new DynamicTexture(img);
//#endif
                            Minecraft.getInstance().getTextureManager().register(loc, dt);
                            textures.put(id, loc);
                        } catch (Throwable e) {
                            loading.remove(id);
                        }
                    });
                } catch (Throwable e) {
                    loading.remove(id);
                }
            }, "valtic-cape-tex");
            t.setDaemon(true);
            t.start();
        }
        return null;
    }
//#endif
//#endif
}
