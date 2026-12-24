package gg.valtic.menu.boost;

import gg.valtic.menu.ValticCross;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/** 26.x: hides the game's crosshair while the Valtic crosshair is on (named by string, the HUD code moved around). */
@Mixin(targets = "net.minecraft.client.gui.Gui")
public abstract class CrosshairNewMixin {
    @Inject(method = {"renderCrosshair", "extractCrosshair"}, at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$crosshair(CallbackInfo ci) {
        try {
            if (ValticCross.active()) ci.cancel();
        } catch (Throwable ignored) {
        }
    }
}
