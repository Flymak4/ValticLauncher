package gg.valtic.menu;

import com.google.gson.Gson;
import net.minecraft.client.Minecraft;
//#if MC>=260100
import net.minecraft.client.gui.GuiGraphicsExtractor;
//#else
import net.minecraft.client.gui.GuiGraphics;
//#endif
import net.minecraft.client.gui.components.Button;
import net.minecraft.client.gui.screens.Screen;
import net.minecraft.network.chat.Component;
import net.minecraft.util.HttpUtil;
import net.minecraft.world.level.GameType;

import java.net.http.HttpResponse;

/**
 * Host world: opens this singleplayer world to friends over the internet. e4mc (installed by
 * the launcher) gives it a public address, Valtic friends see a Join button on you, and you can
 * send them an invite from here. Opened from the button Valtic adds to the Esc menu.
 */
public class ValticHostScreen extends Screen {
    private final Screen parent;
    private boolean wasDown, keysReady, click, cheats;
    private int mx, my, mode;   // 0 survival, 1 creative, 2 adventure
    private String error = "";
    private final java.util.Set<String> invited = new java.util.HashSet<>();

    static final class HostState { String code = ""; String error = ""; boolean hosting; }
    private static volatile HostState state = new HostState();
    private static volatile long stateAt;

    public ValticHostScreen(Screen parent) {
        super(Component.literal("Host world"));
        this.parent = parent;
        ValticHudScreen.refreshFriends();
    }

    /** The label for the Esc menu button. */
    public static String buttonLabel() {
        Minecraft mc = Minecraft.getInstance();
        return mc.getSingleplayerServer() != null && mc.getSingleplayerServer().isPublished() ? "Hosting \u2713" : "Host world";
    }

    /** True when the Esc menu should show the button: a singleplayer world. */
    public static boolean available() {
        Minecraft mc = Minecraft.getInstance();
        return mc.getSingleplayerServer() != null;
    }

    /** The button Valtic adds to the top-left of the Esc menu. */
    public static Button escButton(Screen pause) {
        return Button.builder(Component.literal(buttonLabel()), b -> ValticScreen.open(new ValticHostScreen(pause)))
                .bounds(8, 8, 100, 20).build();
    }

    private static volatile int hostPort;

    private static void refreshState() {
        if (System.currentTimeMillis() - stateAt < 1500 || !Bridge.available()) return;
        stateAt = System.currentTimeMillis();
        final int port = hostPort;
        Thread t = new Thread(() -> {
            HttpResponse<String> r = Bridge.get("/host/state" + (port > 0 ? "?port=" + port : ""));
            if (r != null && r.statusCode() == 200) {
                try {
                    HostState s = new Gson().fromJson(r.body(), HostState.class);
                    if (s != null) state = s;
                } catch (Throwable ignored) {
                }
            }
        }, "valtic-host");
        t.setDaemon(true);
        t.start();
    }

    @Override
    public void onClose() { ValticScreen.open(parent); }

    private String fit(String s, int w) {
        if (font.width(s) <= w) return s;
        while (s.length() > 1 && font.width(s + "...") > w) s = s.substring(0, s.length() - 1);
        return s + "...";
    }

    private boolean in(int x, int y, int w, int h) { return mx >= x && my >= y && mx < x + w && my < y + h; }

    private void str(GG g, String s, int x, int y, int c) { ValticHud.text(g, s, x, y, c, false); }

    private boolean button(GG g, int x, int y, int w, int h, String label, boolean primary) {
        boolean hov = in(x, y, w, h);
        int bg = primary ? (hov ? 0xFF4F7BFF : 0xFF3B66F5) : (hov ? 0x40FFFFFF : 0x22FFFFFF);
        g.fill(x, y, x + w, y + h, bg);
        str(g, label, x + (w - font.width(label)) / 2, y + (h - 8) / 2, 0xFFFFFFFF);
        return hov && click;
    }

    /** 26.2+ changed publishServer's arguments (a scope came in); fill them by type. */
    static boolean publish(Object server, GameType gt, boolean cheats, int port) throws Exception {
        for (java.lang.reflect.Method m : server.getClass().getMethods()) {
            if (!m.getName().equals("publishServer")) continue;
            Class<?>[] ps = m.getParameterTypes();
            Object[] a = new Object[ps.length];
            for (int i = 0; i < ps.length; i++) {
                Class<?> t = ps[i];
                if (t == GameType.class) a[i] = gt;
                else if (t == boolean.class || t == Boolean.class) a[i] = cheats;
                else if (t == int.class || t == Integer.class) a[i] = port;
                else if (t.isEnum()) {
                    Object pick = t.getEnumConstants()[0];
                    for (Object c : t.getEnumConstants()) {
                        String n = ((Enum<?>) c).name().toUpperCase();
                        if (n.contains("LAN") || n.contains("PUBLIC") || n.contains("FRIEND")) { pick = c; break; }
                    }
                    a[i] = pick;
                } else a[i] = null;
            }
            Object r = m.invoke(server, a);
            return !(r instanceof Boolean) || (Boolean) r;
        }
        return false;
    }

    private void startHosting() {
        Minecraft mc = Minecraft.getInstance();
        try {
            GameType gt = mode == 1 ? GameType.CREATIVE : mode == 2 ? GameType.ADVENTURE : GameType.SURVIVAL;
            int port = HttpUtil.getAvailablePort();
//#if MC>=260200
            boolean ok = publish(mc.getSingleplayerServer(), gt, cheats, port);
//#else
            boolean ok = mc.getSingleplayerServer().publishServer(gt, cheats, port);
//#endif
            System.out.println("[Valtic] host world: opened=" + ok + " port=" + port);
            if (ok) hostPort = port;
            error = ok ? "" : "Couldn't open the world. Try again.";
            stateAt = 0;
        } catch (Throwable e) {
            error = "Couldn't open the world.";
            MenuClient.logOnce("host world", e);
        }
    }

//#if MC>=260400
    @Override
    public void extractRenderState(GG g) {
        super.extractRenderState(g);
        int mouseX = g.mouseX(), mouseY = g.mouseY();
//#elif MC>=260100
    @Override
    public void extractRenderState(GG g, int mouseX, int mouseY, float partialTick) {
        super.extractRenderState(g, mouseX, mouseY, partialTick);
//#else
    @Override
    public void render(GG g, int mouseX, int mouseY, float partialTick) {
        super.render(g, mouseX, mouseY, partialTick);
//#endif
        g.fill(0, 0, width, height, 0x88000000);
        mx = mouseX;
        my = mouseY;
        boolean down = ValticScreen.mouseDown(0);
        click = down && !wasDown && keysReady;
        wasDown = down;
        keysReady = true;
        refreshState();
        ValticHudScreen.refreshFriends();

        Minecraft mc = Minecraft.getInstance();
        boolean published = mc.getSingleplayerServer() != null && mc.getSingleplayerServer().isPublished();
        int pw = Math.min(320, width - 20), ph = published ? Math.min(250, height - 20) : 170;
        int px = (width - pw) / 2, py = (height - ph) / 2;
        g.fill(px, py, px + pw, py + ph, 0xE80B0F1A);
        g.fill(px, py, px + pw, py + 1, 0x40FFFFFF);
        g.fill(px + 10, py + 10, px + 13, py + 20, 0xFF3B66F5);
        str(g, published ? "You're hosting this world" : "Host this world", px + 18, py + 11, 0xFFFFFFFF);

        if (mc.getSingleplayerServer() == null) {
            str(g, "Hosting only works in a singleplayer world.", px + 12, py + 36, 0xFF8892AE);
        } else if (!published) {
            str(g, "Friends on Valtic can join from anywhere.", px + 12, py + 32, 0xFF8892AE);
            str(g, "No port forwarding needed.", px + 12, py + 44, 0xFF8892AE);

            str(g, "Game mode for friends", px + 12, py + 68, 0xFFFFFFFF);
            String[] modes = {"Survival", "Creative", "Adventure"};
            if (button(g, px + pw - 102, py + 64, 90, 16, modes[mode], false)) mode = (mode + 1) % 3;

            str(g, "Allow cheats", px + 12, py + 92, 0xFFFFFFFF);
            if (button(g, px + pw - 102, py + 88, 90, 16, cheats ? "On" : "Off", false)) cheats = !cheats;

            if (!error.isEmpty()) str(g, error, px + 12, py + 114, 0xFFFF6B6B);
            if (button(g, px + 12, py + ph - 30, pw - 108, 20, "Start hosting", true)) startHosting();
            if (button(g, px + pw - 88, py + ph - 30, 76, 20, "Back", false)) { onClose(); return; }
        } else {
            HostState s = state;
            boolean noCode = s.code == null || s.code.isEmpty();
            boolean failed = noCode && s.error != null && !s.error.isEmpty();
            String addr = !noCode ? s.code : failed ? s.error + " (retrying)" : !Bridge.available() ? "Open the game from the Valtic launcher to get an address" : "Getting your address...";
            str(g, "Address", px + 12, py + 32, 0xFF8892AE);
            str(g, fit(addr, pw - 90), px + 12, py + 44, noCode ? (failed ? 0xFFFF6B6B : 0xFF8892AE) : 0xFF6BE38A);
            boolean have = s.code != null && !s.code.isEmpty();
            if (have && button(g, px + pw - 72, py + 38, 60, 16, "Copy", false)) {
                mc.keyboardHandler.setClipboard(s.code);
                error = "Address copied";
            }
            str(g, "Valtic friends see a Join button on you.", px + 12, py + 62, 0xFF8892AE);

            // invite friends
            str(g, "Invite", px + 12, py + 82, 0xFFFFFFFF);
            ValticHudScreen.FriendList fl = ValticHudScreen.friendList();
            int y = py + 96, shown = 0;
            if (!fl.signedIn) {
                str(g, "Sign in to Valtic in the launcher to invite friends.", px + 12, y, 0xFF6E7690);
            } else {
                for (ValticHudScreen.FriendRow f : fl.friends) {
                    if (y > py + ph - 44) break;
                    g.fill(px + 12, y, px + 15, y + 14, f.online ? 0xFF4ADE80 : 0xFF5B6275);
                    str(g, f.name, px + 20, y + 3, 0xFFFFFFFF);
                    boolean done = invited.contains(f.id);
                    if (!done && have && button(g, px + pw - 72, y, 60, 14, "Invite", true)) {
                        Bridge.action("s:invite:" + f.id);
                        invited.add(f.id);
                    } else if (done) {
                        str(g, "Invited", px + pw - 60, y + 3, 0xFF6BE38A);
                    }
                    y += 18;
                    shown++;
                }
                if (shown == 0) str(g, "No friends yet. Add some in the launcher.", px + 12, y, 0xFF6E7690);
            }
            if (!error.isEmpty()) str(g, error, px + 12, py + ph - 42, 0xFF6BE38A);
            if (button(g, px + pw - 88, py + ph - 30, 76, 20, "Done", true)) { onClose(); return; }
        }
    }
}
