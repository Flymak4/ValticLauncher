package gg.valtic.menu.boost;

import gg.valtic.menu.ValticHud;
import net.minecraft.client.renderer.GameRenderer;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/** Valtic zoom: divides the field of view smoothly, every frame, with no whole-degree steps. */
@Mixin(GameRenderer.class)
public abstract class ZoomFovMixin {
//#if MC>=12102
    @Inject(method = "getFov", at = @At("RETURN"), cancellable = true, require = 0)
    private void valtic$zoom(CallbackInfoReturnable<Float> cir) {
        try {
            if (ValticHud.fovEventFresh()) return;   // NeoForge's FOV event already zoomed it
            ValticHud.fovHookAt = System.currentTimeMillis();
            double z = ValticHud.zoomScale();
            if (z != 1) cir.setReturnValue((float) (cir.getReturnValueF() / z));
        } catch (Throwable ignored) {
        }
    }
//#else
    @Inject(method = "getFov", at = @At("RETURN"), cancellable = true, require = 0)
    private void valtic$zoom(CallbackInfoReturnable<Double> cir) {
        try {
            if (ValticHud.fovEventFresh()) return;   // NeoForge's FOV event already zoomed it
            ValticHud.fovHookAt = System.currentTimeMillis();
            double z = ValticHud.zoomScale();
            if (z != 1) cir.setReturnValue(cir.getReturnValue() / z);
        } catch (Throwable ignored) {
        }
    }
//#endif
}
