package gg.valtic.menu.boost;

import gg.valtic.menu.ValticHud;
import net.minecraft.world.entity.player.Inventory;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/** While zoomed, the scroll wheel zooms instead of moving the hotbar (no flicker back and forth). */
@Mixin(Inventory.class)
public abstract class ZoomScrollMixin {
    // older versions: the wheel calls swapPaint(delta)
    @Inject(method = "swapPaint", at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$paint(double d, CallbackInfo ci) {
        try {
            if (d != 0 && ValticHud.zoomScroll(d > 0 ? -1 : 1)) ci.cancel();
        } catch (Throwable ignored) {
        }
    }

    // newer versions: the wheel sets the slot directly
    @Inject(method = {"setSelectedSlot", "setSelectedHotbarSlot"}, at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$slot(int s, CallbackInfo ci) {
        try {
            if (ValticHud.zoomScrollTo(s)) ci.cancel();
        } catch (Throwable ignored) {
        }
    }
}
