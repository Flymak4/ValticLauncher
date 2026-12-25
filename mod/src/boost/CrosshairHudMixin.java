package gg.valtic.menu.boost;

import gg.valtic.menu.ValticCross;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/** 26.2+: the crosshair moved from Gui into Hud. Hides it while the Valtic crosshair is on. */
@Mixin(targets = "net.minecraft.client.gui.Hud")
public abstract class CrosshairHudMixin {
    @Inject(method = {"renderCrosshair", "extractCrosshair"}, at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$crosshair(CallbackInfo ci) {
        try {
            if (ValticCross.active()) ci.cancel();
        } catch (Throwable ignored) {
        }
    }
}
