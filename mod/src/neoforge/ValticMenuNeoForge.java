package gg.valtic.menu.neoforge;

import gg.valtic.menu.ValticScreen;
import net.minecraft.client.gui.screens.TitleScreen;
import net.neoforged.api.distmarker.Dist;
import net.neoforged.bus.api.IEventBus;
import net.neoforged.fml.common.Mod;
import net.neoforged.neoforge.client.event.ClientTickEvent;
import net.neoforged.neoforge.client.event.ScreenEvent;
import net.neoforged.neoforge.common.NeoForge;
//#if MC<260100
import gg.valtic.menu.ValticHud;
import net.neoforged.neoforge.client.event.RenderGuiEvent;
//#endif

@Mod(value = "valtic_menu", dist = Dist.CLIENT)
public class ValticMenuNeoForge {
    public ValticMenuNeoForge(IEventBus modBus) {
        NeoForge.EVENT_BUS.addListener(ScreenEvent.Opening.class, e -> {
            if (e.getNewScreen() instanceof TitleScreen) e.setNewScreen(new ValticScreen());
        });
        NeoForge.EVENT_BUS.addListener(ClientTickEvent.Post.class, e -> ValticScreen.clientTick());
//#if MC<260100
        NeoForge.EVENT_BUS.addListener(RenderGuiEvent.Post.class, e -> ValticHud.render(e.getGuiGraphics()));
//#endif
    }
}
