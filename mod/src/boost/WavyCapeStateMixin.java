package gg.valtic.menu.boost;

import com.mojang.blaze3d.vertex.PoseStack;
import com.mojang.blaze3d.vertex.VertexConsumer;
import gg.valtic.menu.ValticCapeCloth;
import gg.valtic.menu.ValticHud;
import net.minecraft.client.model.HumanoidModel;
import net.minecraft.client.model.geom.ModelPart;
import net.minecraft.client.renderer.MultiBufferSource;
import net.minecraft.client.renderer.entity.layers.CapeLayer;
import net.minecraft.client.renderer.entity.state.PlayerRenderState;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.Redirect;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/** Valtic wavy capes for 1.21.2 to 1.21.8 (the "render state" versions). */
@Mixin(CapeLayer.class)
public abstract class WavyCapeStateMixin {
    private static float speed, age;

    @Inject(method = "render(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/MultiBufferSource;ILnet/minecraft/client/renderer/entity/state/PlayerRenderState;FF)V", at = @At("HEAD"), require = 0)
    private void valtic$state(PoseStack ps, MultiBufferSource buf, int light, PlayerRenderState s, float yRot, float xRot, CallbackInfo ci) {
        speed = s.walkAnimationSpeed;
        age = s.ageInTicks;
    }

    @SuppressWarnings("rawtypes")
    @Redirect(method = "render(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/MultiBufferSource;ILnet/minecraft/client/renderer/entity/state/PlayerRenderState;FF)V",
            at = @At(value = "INVOKE", target = "Lnet/minecraft/client/model/HumanoidModel;renderToBuffer(Lcom/mojang/blaze3d/vertex/PoseStack;Lcom/mojang/blaze3d/vertex/VertexConsumer;II)V"), require = 0)
    private void valtic$wavy(HumanoidModel model, PoseStack ps, VertexConsumer vc, int light, int overlay) {
        if (!ValticHud.wavyCapes()) { model.renderToBuffer(ps, vc, light, overlay); return; }
        try {
            ModelPart root = model.root(), body = root.getChild("body"), cape = body.getChild("cape");
            ps.pushPose();
            root.translateAndRotate(ps);
            body.translateAndRotate(ps);
            cape.translateAndRotate(ps);
            try {
                ValticCapeCloth.draw(ps.last(), vc, light, overlay, speed, age);
            } finally {
                ps.popPose();
            }
        } catch (Throwable t) {
            model.renderToBuffer(ps, vc, light, overlay);
        }
    }
}
