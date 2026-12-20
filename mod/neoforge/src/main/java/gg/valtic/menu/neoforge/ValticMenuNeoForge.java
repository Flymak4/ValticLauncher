package gg.valtic.menu.neoforge;

import gg.valtic.menu.Bridge;
import gg.valtic.menu.ValticScreen;
import net.minecraft.client.gui.screens.TitleScreen;
import net.neoforged.api.distmarker.Dist;
import net.neoforged.bus.api.IEventBus;
import net.neoforged.fml.common.Mod;
import net.neoforged.neoforge.client.event.ScreenEvent;
import net.neoforged.neoforge.common.NeoForge;

@Mod(value = "valtic_menu", dist = Dist.CLIENT)
public class ValticMenuNeoForge {
    public ValticMenuNeoForge(IEventBus modBus) {
        Bridge.start();
        NeoForge.EVENT_BUS.addListener(ScreenEvent.Opening.class, e -> {
            if (e.getNewScreen() instanceof TitleScreen) e.setNewScreen(new ValticScreen());
        });
    }
}
