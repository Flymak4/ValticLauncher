package gg.valtic.menu.neoforge;

import gg.valtic.menu.ValticScreen;
import net.minecraft.client.gui.screens.TitleScreen;
import net.minecraft.client.gui.screens.PauseScreen;
import gg.valtic.menu.ValticHostScreen;
import net.neoforged.api.distmarker.Dist;
import net.neoforged.bus.api.IEventBus;
import net.neoforged.fml.common.Mod;
import net.neoforged.neoforge.client.event.ClientTickEvent;
import net.neoforged.neoforge.client.event.ScreenEvent;
import net.neoforged.neoforge.common.NeoForge;
//#if MC>=0
import gg.valtic.menu.ValticHud;
//#if MC>=260400
import net.neoforged.neoforge.client.event.RenderHudEvent;
//#else
import net.neoforged.neoforge.client.event.RenderGuiEvent;
//#endif
//#endif

@Mod(value = "valtic_menu", dist = Dist.CLIENT)
public class ValticMenuNeoForge {
    private static java.lang.reflect.Method getFov, setFov;

    /** Smooth zoom through NeoForge's FOV event (looked up by name so it works on every version). */
    @SuppressWarnings({"unchecked", "rawtypes"})
    private static void fovEvent() {
        try {
            Class c = Class.forName("net.neoforged.neoforge.client.event.ViewportEvent$ComputeFov");
            getFov = c.getMethod("getFOV");
            setFov = c.getMethod("setFOV", double.class);
            NeoForge.EVENT_BUS.addListener(c, (java.util.function.Consumer) ev -> {
                try {
                    double f = ((Number) getFov.invoke(ev)).doubleValue();
                    double n = gg.valtic.menu.ValticHud.fovFromEvent(f);
                    if (n != f) setFov.invoke(ev, n);
                } catch (Throwable ignored) {
                }
            });
        } catch (Throwable t) {
            System.out.println("[Valtic] no FOV event: " + t);
        }
    }

    public ValticMenuNeoForge(IEventBus modBus) {
        NeoForge.EVENT_BUS.addListener(ScreenEvent.Opening.class, e -> {
            if (e.getNewScreen() instanceof TitleScreen) e.setNewScreen(new ValticScreen());
        });
        NeoForge.EVENT_BUS.addListener(ClientTickEvent.Post.class, e -> ValticScreen.clientTick());
        fovEvent();
        // Host world button on the Esc menu (singleplayer)
        NeoForge.EVENT_BUS.addListener(ScreenEvent.Init.Post.class, e -> {
            if (e.getScreen() instanceof PauseScreen && ValticHostScreen.available()) e.addListener(ValticHostScreen.escButton(e.getScreen()));
        });
//#if MC>=0
//#if MC>=260400
        NeoForge.EVENT_BUS.addListener(RenderHudEvent.Post.class, e -> ValticHud.render(e.getGuiGraphics()));
//#else
        NeoForge.EVENT_BUS.addListener(RenderGuiEvent.Post.class, e -> ValticHud.render(e.getGuiGraphics()));
//#endif
//#endif
    }
}
