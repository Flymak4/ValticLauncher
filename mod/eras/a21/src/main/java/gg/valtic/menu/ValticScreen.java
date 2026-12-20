package gg.valtic.menu;

import com.mojang.blaze3d.platform.NativeImage;
import net.minecraft.client.Minecraft;
import net.minecraft.client.gui.GuiGraphics;
import net.minecraft.client.gui.screens.ConnectScreen;
import net.minecraft.client.gui.screens.Screen;
import net.minecraft.client.gui.screens.multiplayer.JoinMultiplayerScreen;
import net.minecraft.client.gui.screens.options.OptionsScreen;
import net.minecraft.client.gui.screens.worldselection.SelectWorldScreen;
import net.minecraft.client.multiplayer.ServerData;
import net.minecraft.client.multiplayer.resolver.ServerAddress;
import net.minecraft.client.renderer.texture.DynamicTexture;
import net.minecraft.client.resources.sounds.SimpleSoundInstance;
import net.minecraft.network.chat.Component;
import net.minecraft.resources.ResourceLocation;
import net.minecraft.sounds.SoundEvents;

import java.io.ByteArrayInputStream;

/** Valtic title screen for Minecraft 1.20.5 – 1.21.1. */
public class ValticScreen extends Screen {
    private static final ResourceLocation BASE = ResourceLocation.fromNamespaceAndPath("valtic_menu", "menu/base");
    private static final ResourceLocation UI = ResourceLocation.fromNamespaceAndPath("valtic_menu", "menu/ui");
    private static final ResourceLocation PLAYER = ResourceLocation.fromNamespaceAndPath("valtic_menu", "menu/player");

    private int gen = -1;
    private MenuClient.Frame shown;
    private boolean hasPlayer;

    public ValticScreen() { super(Component.literal("Valtic")); }

    @Override
    protected void init() {
        Minecraft mc = Minecraft.getInstance();
        MenuClient.want(mc.getWindow().getWidth(), mc.getWindow().getHeight());
    }

    @Override
    public void resize(Minecraft mc, int w, int h) {
        super.resize(mc, w, h);
        MenuClient.want(mc.getWindow().getWidth(), mc.getWindow().getHeight());
    }

    private void upload() {
        if (MenuClient.gen == gen || MenuClient.frame == null) return;
        MenuClient.Frame f = MenuClient.frame;
        gen = MenuClient.gen;
        try {
            put(BASE, f.base);
            put(UI, f.ui);
            hasPlayer = f.player != null;
            if (hasPlayer) put(PLAYER, f.player);
            shown = f;
        } catch (Exception ignored) {
        }
    }

    private static void put(ResourceLocation id, byte[] png) throws Exception {
        NativeImage img = NativeImage.read(new ByteArrayInputStream(png));
        Minecraft.getInstance().getTextureManager().register(id, new DynamicTexture(img));
    }

    @Override
    public void renderBackground(GuiGraphics g, int mx, int my, float pt) {}

    @Override
    public void render(GuiGraphics g, int mx, int my, float pt) {
        upload();
        MenuClient.Frame f = shown;
        if (f == null) {
            renderPanorama(g, pt);
            return;
        }
        double s = Minecraft.getInstance().getWindow().getGuiScale();
        if (!f.bg) renderPanorama(g, pt);
        g.blit(BASE, 0, 0, width, height, 0, 0, f.w, f.h, f.w, f.h);
        if (hasPlayer) {
            int fr = MenuClient.playerFrame(f, mx * s, my * s);
            g.blit(PLAYER, (int) Math.round(f.px / s), (int) Math.round(f.py / s), (int) Math.round(f.pw / s), (int) Math.round(f.ph / s),
                    fr * f.pw, 0, f.pw, f.ph, f.pw * f.frames, f.ph);
        }
        g.blit(UI, 0, 0, width, height, 0, 0, f.w, f.h, f.w, f.h);
        MenuClient.Rect r = MenuClient.hit(f, mx * s, my * s);
        if (r != null && r.hover != 0) {
            int x0 = (int) Math.round(r.x / s), y0 = (int) Math.round(r.y / s);
            int x1 = (int) Math.round((r.x + r.w) / s), y1 = (int) Math.round((r.y + r.h) / s);
            int k = (int) Math.max(1, Math.round(r.r / s * 0.4));
            g.fill(x0 + k, y0, x1 - k, y1, r.hover);
            g.fill(x0, y0 + k, x0 + k, y1 - k, r.hover);
            g.fill(x1 - k, y0 + k, x1, y1 - k, r.hover);
        }
    }

    @Override
    public boolean mouseClicked(double x, double y, int button) {
        if (button == 0) {
            double s = Minecraft.getInstance().getWindow().getGuiScale();
            MenuClient.Rect r = MenuClient.hit(shown, x * s, y * s);
            if (r != null) {
                Minecraft.getInstance().getSoundManager().play(SimpleSoundInstance.forUI(SoundEvents.UI_BUTTON_CLICK, 1.0f));
                act(r.action);
                return true;
            }
        }
        return super.mouseClicked(x, y, button);
    }

    private void act(String a) {
        Minecraft mc = Minecraft.getInstance();
        switch (a) {
            case "play", "worlds" -> mc.setScreen(new SelectWorldScreen(this));
            case "servers" -> mc.setScreen(new JoinMultiplayerScreen(this));
            case "settings" -> mc.setScreen(new OptionsScreen(this, mc.options));
            case "quit" -> mc.stop();
            default -> {
                if (a.startsWith("join:")) {
                    String addr = a.substring(5);
                    ConnectScreen.startConnecting(this, mc, ServerAddress.parseString(addr), new ServerData(addr, addr, ServerData.Type.OTHER), false, null);
                } else {
                    Bridge.action(a);
                }
            }
        }
    }

    @Override
    public boolean shouldCloseOnEsc() { return false; }

    @Override
    public boolean isPauseScreen() { return false; }
}
