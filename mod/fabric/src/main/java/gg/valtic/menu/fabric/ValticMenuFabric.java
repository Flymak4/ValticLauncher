package gg.valtic.menu.fabric;

import gg.valtic.menu.Bridge;
import gg.valtic.menu.ValticScreen;
import net.fabricmc.api.ClientModInitializer;
import net.fabricmc.fabric.api.client.event.lifecycle.v1.ClientTickEvents;
import net.minecraft.client.gui.screens.TitleScreen;

public class ValticMenuFabric implements ClientModInitializer {
    @Override
    public void onInitializeClient() {
        Bridge.start();
        ClientTickEvents.START_CLIENT_TICK.register(mc -> {
            if (mc.screen instanceof TitleScreen) mc.setScreen(new ValticScreen());
        });
    }
}
