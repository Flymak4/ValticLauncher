package gg.valtic.menu.boost;

import com.mojang.blaze3d.vertex.PoseStack;
import gg.valtic.menu.ValticCapes;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.ModifyArg;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;
import net.minecraft.client.renderer.SubmitNodeCollector;
import net.minecraft.client.renderer.entity.layers.WingsLayer;
import net.minecraft.client.renderer.entity.state.HumanoidRenderState;

/** Valtic capes draw the elytra on its outer face only, so the wings sit a little closer to the
 *  back (no gap, no clipping). Every other elytra is left exactly as it is. */
@Mixin(WingsLayer.class)
public abstract class WingsSubmitCloserMixin {
    private static boolean valtic;

    @Inject(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/HumanoidRenderState;FF)V", at = @At("HEAD"), require = 0)
    private void valtic$who(PoseStack ps, SubmitNodeCollector buf, int light, HumanoidRenderState who, float a, float b, CallbackInfo ci) {
        valtic = ValticCapes.valticCapeOn(who);
    }

    @ModifyArg(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/HumanoidRenderState;FF)V", at = @At(value = "INVOKE", target = "Lcom/mojang/blaze3d/vertex/PoseStack;translate(FFF)V"), index = 2, require = 0)
    private float valtic$closerF(float z) { return valtic ? z - 0.11F : z; }

    @ModifyArg(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/HumanoidRenderState;FF)V", at = @At(value = "INVOKE", target = "Lcom/mojang/blaze3d/vertex/PoseStack;translate(DDD)V"), index = 2, require = 0)
    private double valtic$closerD(double z) { return valtic ? z - 0.11 : z; }
}
