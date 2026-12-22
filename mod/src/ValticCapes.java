package gg.valtic.menu;

import com.google.gson.Gson;
import java.net.http.HttpResponse;
import java.util.HashMap;
import java.util.Map;
import net.minecraft.client.Minecraft;
//#if MC>=12002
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

    /** Wear a cape ("" takes it off). */
    static void set(String id) {
        Thread t = new Thread(() -> {
            Bridge.get("/cape/set?id=" + java.net.URLEncoder.encode(id, java.nio.charset.StandardCharsets.UTF_8));
            at = 0; mineAt = 0;
        }, "valtic-capes-set");
        t.setDaemon(true);
        t.start();
        Mine m = mine;
        if (m != null) m.equipped = id;
    }

    static String wornBy(String name) {
        return name == null ? null : wearing.get(name.toLowerCase());
    }

//#if MC>=12002
//#if MC<12109
    private static final Map<String, ResourceLocation> textures = new HashMap<>();
    private static final java.util.Set<String> loading = java.util.Collections.synchronizedSet(new java.util.HashSet<>());

    /** The cape texture for this player, or null for none (loads it from the launcher the first time). */
    public static ResourceLocation capeFor(String name) {
        String id = wornBy(name);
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
