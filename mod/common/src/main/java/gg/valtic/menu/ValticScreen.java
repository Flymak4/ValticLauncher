package gg.valtic.menu;

import com.google.gson.JsonArray;
import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import com.mojang.blaze3d.platform.NativeImage;
import net.minecraft.client.Minecraft;
import net.minecraft.client.gui.GuiGraphics;
import net.minecraft.client.gui.screens.ConnectScreen;
import net.minecraft.client.gui.screens.Screen;
import net.minecraft.client.gui.screens.multiplayer.JoinMultiplayerScreen;
import net.minecraft.client.gui.screens.options.OptionsScreen;
import net.minecraft.client.gui.screens.worldselection.SelectWorldScreen;
import net.minecraft.client.multiplayer.ServerData;
import net.minecraft.client.multiplayer.ServerList;
import net.minecraft.client.multiplayer.resolver.ServerAddress;
import net.minecraft.client.renderer.texture.DynamicTexture;
import net.minecraft.client.resources.PlayerSkin;
import net.minecraft.network.chat.Component;
import net.minecraft.network.chat.Style;
import net.minecraft.resources.ResourceLocation;

import java.io.ByteArrayInputStream;
import java.util.ArrayList;
import java.util.List;

/** Valtic's main menu: your world behind, you in it, clean cards on top. */
public class ValticScreen extends Screen {
    private static final ResourceLocation FONT = ResourceLocation.fromNamespaceAndPath("valtic_menu", "inter");
    private static final ResourceLocation BG_ID = ResourceLocation.fromNamespaceAndPath("valtic_menu", "dynamic/background");

    // where things sit on the background picture, as fractions of its size
    private static final float PLAYER_X = 0.86f, PLAYER_FEET_Y = 0.861f, PLAYER_SIZE = 0.173f;
    private static final float BOARD_X = 0.512f, BOARD_Y = 0.535f;

    private static boolean bgLoaded = false;
    private static int bgW, bgH;

    private final PlayerPreview player = new PlayerPreview();
    private final List<Hit> hits = new ArrayList<>();
    private ServerData lastServer;
    private long opened;

    private record Hit(int x1, int y1, int x2, int y2, Runnable run) {
        boolean in(double x, double y) { return x >= x1 && x < x2 && y >= y1 && y < y2; }
    }

    public ValticScreen() {
        super(Component.literal("Valtic"));
    }

    @Override
    protected void init() {
        Bridge.start();
        opened = System.currentTimeMillis();
        try {
            ServerList list = new ServerList(Minecraft.getInstance());
            list.load();
            lastServer = list.size() > 0 ? list.get(0) : null;
        } catch (Exception e) {
            lastServer = null;
        }
    }

    @Override
    public boolean shouldCloseOnEsc() { return false; }

    @Override
    public boolean isPauseScreen() { return false; }

    private static Component t(String s) {
        return Component.literal(s).withStyle(Style.EMPTY.withFont(FONT));
    }

    private void loadBackground() {
        if (bgLoaded || Bridge.background == null) return;
        bgLoaded = true;
        try {
            NativeImage img = NativeImage.read(new ByteArrayInputStream(Bridge.background));
            bgW = img.getWidth();
            bgH = img.getHeight();
            Minecraft.getInstance().getTextureManager().register(BG_ID, new DynamicTexture(img));
        } catch (Exception e) {
            bgW = 0;
        }
    }

    private static void box(GuiGraphics g, int x1, int y1, int x2, int y2, int color) {
        g.fill(x1 + 1, y1, x2 - 1, y2, color);
        g.fill(x1, y1 + 1, x1 + 1, y2 - 1, color);
        g.fill(x2 - 1, y1 + 1, x2, y2 - 1, color);
    }

    private static void panel(GuiGraphics g, int x1, int y1, int x2, int y2) {
        box(g, x1, y1, x2, y2, 0x1FFFFFFF);
        box(g, x1 + 1, y1 + 1, x2 - 1, y2 - 1, 0xD80E111B);
    }

    private boolean button(GuiGraphics g, int x1, int y1, int x2, int y2, String label, int bg, int bgHover, int fg, int mx, int my, Runnable run) {
        boolean hover = mx >= x1 && mx < x2 && my >= y1 && my < y2;
        box(g, x1, y1, x2, y2, hover ? bgHover : bg);
        Component c = t(label);
        g.drawString(font, c, (x1 + x2 - font.width(c)) / 2, (y1 + y2 - 8) / 2, fg, false);
        hits.add(new Hit(x1, y1, x2, y2, run));
        return hover;
    }

    private void link(GuiGraphics g, int x, int y, String label, boolean on, int mx, int my, Runnable run) {
        Component c = t(label);
        int w = font.width(c);
        boolean hover = mx >= x && mx < x + w && my >= y - 4 && my < y + 12;
        g.drawString(font, c, x, y, on ? 0xFFFFFFFF : hover ? 0xFFE9ECF5 : 0xFF7C849E, false);
        hits.add(new Hit(x, y - 4, x + w, y + 12, run));
    }

    @Override
    public void renderBackground(GuiGraphics g, int mx, int my, float pt) {
        // drawn in render()
    }

    @Override
    public void render(GuiGraphics g, int mx, int my, float pt) {
        Minecraft mc = Minecraft.getInstance();
        hits.clear();
        loadBackground();
        float time = (System.currentTimeMillis() - opened) / 50.0f;

        // ---- background (cover) ----
        float sx = 0, sy = 0, sw = width, sh = height;
        if (bgW > 0) {
            float scale = Math.max(width / (float) bgW, height / (float) bgH);
            sw = bgW * scale;
            sh = bgH * scale;
            sx = (width - sw) / 2;
            sy = (height - sh) / 2;
            g.blit(BG_ID, (int) sx, (int) sy, (int) Math.ceil(sw), (int) Math.ceil(sh), 0, 0, bgW, bgH, bgW, bgH);
        } else {
            renderPanorama(g, pt);
        }
        g.fillGradient(0, 0, width, 28, 0xB0060810, 0x00060810);
        g.fillGradient(0, height - 70, width, height, 0x00060810, 0x99060810);

        JsonObject st = Bridge.state;

        // ---- news board ----
        String news = st != null && st.has("news") ? st.get("news").getAsString() : "Merry Christmas!\nfrom the Valtic team";
        if (bgW > 0 && !news.isBlank()) {
            String[] lines = news.split("\n");
            float bx = sx + sw * BOARD_X, by = sy + sh * BOARD_Y;
            float big = Math.max(1.0f, sh / 720f * 2.2f);
            var pose = g.pose();
            pose.pushPose();
            pose.translate(bx, by - lines.length * 6 * big, 0);
            pose.scale(big, big, 1);
            int yy = 0;
            for (int i = 0; i < lines.length; i++) {
                String line = lines[i];
                boolean title = i == 0;
                float s = title ? 1.0f : 0.6f;
                pose.pushPose();
                pose.scale(s, s, 1);
                int w = font.width(line);
                int x = (int) (-w / 2f);
                int y = (int) (yy / s);
                if (title) {
                    g.drawString(font, line, x + 1, y + 1, 0xFF9E2228, false);
                    g.drawString(font, line, x, y, 0xFFFFF6E0, false);
                } else {
                    g.drawString(font, line, x, y, 0xFF3A2410, false);
                }
                pose.popPose();
                yy += title ? 12 : 9;
            }
            pose.popPose();
        }

        // ---- you, standing in the scene ----
        float feetX = bgW > 0 ? sx + sw * PLAYER_X : width * 0.75f;
        float feetY = bgW > 0 ? sy + sh * PLAYER_FEET_Y : height * 0.62f;
        float size = bgW > 0 ? sh * PLAYER_SIZE : height * 0.16f;
        player.render(g, feetX, feetY, size, mx, my, time);
        String name = mc.getUser().getName();
        int nw = font.width(name);
        int ny = (int) (feetY - size * 2.3f);
        g.fill((int) feetX - nw / 2 - 3, ny - 2, (int) feetX + nw / 2 + 3, ny + 9, 0x40000000);
        g.drawString(font, name, (int) feetX - nw / 2, ny, 0xFFFFFFFF, false);

        // ---- top bar ----
        g.drawString(font, t("VALTIC"), 12, 9, 0xFFFFFFFF, false);
        int tx = width / 2 - 90;
        link(g, tx, 9, "Play", true, mx, my, () -> {});
        link(g, tx + 32, 9, "Worlds", false, mx, my, () -> mc.setScreen(new SelectWorldScreen(this)));
        link(g, tx + 76, 9, "Servers", false, mx, my, () -> mc.setScreen(new JoinMultiplayerScreen(this)));
        link(g, tx + 124, 9, "Social", false, mx, my, () -> Bridge.action("overlay"));
        link(g, tx + 164, 9, "Settings", false, mx, my, () -> mc.setScreen(new OptionsScreen(this, mc.options)));
        Component quit = t("Quit");
        link(g, width - 12 - font.width(quit), 9, "Quit", false, mx, my, mc::stop);

        // ---- bottom left: party, social hint, you ----
        int lx = 8, lw = 150, ly = height - 26;
        PlayerSkin skin = player.skin();
        panel(g, lx, ly - 22, lx + lw, ly);
        g.blit(skin.texture(), lx + 5, ly - 18, 14, 14, 8, 8, 8, 8, 64, 64);
        g.blit(skin.texture(), lx + 5, ly - 18, 14, 14, 40, 8, 8, 8, 64, 64);
        g.drawString(font, t(name), lx + 24, ly - 18, 0xFFE9ECF5, false);
        int online = st != null && st.has("online") ? st.get("online").getAsInt() : 0;
        g.drawString(font, t(Bridge.available() ? online + " friends online" : "Open from Valtic for friends"), lx + 24, ly - 9, 0xFF6FD99A, false);
        ly -= 26;

        panel(g, lx, ly - 14, lx + lw, ly);
        g.drawString(font, t("Ctrl+Shift+F  opens Social"), lx + 6, ly - 10, 0xFF8A92AB, false);
        hits.add(new Hit(lx, ly - 14, lx + lw, ly, () -> Bridge.action("overlay")));
        ly -= 18;

        JsonObject call = st != null && st.has("call") ? st.getAsJsonObject("call") : null;
        if (call != null && call.get("inCall").getAsBoolean()) {
            JsonArray members = call.getAsJsonArray("members");
            panel(g, lx, ly - 34, lx + lw, ly);
            g.drawString(font, t("Party · " + members.size()), lx + 6, ly - 30, 0xFFCFD4E3, false);
            g.drawString(font, t("● Voice"), lx + lw - 44, ly - 30, 0xFF6FD99A, false);
            int px = lx + 6;
            for (JsonElement e : members) {
                JsonObject o = e.getAsJsonObject();
                boolean talk = o.get("talking").getAsBoolean();
                String n = o.get("name").getAsString();
                if (talk) box(g, px - 1, ly - 19, px + 13, ly - 5, 0xFF3FCF6E);
                box(g, px, ly - 18, px + 12, ly - 6, 0xFF2A3045);
                g.drawString(font, n.substring(0, 1).toUpperCase(), px + 3, ly - 16, 0xFFFFFFFF, false);
                px += 16;
                if (px > lx + lw - 50) break;
            }
            boolean muted = call.get("muted").getAsBoolean();
            button(g, lx + lw - 46, ly - 19, lx + lw - 26, ly - 5, "M", muted ? 0x55E5484D : 0x22FFFFFF, 0x44FFFFFF, muted ? 0xFFFF8F93 : 0xFFDFE3EE, mx, my, () -> Bridge.action("mute"));
            button(g, lx + lw - 24, ly - 19, lx + lw - 5, ly - 5, "x", 0x55E5484D, 0x88E5484D, 0xFFFF8F93, mx, my, () -> Bridge.action("hangup"));
            ly -= 38;
        }

        JsonArray hosts = st != null && st.has("hosts") ? st.getAsJsonArray("hosts") : null;
        if (hosts != null) {
            for (JsonElement e : hosts) {
                JsonObject h = e.getAsJsonObject();
                String hn = h.get("name").getAsString(), addr = h.get("addr").getAsString();
                panel(g, lx, ly - 22, lx + lw, ly);
                g.drawString(font, t(hn), lx + 6, ly - 18, 0xFFE9ECF5, false);
                g.drawString(font, t(addr.contains("e4mc") ? "Hosting a world" : "On " + addr), lx + 6, ly - 9, 0xFF8A92AB, false);
                button(g, lx + lw - 34, ly - 17, lx + lw - 6, ly - 5, "Join", 0xFF3A5BFF, 0xFF4A6BFF, 0xFFFFFFFF, mx, my, () -> join(hn, addr));
                ly -= 26;
            }
        }

        // ---- bottom right: continue playing ----
        int rw = 150, rx = width - 8 - rw, ry = height - 26;
        panel(g, rx, ry - 74, rx + rw, ry);
        g.drawString(font, t("CONTINUE PLAYING"), rx + 7, ry - 69, 0xFF7C849E, false);
        box(g, rx + 7, ry - 58, rx + 25, ry - 40, 0xFF2236CC);
        g.drawString(font, "V", rx + 13, ry - 53, 0xFFFFFFFF, false);
        String sname = lastServer != null ? lastServer.name : "No servers yet";
        String ssub = lastServer != null ? lastServer.ip : "Add one in Servers";
        g.drawString(font, t(sname), rx + 30, ry - 57, 0xFFE9ECF5, false);
        g.drawString(font, t(ssub), rx + 30, ry - 47, 0xFF8A92AB, false);
        button(g, rx + 7, ry - 35, rx + rw - 7, ry - 20, "Play", 0xFF3A5BFF, 0xFF4A6BFF, 0xFFFFFFFF, mx, my, () -> {
            if (lastServer != null) join(lastServer.name, lastServer.ip);
            else mc.setScreen(new JoinMultiplayerScreen(this));
        });
        int half = (rw - 17) / 2;
        button(g, rx + 7, ry - 17, rx + 7 + half, ry - 5, "Worlds", 0x14FFFFFF, 0x26FFFFFF, 0xFFCFD4E3, mx, my, () -> mc.setScreen(new SelectWorldScreen(this)));
        button(g, rx + rw - 7 - half, ry - 17, rx + rw - 7, ry - 5, "Servers", 0x14FFFFFF, 0x26FFFFFF, 0xFFCFD4E3, mx, my, () -> mc.setScreen(new JoinMultiplayerScreen(this)));

        // ---- footer ----
        g.drawString(font, t("VALTIC · Minecraft " + net.minecraft.SharedConstants.getCurrentVersion().getName()), 10, height - 12, 0x73C8CEE0, false);
        Component legal = t("Not affiliated with Mojang");
        g.drawString(font, legal, width - 10 - font.width(legal), height - 12, 0x73C8CEE0, false);
    }

    private void join(String name, String addr) {
        Minecraft mc = Minecraft.getInstance();
        ServerData data = new ServerData(name, addr, ServerData.Type.OTHER);
        ConnectScreen.startConnecting(this, mc, ServerAddress.parseString(addr), data, false, null);
    }

    @Override
    public boolean mouseClicked(double x, double y, int button) {
        if (button == 0) {
            for (int i = hits.size() - 1; i >= 0; i--) {
                Hit h = hits.get(i);
                if (h.in(x, y)) {
                    Minecraft.getInstance().getSoundManager().play(
                            net.minecraft.client.resources.sounds.SimpleSoundInstance.forUI(net.minecraft.sounds.SoundEvents.UI_BUTTON_CLICK, 1.0f));
                    h.run().run();
                    return true;
                }
            }
        }
        return super.mouseClicked(x, y, button);
    }
}
