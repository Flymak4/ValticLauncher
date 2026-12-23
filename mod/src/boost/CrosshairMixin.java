package gg.valtic.menu.boost;

import gg.valtic.menu.ValticCross;
import net.minecraft.client.gui.Gui;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/** Hides the game's crosshair while the Valtic crosshair is switched on. */
@Mixin(Gui.class)
public abstract class CrosshairMixin {
    @Inject(method = "renderCrosshair", at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$crosshair(CallbackInfo ci) {
        try {
            if (ValticCross.active()) ci.cancel();
        } catch (Throwable ignored) {
        }
    }
}
