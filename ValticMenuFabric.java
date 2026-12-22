package gg.valtic.menu.fabric;

import gg.valtic.menu.ValticScreen;
import net.fabricmc.api.ClientModInitializer;
import net.fabricmc.fabric.api.client.event.lifecycle.v1.ClientTickEvents;
import net.minecraft.client.gui.screens.TitleScreen;
import net.minecraft.client.gui.screens.PauseScreen;
import gg.valtic.menu.ValticHostScreen;
import net.fabricmc.fabric.api.client.screen.v1.ScreenEvents;
import net.fabricmc.fabric.api.client.screen.v1.Screens;
//#if MC>=0
import gg.valtic.menu.ValticHud;
//#if MC>=12106 || MC>=260100
import net.fabricmc.fabric.api.client.rendering.v1.hud.HudElementRegistry;
//#else
import net.fabricmc.fabric.api.client.rendering.v1.HudRenderCallback;
//#endif
//#if MC>=12111 || MC>=260100
import net.minecraft.resources.Identifier;
//#elif MC>=12106
import net.minecraft.resources.ResourceLocation;
//#endif
//#endif

public class ValticMenuFabric implements ClientModInitializer {
    @Override
    public void onInitializeClient() {
//#if MC>=0
//#if MC>=260400
        HudElementRegistry.addLast(Identifier.fromNamespaceAndPath("valtic", "hud"), g -> ValticHud.render(g));
//#elif MC>=12111 || MC>=260100
        HudElementRegistry.addLast(Identifier.fromNamespaceAndPath("valtic", "hud"), (g, t) -> ValticHud.render(g));
//#elif MC>=12106
        HudElementRegistry.addLast(ResourceLocation.fromNamespaceAndPath("valtic", "hud"), (g, t) -> ValticHud.render(g));
//#else
        HudRenderCallback.EVENT.register((g, t) -> ValticHud.render(g));
//#endif
//#endif
        // Host world button on the Esc menu (singleplayer)
        ScreenEvents.AFTER_INIT.register((client, screen, w, h) -> {
            if (screen instanceof PauseScreen && ValticHostScreen.available())
//#if MC>=260100
                Screens.getWidgets(screen).add(ValticHostScreen.escButton(screen));
//#else
                Screens.getButtons(screen).add(ValticHostScreen.escButton(screen));
//#endif
        });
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
