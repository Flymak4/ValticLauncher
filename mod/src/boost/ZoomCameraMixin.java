package gg.valtic.menu.boost;

import gg.valtic.menu.ValticHud;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/** 26.x works the field of view out in Camera; zoom divides it there, every frame. */
@Mixin(targets = "net.minecraft.client.Camera")
public abstract class ZoomCameraMixin {
    @Inject(method = {"getFov()F", "calculateFov(F)F", "getFov(F)F", "calculateFov()F", "fov()F"}, at = @At("RETURN"), cancellable = true, require = 0)
    private void valtic$zoom(CallbackInfoReturnable<Float> cir) {
        try {
            if (ValticHud.fovEventFresh()) return;
            ValticHud.fovHookAt = System.currentTimeMillis();
            double z = ValticHud.zoomScale();
            if (z != 1) cir.setReturnValue((float) (cir.getReturnValueF() / z));
        } catch (Throwable ignored) {
        }
    }
}
