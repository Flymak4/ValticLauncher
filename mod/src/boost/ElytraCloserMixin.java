package gg.valtic.menu.boost;

import com.mojang.blaze3d.vertex.PoseStack;
import gg.valtic.menu.ValticCapes;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.ModifyArg;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;
import net.minecraft.client.renderer.MultiBufferSource;
import net.minecraft.client.renderer.entity.layers.ElytraLayer;
import net.minecraft.world.entity.LivingEntity;

/** Valtic capes draw the elytra on its outer face only, so the wings sit a little closer to the
 *  back (no gap, no clipping). Every other elytra is left exactly as it is. */
@Mixin(ElytraLayer.class)
public abstract class ElytraCloserMixin {
    private static boolean valtic;

    @Inject(method = "render(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/MultiBufferSource;ILnet/minecraft/world/entity/LivingEntity;FFFFFF)V", at = @At("HEAD"), require = 0)
    private void valtic$who(PoseStack ps, MultiBufferSource buf, int light, LivingEntity who, float a, float b, float c, float d, float e, float f, CallbackInfo ci) {
        valtic = ValticCapes.valticCapeOn(who);
    }

    @ModifyArg(method = "render(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/MultiBufferSource;ILnet/minecraft/world/entity/LivingEntity;FFFFFF)V", at = @At(value = "INVOKE", target = "Lcom/mojang/blaze3d/vertex/PoseStack;translate(FFF)V"), index = 2, require = 0)
    private float valtic$closerF(float z) { return valtic ? z - 0.11F : z; }

    @ModifyArg(method = "render(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/MultiBufferSource;ILnet/minecraft/world/entity/LivingEntity;FFFFFF)V", at = @At(value = "INVOKE", target = "Lcom/mojang/blaze3d/vertex/PoseStack;translate(DDD)V"), index = 2, require = 0)
    private double valtic$closerD(double z) { return valtic ? z - 0.11 : z; }
}
