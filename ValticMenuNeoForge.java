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
    public ValticMenuNeoForge(IEventBus modBus) {
        NeoForge.EVENT_BUS.addListener(ScreenEvent.Opening.class, e -> {
            if (e.getNewScreen() instanceof TitleScreen) e.setNewScreen(new ValticScreen());
        });
        NeoForge.EVENT_BUS.addListener(ClientTickEvent.Post.class, e -> ValticScreen.clientTick());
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
