package gg.valtic.menu.boost;

import com.mojang.blaze3d.vertex.PoseStack;
import com.mojang.blaze3d.vertex.VertexConsumer;
import gg.valtic.menu.ValticCapeCloth;
import gg.valtic.menu.ValticHud;
import net.minecraft.client.model.PlayerModel;
import net.minecraft.client.player.AbstractClientPlayer;
import net.minecraft.client.renderer.MultiBufferSource;
import net.minecraft.client.renderer.entity.layers.CapeLayer;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.Redirect;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/** Valtic wavy capes for 1.20.1 to 1.21.1 (switch off in Right Shift > Utility). */
@Mixin(CapeLayer.class)
public abstract class WavyCapeMixin {
    private static float speed, age;

    @Inject(method = "render(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/MultiBufferSource;ILnet/minecraft/client/player/AbstractClientPlayer;FFFFFF)V", at = @At("HEAD"), require = 0)
    private void valtic$speed(PoseStack ps, MultiBufferSource buf, int light, AbstractClientPlayer p, float limbSwing, float limbSwingAmount, float pt, float ageInTicks, float yaw, float pitch, CallbackInfo ci) {
        speed = limbSwingAmount;
        age = ageInTicks;
    }

    @Redirect(method = "render", at = @At(value = "INVOKE", target = "Lnet/minecraft/client/model/PlayerModel;renderCloak(Lcom/mojang/blaze3d/vertex/PoseStack;Lcom/mojang/blaze3d/vertex/VertexConsumer;II)V"), require = 0)
    private void valtic$wavy(PlayerModel<?> model, PoseStack ps, VertexConsumer vc, int light, int overlay) {
        if (!ValticHud.wavyCapes()) { model.renderCloak(ps, vc, light, overlay); return; }
        try {
            ValticCapeCloth.draw(ps.last(), vc, light, overlay, speed, age);
        } catch (Throwable t) {
            model.renderCloak(ps, vc, light, overlay);
        }
    }
}
