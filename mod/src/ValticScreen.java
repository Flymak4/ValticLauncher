package gg.valtic.menu;

// One source for every supported Minecraft version. mod/tools/build_target.py keeps
// the lines of the matching //#if branches (MC = 1.21.4 -> 12104, 26.4.1 -> 260401).

import com.mojang.blaze3d.platform.NativeImage;
import net.minecraft.client.Minecraft;
import net.minecraft.client.gui.screens.ConnectScreen;
import net.minecraft.client.gui.screens.Screen;
import net.minecraft.client.gui.screens.multiplayer.JoinMultiplayerScreen;
import net.minecraft.client.gui.screens.worldselection.SelectWorldScreen;
import net.minecraft.client.multiplayer.ServerData;
import net.minecraft.client.multiplayer.resolver.ServerAddress;
import net.minecraft.client.resources.sounds.SimpleSoundInstance;
import net.minecraft.network.chat.Component;
import net.minecraft.sounds.SoundEvents;
//#if MC>=260100
import net.minecraft.client.gui.GuiGraphicsExtractor;
//#else
import net.minecraft.client.gui.GuiGraphics;
//#endif
//#if MC>=12100
import net.minecraft.client.gui.screens.options.OptionsScreen;
//#else
import net.minecraft.client.gui.screens.OptionsScreen;
//#endif
//#if MC>=260400
import com.mojang.blaze3d.systems.RenderSystem;
import com.mojang.renderpearl.api.GpuFormat;
import com.mojang.renderpearl.api.commands.CommandEncoder;
import com.mojang.renderpearl.api.device.GpuDevice;
import com.mojang.renderpearl.api.textures.FilterMode;
import com.mojang.renderpearl.api.textures.GpuTexture;
import com.mojang.renderpearl.api.textures.GpuTextureView;
//#else
import net.minecraft.client.renderer.texture.DynamicTexture;
//#endif
//#if MC>=12111
import net.minecraft.resources.Identifier;
//#else
import net.minecraft.resources.ResourceLocation;
//#endif
//#if MC>=12102 && MC<12106
import net.minecraft.client.renderer.RenderType;
//#endif
//#if MC>=12109
import net.minecraft.client.input.MouseButtonEvent;
//#endif

import java.io.ByteArrayInputStream;

/** Valtic title screen: shows the pictures the launcher draws and sends clicks back. */
public class ValticScreen extends Screen {

    /** One picture from the launcher, uploaded as a game texture. */
    private static final class Tex {
        final int w, h;
//#if MC>=260400
        GpuTexture tex;
        GpuTextureView view;
//#elif MC>=12111
        Identifier id;
//#else
        ResourceLocation id;
//#endif

        Tex(String name, byte[] png) throws Exception {
//#if MC>=260400
            NativeImage img = NativeImage.read(png);
            w = img.getWidth();
            h = img.getHeight();
            GpuDevice dev = RenderSystem.getDevice();
            tex = dev.createTexture("valtic_menu_" + name, GpuTexture.USAGE_COPY_DST | GpuTexture.USAGE_TEXTURE_BINDING, GpuFormat.RGBA8_UNORM, w, h, 1, 1);
            CommandEncoder enc = dev.createCommandEncoder();
            img.writeToGpuTexture(enc, tex);
            enc.submit();
            img.close();
            view = dev.createTextureView(tex);
//#else
            NativeImage img = NativeImage.read(new ByteArrayInputStream(png));
            w = img.getWidth();
            h = img.getHeight();
//#if MC>=12111
            id = Identifier.fromNamespaceAndPath("valtic_menu", "menu/" + name);
//#elif MC>=12100
            id = ResourceLocation.fromNamespaceAndPath("valtic_menu", "menu/" + name);
//#else
            id = new ResourceLocation("valtic_menu", "menu/" + name);
//#endif
//#if MC>=12105
            DynamicTexture dt = new DynamicTexture(() -> "valtic_menu_" + name, img);
//#else
            DynamicTexture dt = new DynamicTexture(img);
//#endif
            Minecraft.getInstance().getTextureManager().register(id, dt);
//#endif
        }

        /** A blank texture the game fills every frame (player, fire loop). */
        NativeImage live;
//#if MC<260400
        DynamicTexture dt;
//#endif

        Tex(String name, int w, int h) {
            this.w = w;
            this.h = h;
            live = new NativeImage(w, h, true);
//#if MC>=260400
            GpuDevice dev = RenderSystem.getDevice();
            tex = dev.createTexture("valtic_menu_" + name, GpuTexture.USAGE_COPY_DST | GpuTexture.USAGE_TEXTURE_BINDING, GpuFormat.RGBA8_UNORM, w, h, 1, 1);
            view = dev.createTextureView(tex);
//#else
//#if MC>=12111
            id = Identifier.fromNamespaceAndPath("valtic_menu", "live/" + name);
//#elif MC>=12100
            id = ResourceLocation.fromNamespaceAndPath("valtic_menu", "live/" + name);
//#else
            id = new ResourceLocation("valtic_menu", "live/" + name);
//#endif
//#if MC>=12105
            dt = new DynamicTexture(() -> "valtic_menu_" + name, live);
//#else
            dt = new DynamicTexture(live);
//#endif
            Minecraft.getInstance().getTextureManager().register(id, dt);
//#endif
        }

        /** Copies ABGR pixels in and sends them to the graphics card. */
        void push(int[] abgr) {
            for (int y = 0, i = 0; y < h; y++) {
                for (int x = 0; x < w; x++, i++) {
//#if MC>=12105
                    live.setPixelABGR(x, y, abgr[i]);
//#elif MC>=12102
                    int v = abgr[i];
                    live.setPixel(x, y, (v & 0xFF00FF00) | ((v & 0xFF) << 16) | ((v >> 16) & 0xFF));
//#else
                    live.setPixelRGBA(x, y, abgr[i]);
//#endif
                }
            }
//#if MC>=260400
            CommandEncoder enc = RenderSystem.getDevice().createCommandEncoder();
            live.writeToGpuTexture(enc, tex);
            enc.submit();
//#else
            dt.upload();
//#endif
        }

        void close() {
//#if MC>=260400
            try { view.close(); } catch (Exception ignored) {}
            try { tex.close(); } catch (Exception ignored) {}
//#endif
        }
    }

    private int gen = -1;
    private MenuClient.Frame shown;
    private Tex base, ui;
    private Tex playerTex, animTex;
    private PlayerRaster raster;
    private int animShown = -1;
    private String rasterSkin = "";
    private final long start = System.nanoTime();
    private int lastMx = -1, lastMy = -1;
    private boolean wasDown = true;   // ignore a button already held when the menu opens
    private long lastClick;
    private volatile boolean pending;
    private int pendX, pendY;

    @Override
    public void tick() {
        super.tick();
        if (pending) {   // act outside of drawing
            pending = false;
            clickOnce(pendX, pendY);
        }
    }

    /** true: the friends screen (Right Shift), drawn over the game. */
    private final boolean social;
    private final Screen parent;

    public ValticScreen() { this(false, null); }

    public ValticScreen(boolean social, Screen parent) {
        super(Component.literal(social ? "Valtic Friends" : "Valtic"));
        this.social = social;
        this.parent = parent;
    }

    @Override
    protected void init() {
        Minecraft mc = Minecraft.getInstance();
        MenuClient.use(social ? "/social" : "/menu");
        MenuClient.want(mc.getWindow().getWidth(), mc.getWindow().getHeight());
    }

    @Override
    public void onClose() {
        if (social) {
            MenuClient.use("/menu");
            open(parent);
        } else {
            super.onClose();
        }
    }

    // ---- keyboard, read straight from the window so it works the same on every version ----

    // {glfw key, SDL scancode, normal char, shifted char (UK layout)}
    private static final int[][] KEYS;
    static {
        java.util.List<int[]> k = new java.util.ArrayList<>();
        for (int i = 0; i < 26; i++) k.add(new int[]{65 + i, 4 + i, 'a' + i, 'A' + i});
        String sh = "!\"£$%^&*(";
        for (int i = 0; i < 9; i++) k.add(new int[]{49 + i, 30 + i, '1' + i, sh.charAt(i)});
        k.add(new int[]{48, 39, '0', ')'});
        int[][] more = {{32, 44, ' ', ' '}, {45, 45, '-', '_'}, {61, 46, '=', '+'}, {91, 47, '[', '{'}, {93, 48, ']', '}'},
                {92, 50, '#', '~'}, {92, 49, '#', '~'}, {59, 51, ';', ':'}, {39, 52, '\'', '@'}, {96, 53, '`', '¬'},
                {44, 54, ',', '<'}, {46, 55, '.', '>'}, {47, 56, '/', '?'}, {161, 100, '\\', '|'}};
        for (int[] m : more) k.add(m);
        KEYS = k.toArray(new int[0][]);
    }
    static final int[] K_ENTER = {257, 40}, K_PAD_ENTER = {335, 88}, K_BACK = {259, 42}, K_LSHIFT = {340, 225}, K_RSHIFT = {344, 229};

    private static java.lang.reflect.Method sdlKeys;

    /** Is this key held right now? k = {glfw key, SDL scancode}. */
    static boolean keyDown(int[] k) {
        try {
//#if MC>=260300
            if (sdlKeys == null) {
                for (java.lang.reflect.Method m : Class.forName("org.lwjgl.sdl.SDLKeyboard").getMethods())
                    if (m.getName().equals("SDL_GetKeyboardState") && m.getParameterCount() <= 1) { sdlKeys = m; break; }
            }
            Object r = sdlKeys.getParameterCount() == 0 ? sdlKeys.invoke(null)
                    : sdlKeys.invoke(null, org.lwjgl.BufferUtils.createIntBuffer(1));
            java.nio.ByteBuffer b = (java.nio.ByteBuffer) r;
            return b != null && k[1] < b.capacity() && b.get(k[1]) != 0;
//#elif MC>=12109
            return org.lwjgl.glfw.GLFW.glfwGetKey(Minecraft.getInstance().getWindow().handle(), k[0]) == 1;
//#else
            return org.lwjgl.glfw.GLFW.glfwGetKey(Minecraft.getInstance().getWindow().getWindow(), k[0]) == 1;
//#endif
        } catch (Throwable t) {
            return false;
        }
    }

    private static boolean rsHeld = true, rsOther;

    /** Right Shift tapped on its own (released with no other key pressed meanwhile). */
    static boolean rightShiftTapped() {
        boolean down = keyDown(K_RSHIFT);
        boolean tapped = false;
        if (down) {
            if (!rsHeld) rsOther = false;
            for (int[] k : KEYS) if (keyDown(k)) { rsOther = true; break; }
        } else if (rsHeld && !rsOther) {
            tapped = true;
        }
        if (!down && rsHeld) rsOther = true;   // reset for next time
        rsHeld = down;
        return tapped;
    }

    /** Called every game tick by the loader entrypoint: Right Shift opens the friends screen. */
    public static void clientTick() {
        if (!Bridge.available()) return;
        Minecraft mc = Minecraft.getInstance();
//#if MC>=260200
        Screen cur = mc.gui.screen();
//#else
        Screen cur = mc.screen;
//#endif
        if (cur instanceof ValticScreen) return;   // it polls itself every frame
        if (rightShiftTapped() && cur == null && mc.level != null) open(new ValticScreen(true, null));
    }

    private final java.util.Map<Integer, Long> keyAt = new java.util.HashMap<>();
    private boolean keysReady;

    /** Typing in the friends screen: sends letters, Backspace and Enter to the launcher. */
    private void pollTyping() {
        long now = System.currentTimeMillis();
        boolean shift = keyDown(K_LSHIFT) || keyDown(K_RSHIFT);
        StringBuilder typed = new StringBuilder();
        for (int i = 0; i < KEYS.length; i++) {
            if (rep(i, keyDown(KEYS[i]), now)) typed.append((char) (shift ? KEYS[i][3] : KEYS[i][2]));
        }
        boolean back = rep(1000, keyDown(K_BACK), now);
        boolean enter = rep(1001, keyDown(K_ENTER) || keyDown(K_PAD_ENTER), now);
        if (!keysReady) { keysReady = true; return; }   // ignore keys already held when it opened
        if (typed.length() > 0) Bridge.action("s:type:" + typed);
        if (back) Bridge.action("s:back");
        if (enter) Bridge.action("s:enter");
    }

    /** Key press with auto-repeat: true on the press, then every 35 ms after 450 ms held. */
    private boolean rep(int id, boolean down, long now) {
        Long at = keyAt.get(id);
        if (!down) { keyAt.remove(id); return false; }
        if (at == null) { keyAt.put(id, now); return true; }
        if (now - at >= 450) { keyAt.put(id, now - 450 + 35); return true; }
        return false;
    }

    private void upload() {
        if (MenuClient.gen == gen || MenuClient.frame == null) return;
        MenuClient.Frame f = MenuClient.frame;
        gen = MenuClient.gen;
        try {
            Tex b = social ? base : shown != null && base != null && shown.baseKey.equals(f.baseKey) ? base : new Tex("base", f.base);
            Tex u = new Tex("ui", f.ui);
            if (base != null && b != base) base.close();
            if (ui != null) ui.close();
            base = b; ui = u;
            shown = f;
        } catch (Exception ignored) {
        }
    }

//#if MC>=260100
    private void draw(GuiGraphicsExtractor g, Tex t, int x, int y, int w, int h, int u0, int v0, int uw, int vh) {
//#else
    private void draw(GuiGraphics g, Tex t, int x, int y, int w, int h, int u0, int v0, int uw, int vh) {
//#endif
        float fu0 = u0 / (float) t.w, fu1 = (u0 + uw) / (float) t.w, fv0 = v0 / (float) t.h, fv1 = (v0 + vh) / (float) t.h;
//#if MC>=260400
        g.blit(t.view, RenderSystem.getSamplerCache().getClampToEdge(FilterMode.NEAREST), x, y, x + w, y + h, fu0, fu1, fv0, fv1);
//#elif MC>=12106
        g.blit(t.id, x, y, x + w, y + h, fu0, fu1, fv0, fv1);
//#elif MC>=12102
        g.blit(RenderType::guiTextured, t.id, x, y, (float) u0, (float) v0, w, h, uw, vh, t.w, t.h);
//#else
        g.blit(t.id, x, y, w, h, (float) u0, (float) v0, uw, vh, t.w, t.h);
//#endif
    }

//#if MC>=260400
    @Override
    public void extractBackground(GuiGraphicsExtractor g) {}

    @Override
    public void extractRenderState(GuiGraphicsExtractor g) {
        int mx = g.mouseX(), my = g.mouseY();
        float pt = 0;
//#elif MC>=260100
    @Override
    public void extractBackground(GuiGraphicsExtractor g, int mx, int my, float pt) {}

    @Override
    public void extractRenderState(GuiGraphicsExtractor g, int mx, int my, float pt) {
//#elif MC>=12002
    @Override
    public void renderBackground(GuiGraphics g, int mx, int my, float pt) {}

    @Override
    public void render(GuiGraphics g, int mx, int my, float pt) {
//#else
    @Override
    public void renderBackground(GuiGraphics g) {}

    @Override
    public void render(GuiGraphics g, int mx, int my, float pt) {
//#endif
        upload();
        lastMx = mx;
        lastMy = my;
        // Backup click detection: read the left mouse button straight from the window,
        // in case this Minecraft version doesn't pass clicks to the screen.
        boolean down = leftDown();
        if (down && !wasDown) { pendX = mx; pendY = my; pending = true; }
        wasDown = down;
        MenuClient.Frame f = shown;
        if (social) {
            if (Minecraft.getInstance().level == null) panorama(g, pt);
            g.fill(0, 0, width, height, 0x99000000);
            pollTyping();
            if (rightShiftTapped()) { onClose(); return; }
        } else {
            if (rightShiftTapped()) { open(new ValticScreen(true, this)); return; }
            if (f == null || !f.bg) panorama(g, pt);
        }
        if (f == null || ui == null) return;
        double s = scale();
        if (!social) draw(g, base, 0, 0, width, height, 0, 0, base.w, base.h);
        if (!social) {
            drawAnim(g, f, s);
            drawPlayer(g, f, s, mx, my);
        }
        draw(g, ui, 0, 0, width, height, 0, 0, ui.w, ui.h);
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

//#if MC>=260100
    private void drawAnim(GuiGraphicsExtractor g, MenuClient.Frame f, double s) {
//#else
    private void drawAnim(GuiGraphics g, MenuClient.Frame f, double s) {
//#endif
        MenuClient.Anim a = MenuClient.anim;
        if (a == null || f.aw <= 0 || !f.bg) return;
        try {
            if (animTex == null || animTex.w != a.w || animTex.h != a.h) {
                if (animTex != null) animTex.close();
                animTex = new Tex("anim", a.w, a.h);
                animShown = -1;
            }
            int idx = (int) (((System.nanoTime() - start) / 1e9) * a.fps) % a.n;
            if (idx != animShown) {
                animTex.push(a.frames[idx]);
                animShown = idx;
            }
            draw(g, animTex, (int) Math.round(f.ax / s), (int) Math.round(f.ay / s), (int) Math.round(f.aw / s), (int) Math.round(f.ah / s), 0, 0, a.w, a.h);
        } catch (Exception ignored) {
        }
    }

//#if MC>=260100
    private void drawPlayer(GuiGraphicsExtractor g, MenuClient.Frame f, double s, int mx, int my) {
//#else
    private void drawPlayer(GuiGraphics g, MenuClient.Frame f, double s, int mx, int my) {
//#endif
        int[] skin = MenuClient.skin;
        if (skin == null || f.pw <= 0 || f.ph <= 0) return;
        try {
            double k = Math.min(1.0, 640.0 / f.ph);
            int rw = Math.max(8, (int) (f.pw * k)), rh = Math.max(8, (int) (f.ph * k));
            if (raster == null || raster.w != rw || raster.h != rh) {
                raster = new PlayerRaster(rw, rh);
                rasterSkin = "";
                if (playerTex != null) playerTex.close();
                playerTex = new Tex("player", rw, rh);
            }
            if (!rasterSkin.equals(MenuClient.skinKey + f.slim)) {
                raster.setSkin(skin, MenuClient.skinW, MenuClient.skinH, f.slim);
                rasterSkin = MenuClient.skinKey + f.slim;
            }
            double headX = f.px + f.pw / 2.0, headY = f.py + f.ph - 30.0 * f.ph / 36.0;
            raster.update(mx * s, my * s, headX, headY, f.w);
            playerTex.push(raster.px);
            draw(g, playerTex, (int) Math.round(f.px / s), (int) Math.round(f.py / s), (int) Math.round(f.pw / s), (int) Math.round(f.ph / s), 0, 0, rw, rh);
        } catch (Exception ignored) {
        }
    }

//#if MC>=260100
    private void panorama(GuiGraphicsExtractor g, float pt) {
//#if MC>=260400
        extractPanorama(g);
//#else
        extractPanorama(g, pt);
//#endif
    }
//#else
    private void panorama(GuiGraphics g, float pt) {
//#if MC>=12005
        renderPanorama(g, pt);
//#else
        g.fill(0, 0, width, height, 0xFF0A0D16);
//#endif
    }
//#endif

    /** Picture pixels per screen unit (the picture always fills the screen). */
    private double scale() {
        MenuClient.Frame f = shown;
        if (f != null && width > 0) return f.w / (double) width;
        return (double) Minecraft.getInstance().getWindow().getGuiScale();
    }

    private static java.lang.reflect.Method sdlState;

    private static boolean leftDown() {
        try {
//#if MC>=260300
            if (sdlState == null)
                sdlState = Class.forName("org.lwjgl.sdl.SDLMouse").getMethod("SDL_GetMouseState", java.nio.FloatBuffer.class, java.nio.FloatBuffer.class);
            return (((Number) sdlState.invoke(null, null, null)).intValue() & 1) != 0;
//#elif MC>=12109
            return org.lwjgl.glfw.GLFW.glfwGetMouseButton(Minecraft.getInstance().getWindow().handle(), 0) == 1;
//#else
            return org.lwjgl.glfw.GLFW.glfwGetMouseButton(Minecraft.getInstance().getWindow().getWindow(), 0) == 1;
//#endif
        } catch (Throwable t) {
            return false;
        }
    }

    /** One click, whichever way it was noticed first. */
    private boolean clickOnce(double x, double y) {
        long now = System.currentTimeMillis();
        if (now - lastClick < 250) return true;
        boolean hit = click(x, y);
        if (hit) lastClick = now;
        return hit;
    }

//#if MC>=12109
    @Override
    public boolean mouseClicked(MouseButtonEvent e, boolean doubled) {
        if (e.button() == 0 && clickOnce(lastMx >= 0 ? lastMx : e.x(), lastMy >= 0 ? lastMy : e.y())) return true;
        return super.mouseClicked(e, doubled);
    }
//#else
    @Override
    public boolean mouseClicked(double x, double y, int button) {
        if (button == 0 && clickOnce(lastMx >= 0 ? lastMx : x, lastMy >= 0 ? lastMy : y)) return true;
        return super.mouseClicked(x, y, button);
    }
//#endif

    private boolean click(double x, double y) {
        double s = scale();
        MenuClient.Rect r = MenuClient.hit(shown, x * s, y * s);
        if (r == null) return false;
        Minecraft mc = Minecraft.getInstance();
//#if MC>=260400
        mc.getSoundManager().play(SimpleSoundInstance.forUI(SoundEvents.UI_BUTTON_CLICK));
//#else
        mc.getSoundManager().play(SimpleSoundInstance.forUI(SoundEvents.UI_BUTTON_CLICK, 1.0f));
//#endif
        act(r.action);
        return true;
    }

    static void open(Screen s) {
        Minecraft mc = Minecraft.getInstance();
//#if MC>=260200
        mc.gui.setScreen(s);
//#else
        mc.setScreen(s);
//#endif
    }

    private void act(String a) {
        Minecraft mc = Minecraft.getInstance();
        switch (a) {
            case "play", "worlds" -> open(new SelectWorldScreen(this));
            case "servers_mc" -> open(new JoinMultiplayerScreen(this));
//#if MC>=260100 && MC<260300
            case "settings" -> open(new OptionsScreen(this, mc.options, false));
//#else
            case "settings" -> open(new OptionsScreen(this, mc.options));
//#endif
            case "quit" -> mc.stop();
            default -> {
                if (a.startsWith("chat:")) {
                    if (a.length() > 5) Bridge.action("s:sel:" + a.substring(5));
                    open(new ValticScreen(true, this));
                } else if (a.startsWith("join:")) {
                    String addr = a.substring(5);
//#if MC>=12002
                    ServerData data = new ServerData(addr, addr, ServerData.Type.OTHER);
//#else
                    ServerData data = new ServerData(addr, addr, false);
//#endif
//#if MC>=12005
                    ConnectScreen.startConnecting(this, mc, ServerAddress.parseString(addr), data, false, null);
//#else
                    ConnectScreen.startConnecting(this, mc, ServerAddress.parseString(addr), data, false);
//#endif
                } else {
                    Bridge.action(a);
                }
            }
        }
    }

    @Override
    public void removed() {
        super.removed();
        if (playerTex != null) { playerTex.close(); playerTex = null; raster = null; }
        if (animTex != null) { animTex.close(); animTex = null; }
    }

    @Override
    public boolean shouldCloseOnEsc() { return social; }

    @Override
    public boolean isPauseScreen() { return false; }
}
