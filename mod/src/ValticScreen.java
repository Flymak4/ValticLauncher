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
    private Tex playerTex, animTex, panelTex;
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

    private final long openedAt = System.currentTimeMillis();
    private boolean rsFirst = true, rsBlocked;

    /** A Right Shift tap that started while this screen was open (a press carried over from
     *  the game, a loading screen or the last screen doesn't count). */
    private boolean menuTapHere() {
        boolean down = keyDown(ValticHud.key("menu"));
        if (rsFirst) { rsFirst = false; rsBlocked = down; }
        boolean tap = rightShiftTapped();
        if (rsBlocked) { if (!down) rsBlocked = false; return false; }
        return tap && System.currentTimeMillis() - openedAt > 800;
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
        MenuClient.visible = true;
        MenuClient.kick();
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
    /** The character key i types: letters follow Shift and Caps Lock, other keys just Shift. */
    static char keyChar(int i, boolean shift, boolean caps) {
        int[] k = KEYS[i];
        boolean letter = k[2] >= 'a' && k[2] <= 'z';
        return (char) ((letter ? shift ^ caps : shift) ? k[3] : k[2]);
    }

    static final int[] K_CAPS = {280, 57};
    private static boolean capsToggle, capsWasDown;
    private static long capsAt;
    private static boolean capsCached;
    private static java.lang.reflect.Method sdlMods;
    private static final boolean WINDOWS = System.getProperty("os.name", "").toLowerCase().startsWith("windows");

    /** Is Caps Lock on? Asks the system where it can; otherwise counts Caps Lock presses. */
    static boolean capsOn() {
        boolean down = keyDown(K_CAPS);
        if (down && !capsWasDown) capsToggle = !capsToggle;
        capsWasDown = down;
//#if MC>=260300
        try {
            if (sdlMods == null) for (java.lang.reflect.Method m : Class.forName("org.lwjgl.sdl.SDLKeyboard").getMethods())
                if (m.getName().equals("SDL_GetModState") && m.getParameterCount() == 0) { sdlMods = m; break; }
            if (sdlMods != null) return (((Number) sdlMods.invoke(null)).intValue() & 0x2000) != 0;
        } catch (Throwable ignored) {
        }
//#endif
        long now = System.currentTimeMillis();
        if (!WINDOWS) return capsToggle;   // AWT can clash with the game window outside Windows
        if (now - capsAt > 250 || down) {
            capsAt = now;
            try {
                capsCached = java.awt.Toolkit.getDefaultToolkit().getLockingKeyState(java.awt.event.KeyEvent.VK_CAPS_LOCK);
                capsToggle = capsCached;
            } catch (Throwable t) {
                capsCached = capsToggle;
            }
        }
        return capsCached;
    }

    static final int[] K_ENTER = {257, 40}, K_PAD_ENTER = {335, 88}, K_BACK = {259, 42}, K_LSHIFT = {340, 225}, K_RSHIFT = {344, 229};

    // keys a hotkey can be set to, beyond letters/numbers/symbols: {glfw, SDL}
    private static final int[][] SPECIAL = {{258, 43}, {280, 57}, {340, 225}, {344, 229}, {341, 224}, {345, 228}, {342, 226}, {346, 230},
            {290, 58}, {291, 59}, {292, 60}, {293, 61}, {294, 62}, {295, 63}, {296, 64}, {297, 65}, {298, 66}, {299, 67}, {300, 68}, {301, 69},
            {260, 73}, {261, 76}, {268, 74}, {269, 77}, {266, 75}, {267, 78}, {262, 79}, {263, 80}, {264, 81}, {265, 82}};
    private static final String[] SPECIAL_NAMES = {"TAB", "CAPS", "L-SHIFT", "R-SHIFT", "L-CTRL", "R-CTRL", "L-ALT", "R-ALT",
            "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12",
            "INSERT", "DELETE", "HOME", "END", "PG UP", "PG DOWN", "RIGHT", "LEFT", "DOWN", "UP"};

    /** The key being held right now, for setting a hotkey: {glfw, SDL} plus its name, or null. */
    static Object[] heldKey() {
        for (int i = 0; i < SPECIAL.length; i++) if (keyDown(SPECIAL[i])) return new Object[]{SPECIAL[i], SPECIAL_NAMES[i]};
        for (int[] k : KEYS) if (k[0] != 32 && keyDown(k)) return new Object[]{new int[]{k[0], k[1]}, String.valueOf((char) k[3] >= 'A' && (char) k[3] <= 'Z' ? (char) k[3] : (char) k[2]).toUpperCase()};
        if (keyDown(new int[]{32, 44})) return new Object[]{new int[]{32, 44}, "SPACE"};
        return null;
    }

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

    private static java.lang.reflect.Method sdlMouse;

    /** Is a mouse button held right now? (0 left, 1 right) */
    static boolean mouseDown(int button) {
        try {
//#if MC>=260300
            if (sdlMouse == null) {
                for (java.lang.reflect.Method m : Class.forName("org.lwjgl.sdl.SDLMouse").getMethods())
                    if (m.getName().equals("SDL_GetMouseState") && m.getParameterCount() == 2
                            && m.getParameterTypes()[0] == java.nio.FloatBuffer.class) { sdlMouse = m; break; }
            }
            int mask = ((Number) sdlMouse.invoke(null, org.lwjgl.BufferUtils.createFloatBuffer(1), org.lwjgl.BufferUtils.createFloatBuffer(1))).intValue();
            return (mask & (button == 0 ? 1 : 4)) != 0;   // SDL_BUTTON_LMASK / RMASK
//#elif MC>=12109
            return org.lwjgl.glfw.GLFW.glfwGetMouseButton(Minecraft.getInstance().getWindow().handle(), button) == 1;
//#else
            return org.lwjgl.glfw.GLFW.glfwGetMouseButton(Minecraft.getInstance().getWindow().getWindow(), button) == 1;
//#endif
        } catch (Throwable t) {
            return false;
        }
    }

    private static boolean rsHeld = true, rsOther = true;   // never counts as a tap on the first tick

    /** Right Shift tapped on its own (released with no other key pressed meanwhile). */
    static boolean rightShiftTapped() {
        boolean down = keyDown(ValticHud.key("menu"));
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
        voiceTick(mc);
        if (cur instanceof ValticScreen) return;   // it polls itself every frame
        if (rightShiftTapped() && cur == null && mc.level != null) {
            open(new ValticHudScreen());   // Valtic mods + friends
        }
    }

    private static int voiceTicks;
    private static boolean vHeld = true, wpHeld = true, pttMode;
    private static long pttSent;
    /** Push-to-talk key held right now (the voice HUD shows "Talking"). */
    public static volatile boolean pttHeld;
    static final int[] K_V = {86, 25};

    /** Valtic Voice: tell the launcher where we are on a server (5 times a second); V mutes. */
    private static void voiceTick(Minecraft mc) {
        try {
            boolean v = keyDown(ValticHud.key("mute"));
//#if MC>=260200
            boolean free = mc.gui.screen() == null;
//#else
            boolean free = mc.screen == null;
//#endif
            if (v && !vHeld && free) Bridge.action("pvmute");
            vHeld = v;
            // push to talk: tell the launcher when the key goes down/up, and every few seconds whether it's on
            boolean pttOn = ValticHud.on("ptt");
            boolean p = pttOn && free && keyDown(ValticHud.key("ptt"));
            if (p != pttHeld) { pttHeld = p; Bridge.action(p ? "pvptt:talk" : "pvptt:quiet"); }
            long nowMs = System.currentTimeMillis();
            if (pttOn != pttMode || nowMs - pttSent > 3000) {
                pttMode = pttOn;
                pttSent = nowMs;
                Bridge.action(pttOn ? "pvptt:mode:1" : "pvptt:mode:0");
            }
            // add a waypoint where you stand
            boolean w = keyDown(ValticHud.key("waypoint"));
            if (w && !wpHeld && free && mc.player != null) ValticMap.addHere();
            wpHeld = w;
            if (++voiceTicks % 4 != 0 || mc.player == null || mc.level == null) return;
            net.minecraft.client.multiplayer.ServerData sd = mc.getCurrentServer();
            if (sd == null || mc.isLocalServer()) return;
            Bridge.pos(sd.ip.toLowerCase(java.util.Locale.ROOT), mc.level.dimension().toString(),
                    mc.player.getX(), mc.player.getEyeY(), mc.player.getZ(), mc.player.getYRot());
        } catch (Throwable ignored) {
        }
    }

    private final java.util.Map<Integer, Long> keyAt = new java.util.HashMap<>();
    private boolean keysReady;

    /** What you're typing in the friends screen. Kept here and drawn by the game, so it's instant. */
    private final StringBuilder draft = new StringBuilder();
    private final boolean[] selAll = new boolean[1];   // Ctrl+A: everything selected
    /** True after the message box is clicked: only then do keys type into it. */
    private boolean typing;

    /** Typing in the friends screen: letters and Backspace edit the draft, Enter sends it. */
    private void pollTyping() {
        long now = System.currentTimeMillis();
        boolean shift = keyDown(K_LSHIFT) || keyDown(K_RSHIFT);
        StringBuilder typed = new StringBuilder();
        boolean caps = capsOn();
        for (int i = 0; i < KEYS.length; i++) {
            if (rep(i, keyDown(KEYS[i]), now)) typed.append(keyChar(i, shift, caps));
        }
        boolean back = rep(1000, keyDown(K_BACK), now);
        boolean enter = rep(1001, keyDown(K_ENTER) || keyDown(K_PAD_ENTER), now);
        if (!keysReady) { keysReady = true; return; }   // ignore keys already held when it opened
        if (!typing) return;
        if (ctrlEdit(draft, selAll, keyAt, 300, false)) { typed.setLength(0); back = false; }
        if (selAll[0] && (typed.length() > 0 || back)) { draft.setLength(0); selAll[0] = false; back = false; }
        if (typed.length() > 0 && draft.length() < 300) draft.append(typed);
        if (back && draft.length() > 0) draft.setLength(draft.length() - 1);
        if (enter && draft.toString().trim().length() > 0) {
            MenuClient.Frame f = shown;
            String act = f != null && f.inputAct != null && !f.inputAct.isEmpty() ? f.inputAct : "s:send:";
            Bridge.action(act + draft.toString().trim());
            draft.setLength(0);
            selAll[0] = false;
            if (!social) typing = false;
        }
    }

    /** Draws the draft (or a hint) inside the launcher's input box. */
//#if MC>=260100
    private void drawDraft(GuiGraphicsExtractor g, MenuClient.Frame f, double s) {
//#else
    private void drawDraft(GuiGraphics g, MenuClient.Frame f, double s) {
//#endif
        if (f.iw <= 0) return;
        Minecraft mc = Minecraft.getInstance();
        int x = (int) Math.round(f.ix / s), w = (int) Math.round(f.iw / s);
        int pad = Math.max(1, (int) Math.round(height * 10 / 720.0));   // the launcher's own box padding, in GUI units
        int bx0 = x - pad, by0 = (int) Math.round(f.iy / s), bx1 = x + w + pad, by1 = (int) Math.round((f.iy + f.ih) / s);
        if (typing) { // bright outline so it's obvious the box is active
            int c = 0xFF4F8CFF;
            g.fill(bx0, by0, bx1, by0 + 1, c);
            g.fill(bx0, by1 - 1, bx1, by1, c);
            g.fill(bx0, by0, bx0 + 1, by1, c);
            g.fill(bx1 - 1, by0, bx1, by1, c);
            g.fill(bx0 + 1, by0 + 1, bx1 - 1, by1 - 1, 0x224F8CFF);
        }
        String t = draft.toString();
        int col = 0xFFF1F3FA;
        if (t.isEmpty() && !typing) {
            t = f.inputHint != null && !f.inputHint.isEmpty() ? f.inputHint : "Click here to type a message";
            col = 0xFF6F7792;
        }
        // The box is sized to the window, not to the GUI scale, so the text is too: whole screen
        // pixels per font pixel (sharp), smaller if the hint wouldn't fit.
        int px = Math.max(1, (int) Math.round(f.ih * 0.34 / 8));
        while (px > 1 && f.inputHint != null && mc.font.width(f.inputHint) * px > f.iw) px--;
        float k = (float) (px / s);
        w = f.iw / px;                       // room for text, in font pixels
        float tx = (float) (f.ix / s), ty = (float) ((f.iy + f.ih / 2.0 - 4 * px) / s);
//#if MC>=12106
        g.pose().pushMatrix();
        g.pose().translate(tx, ty);
        g.pose().scale(k, k);
//#else
        g.pose().pushPose();
        g.pose().translate(tx, ty, 0);
        g.pose().scale(k, k, 1);
//#endif
        if (!draft.toString().isEmpty() || typing) {
            if (selAll[0] && !t.isEmpty()) {
                String vis = t;
                while (vis.length() > 1 && mc.font.width(vis) > w) vis = vis.substring(1);
                g.fill(-1, -1, mc.font.width(vis) + 1, 9, 0xAA3B66F5);
            } else if ((System.currentTimeMillis() / 500) % 2 == 0) t += "_";
            while (t.length() > 1 && mc.font.width(t) > w) t = t.substring(1);
        } else {
            while (t.length() > 1 && mc.font.width(t) > w) t = t.substring(0, t.length() - 1);
        }
//#if MC>=260100
        g.text(mc.font, t, 0, 0, col);
//#else
        g.drawString(mc.font, t, 0, 0, col);
//#endif
//#if MC>=12106
        g.pose().popMatrix();
//#else
        g.pose().popPose();
//#endif
    }

    static final int[] K_LCTRL = {341, 224}, K_RCTRL = {345, 228}, K_A = {65, 4}, K_C = {67, 6}, K_X = {88, 27}, K_PASTE = {86, 25};

    static boolean ctrlDown() { return keyDown(K_LCTRL) || keyDown(K_RCTRL); }

    /** Ctrl+A select all, Ctrl+C copy, Ctrl+X cut, Ctrl+V paste. Returns true while Ctrl is held
     *  (so the letter keys don't also type). */
    static boolean ctrlEdit(StringBuilder b, boolean[] sel, java.util.Map<Integer, Long> at, int max, boolean nameOnly) {
        if (!ctrlDown()) return false;
        long now = System.currentTimeMillis();
        Minecraft mc = Minecraft.getInstance();
        if (repAt(at, 2001, keyDown(K_A), now)) sel[0] = b.length() > 0;
        if (repAt(at, 2002, keyDown(K_C), now) && b.length() > 0) {
            try { mc.keyboardHandler.setClipboard(b.toString()); } catch (Throwable ignored) {}
        }
        if (repAt(at, 2003, keyDown(K_X), now) && b.length() > 0) {
            try { mc.keyboardHandler.setClipboard(b.toString()); } catch (Throwable ignored) {}
            b.setLength(0);
            sel[0] = false;
        }
        if (repAt(at, 2004, keyDown(K_PASTE), now)) {
            String clip = "";
            try { clip = mc.keyboardHandler.getClipboard(); } catch (Throwable ignored) {}
            if (clip == null) clip = "";
            StringBuilder ok = new StringBuilder();
            for (char ch : clip.toCharArray()) {
                if (nameOnly ? (Character.isLetterOrDigit(ch) || ch == '_') : (ch >= ' ' && ch != 127)) ok.append(ch);
            }
            if (sel[0]) { b.setLength(0); sel[0] = false; }
            for (int i = 0; i < ok.length() && b.length() < max; i++) b.append(ok.charAt(i));
        }
        return true;
    }

    /** Typing for other Valtic screens (Right Shift > Add friend): returns the letters typed this frame;
     *  out[0] = Backspace, out[1] = Enter. */
    static String typeKeys(java.util.Map<Integer, Long> at, boolean[] out) {
        long now = System.currentTimeMillis();
        boolean shift = keyDown(K_LSHIFT) || keyDown(K_RSHIFT);
        StringBuilder t = new StringBuilder();
        boolean caps = capsOn();
        for (int i = 0; i < KEYS.length; i++) if (repAt(at, i, keyDown(KEYS[i]), now)) t.append(keyChar(i, shift, caps));
        out[0] = repAt(at, 1000, keyDown(K_BACK), now);
        out[1] = repAt(at, 1001, keyDown(K_ENTER) || keyDown(K_PAD_ENTER), now);
        return t.toString();
    }

    private static boolean repAt(java.util.Map<Integer, Long> keyAt, int id, boolean down, long now) {
        Long at = keyAt.get(id);
        if (!down) { keyAt.remove(id); return false; }
        if (at == null) { keyAt.put(id, now); return true; }
        if (now - at >= 450) { keyAt.put(id, now - 450 + 35); return true; }
        return false;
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
            Tex pt = f.panel != null ? new Tex("panel", f.panel) : null;
            if (panelTex != null) panelTex.close();
            panelTex = pt;
            if (shown == null || shown.panelKey.isEmpty()) panelAt = System.nanoTime();
            shown = f;
        } catch (Throwable e) {
            MenuClient.logOnce((social ? "social" : "menu") + " texture", e);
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
            if (menuTapHere() && !(typing && draft.length() > 0)) { onClose(); return; }
        } else {
            if (f != null && f.iw > 0) pollTyping(); else typing = false;
            if (menuTapHere() && !(typing && draft.length() > 0)) { open(new ValticScreen(true, this)); return; }
            if (f == null || !f.bg) panorama(g, pt);
        }
        if (f == null || ui == null) return;
        double s = scale();
        long nowNs = System.nanoTime();
        double dt = Math.min(0.1, (nowNs - lastFrame) / 1e9);
        lastFrame = nowNs;
        boolean ward = "wardrobe".equals(f.mode);
        double zk = 1 - Math.exp(-dt * 6);
        zoom += ((ward ? f.zoom : 1.0) - zoom) * zk;
        if (!social) {
            if (zoom > 1.001) {
                double zx = f.px + f.pw / 2.0, zy = f.py + f.ph * 0.55;
                int uw = (int) (base.w / zoom), vh = (int) (base.h / zoom);
                int u0 = (int) Math.max(0, Math.min(base.w - uw, zx - zx / zoom));
                int v0 = (int) Math.max(0, Math.min(base.h - vh, zy - zy / zoom));
                draw(g, base, 0, 0, width, height, u0, v0, uw, vh);
            } else {
                draw(g, base, 0, 0, width, height, 0, 0, base.w, base.h);
            }
        }
        if (!social) {
            if (zoom < 1.01) drawAnim(g, f, s);
            drawPlayer(g, f, s, mx, my, dt);
        }
        draw(g, ui, 0, 0, width, height, 0, 0, ui.w, ui.h);
        if (social || (f != null && f.iw > 0)) drawDraft(g, f, s);
        if (panelTex != null && f.qw > 0 && ward) {
            double t = Math.min(1, (nowNs - panelAt) / 1e9 / 0.35);
            double e = 1 - Math.pow(1 - t, 3);
            int off = (int) Math.round((1 - e) * (f.qw + 60) / s);
            draw(g, panelTex, off, 0, width, height, 0, 0, panelTex.w, panelTex.h);
        }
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

    private long lastFrame = System.nanoTime(), panelAt;
    private double zoom = 1;
    private double rx = -1, ry, rw, rh;          // shown player spot (window px), eases to the layout's
    private double spin, dragX;
    private boolean dragging, wasDrag;
    private String wornKey = "";                  // skin key on the raster
    private int[] nextSkin;                       // skin waiting to walk in
    private int nextW, nextH;
    private boolean nextSlim;
    private String nextKey = "";
    private double walkT = -1;                    // walk-off/on clock (s), -1 = still
    private String capeShown = "";
    private long lastRaster;
    private static long nowNs() { return System.nanoTime(); }
    private static final double SIDE = -Math.PI / 2 + 0.45;   // side-on, facing left

//#if MC>=260100
    private void drawPlayer(GuiGraphicsExtractor g, MenuClient.Frame f, double s, int mx, int my, double dt) {
//#else
    private void drawPlayer(GuiGraphics g, MenuClient.Frame f, double s, int mx, int my, double dt) {
//#endif
        int[] skin = MenuClient.skin;
        if (skin == null || f.pw <= 0 || f.ph <= 0) return;
        try {
            boolean ward = "wardrobe".equals(f.mode);
            // ease the spot (zooming into the wardrobe, making room for the panel)
            if (rx < 0) { rx = f.px; ry = f.py; rw = f.pw; rh = f.ph; }
            double k = 1 - Math.exp(-dt * 7);
            rx += (f.px - rx) * k; ry += (f.py - ry) * k; rw += (f.pw - rw) * k; rh += (f.ph - rh) * k;
            double kk = Math.min(1.0, 640.0 / f.ph);
            int rw2 = Math.max(8, (int) (f.pw * kk)), rh2 = Math.max(8, (int) (f.ph * kk));
            if (raster == null || raster.w != rw2 || raster.h != rh2) {
                raster = new PlayerRaster(rw2, rh2);
                rasterSkin = "";
                wornKey = "";
                if (playerTex != null) playerTex.close();
                playerTex = new Tex("player", rw2, rh2);
            }
            // a new skin: walk the old one off, then the new one on (wardrobe only)
            String key = MenuClient.skinKey + f.slim;
            if (!key.equals(wornKey) && !key.equals(nextKey)) {
                if (ward && !wornKey.isEmpty() && raster.hasSkin()) {
                    nextSkin = skin; nextW = MenuClient.skinW; nextH = MenuClient.skinH; nextSlim = f.slim; nextKey = key;
                    if (walkT < 0 || walkT > 1.0) walkT = 0;
                } else {
                    raster.setSkin(skin, MenuClient.skinW, MenuClient.skinH, f.slim);
                    wornKey = key; nextKey = ""; walkT = -1;
                }
            }
            if (!capeShown.equals(MenuClient.capeKey) || (!ward && !capeShown.isEmpty())) {
                int[] c = ward ? MenuClient.cape : null;
                raster.setCape(c, MenuClient.capeW, MenuClient.capeH);
                capeShown = ward ? MenuClient.capeKey : "";
            }
            // drag to spin
            boolean down = leftDown();
            double x0 = rx / s, y0 = ry / s, x1 = (rx + rw) / s, y1 = (ry + rh) / s;
            if (ward && down && !wasDrag && mx >= x0 && mx < x1 && my >= y0 && my < y1 && MenuClient.hit(f, mx * s, my * s) == null) {
                dragging = true; dragX = mx;
            }
            if (!down) dragging = false;
            wasDrag = down;
            if (dragging) { spin += (mx - dragX) * 0.025; dragX = mx; }
            if (!ward) spin *= Math.exp(-dt * 4);
            // walk off / on
            double offset = 0, sp = spin, walk = 0;
            boolean follow = true;
            if (walkT >= 0) {
                walkT += dt;
                double W = width * s * 0.75;
                if (walkT < 1.0) {                         // old skin walks off to the left
                    double t = walkT / 1.0;
                    sp = spin + (SIDE - spin) * Math.min(1, t * 4);
                    walk = 1; follow = false;
                    offset = -Math.pow(Math.max(0, t - 0.15) / 0.85, 1.6) * W;
                } else if (walkT < 2.0) {                  // new skin walks in from the right
                    if (nextSkin != null) {
                        raster.setSkin(nextSkin, nextW, nextH, nextSlim);
                        wornKey = nextKey; nextSkin = null; nextKey = ""; spin = 0;
                    }
                    double t = (walkT - 1.0) / 1.0;
                    sp = SIDE;
                    walk = 1 - Math.max(0, t - 0.8) * 5; follow = false;
                    offset = (1 - (1 - Math.pow(1 - t, 2))) * W;
                } else if (walkT < 2.35) {                 // turn to face you
                    double t = (walkT - 2.0) / 0.35;
                    sp = SIDE * (1 - t);
                } else {
                    walkT = -1;
                }
            }
            raster.spin = sp;
            raster.walk = Math.max(0, walk);
            raster.follow = follow && !dragging;
            double headX = rx + rw / 2.0 + offset, headY = ry + rh - 30.0 * rh / 36.0;
            if (nowNs() - lastRaster >= 16_000_000L) {   // at most 60 redraws a second
                lastRaster = nowNs();
                raster.update(mx * s, my * s, headX, headY, f.w);
                playerTex.push(raster.px);
            }
            draw(g, playerTex, (int) Math.round((rx + offset) / s), (int) Math.round(ry / s), (int) Math.round(rw / s), (int) Math.round(rh / s), 0, 0, raster.w, raster.h);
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
        if (shown != null && shown.iw > 0) {
            double px = x * s, py = y * s;
            boolean in = px >= shown.ix - 12 && px <= shown.ix + shown.iw + 12 && py >= shown.iy && py <= shown.iy + shown.ih;
            typing = in;
            if (in) return true;
        }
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
                if (a.startsWith("s:sel:")) {
                    draft.setLength(0);
                    Bridge.action(a);
                } else if (a.startsWith("chat:")) {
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
        MenuClient.visible = false;
        if (playerTex != null) { playerTex.close(); playerTex = null; raster = null; }
        if (panelTex != null) { panelTex.close(); panelTex = null; }
        if (animTex != null) { animTex.close(); animTex = null; }
    }

    @Override
    public boolean shouldCloseOnEsc() { return social; }

    @Override
    public boolean isPauseScreen() { return false; }
}
