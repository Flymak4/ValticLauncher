package gg.valtic.menu.fabric;

import gg.valtic.menu.ValticScreen;
import net.fabricmc.api.ClientModInitializer;
import net.fabricmc.fabric.api.client.event.lifecycle.v1.ClientTickEvents;
import net.minecraft.client.gui.screens.TitleScreen;

public class ValticMenuFabric implements ClientModInitializer {
    @Override
    public void onInitializeClient() {
        ClientTickEvents.START_CLIENT_TICK.register(mc -> {
            ValticScreen.clientTick();
//#if MC>=260200
            if (mc.gui.screen() instanceof TitleScreen) mc.gui.setScreen(new ValticScreen());
//#else
            if (mc.screen instanceof TitleScreen) mc.setScreen(new ValticScreen());
//#endif
        });
    }
}
