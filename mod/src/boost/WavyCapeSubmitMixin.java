package gg.valtic.menu.boost;

import com.mojang.blaze3d.vertex.PoseStack;
import gg.valtic.menu.ValticCapeCloth;
import gg.valtic.menu.ValticHud;
import net.minecraft.client.model.Model;
import net.minecraft.client.model.geom.ModelPart;
import net.minecraft.client.renderer.SubmitNodeCollector;
import net.minecraft.client.renderer.entity.layers.CapeLayer;
import net.minecraft.client.renderer.entity.state.AvatarRenderState;
//#if MC>=12111
import net.minecraft.client.renderer.rendertype.RenderType;
//#else
import net.minecraft.client.renderer.RenderType;
//#endif
//#if MC>=260100
import net.minecraft.client.renderer.rendertype.RenderTypes;
import net.minecraft.resources.Identifier;
//#endif
//#if MC<260400
import net.minecraft.client.renderer.feature.ModelFeatureRenderer;
//#endif
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.Redirect;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/**
 * Valtic wavy capes for 1.21.9 and newer, including 26.x. These versions queue models to be
 * drawn later, so instead of the stiff cape model we queue our own cloth geometry.
 */
@Mixin(CapeLayer.class)
public abstract class WavyCapeSubmitMixin {
    private static float speed, age;
    private static AvatarRenderState state;

    @Inject(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/AvatarRenderState;FF)V", at = @At("HEAD"), require = 0)
    private void valtic$state(PoseStack ps, SubmitNodeCollector c, int light, AvatarRenderState s, float yRot, float xRot, CallbackInfo ci) {
        state = s;
        speed = s.walkAnimationSpeed;
        age = s.ageInTicks;
    }

    /** Queues the cloth. Returns false if it couldn't (then the normal cape is drawn). */
    @SuppressWarnings({"rawtypes", "unchecked"})
    private static boolean cloth(SubmitNodeCollector c, Model model, Object st, PoseStack ps, RenderType rt, int light, int overlay) {
        if (!ValticHud.wavyCapes()) return false;
        try {
            model.setupAnim(st);
            ModelPart root = model.root(), body = root.getChild("body"), cape = body.getChild("cape");
            if (!cape.visible || !body.visible) return false;
            ps.pushPose();
            try {
                root.translateAndRotate(ps);
                body.translateAndRotate(ps);
                cape.translateAndRotate(ps);
                final float sp = speed, ag = age;
                c.submitCustomGeometry(ps, rt, (pose, vc) -> ValticCapeCloth.draw(pose, vc, light, overlay, sp, ag));
            } finally {
                ps.popPose();
            }
            return true;
        } catch (Throwable t) {
            return false;
        }
    }

//#if MC<260400
    @SuppressWarnings("rawtypes")
    @Redirect(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/AvatarRenderState;FF)V",
            at = @At(value = "INVOKE", target = "Lnet/minecraft/client/renderer/SubmitNodeCollector;submitModel(Lnet/minecraft/client/model/Model;Ljava/lang/Object;Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/RenderType;IIILnet/minecraft/client/renderer/feature/ModelFeatureRenderer$CrumblingOverlay;)V"), require = 0)
    private void valtic$submitA(SubmitNodeCollector c, Model model, Object st, PoseStack ps, RenderType rt, int light, int overlay, int outline, ModelFeatureRenderer.CrumblingOverlay crumb) {
        if (!cloth(c, model, st, ps, rt, light, overlay)) c.submitModel(model, st, ps, rt, light, overlay, outline, crumb);
    }

    @SuppressWarnings("rawtypes")
    @Redirect(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/AvatarRenderState;FF)V",
            at = @At(value = "INVOKE", target = "Lnet/minecraft/client/renderer/SubmitNodeCollector;submitModel(Lnet/minecraft/client/model/Model;Ljava/lang/Object;Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/rendertype/RenderType;IIILnet/minecraft/client/renderer/feature/ModelFeatureRenderer$CrumblingOverlay;)V"), require = 0)
    private void valtic$submitA2(SubmitNodeCollector c, Model model, Object st, PoseStack ps, RenderType rt, int light, int overlay, int outline, ModelFeatureRenderer.CrumblingOverlay crumb) {
        if (!cloth(c, model, st, ps, rt, light, overlay)) c.submitModel(model, st, ps, rt, light, overlay, outline, crumb);
    }
//#if MC>=260100
    @SuppressWarnings("rawtypes")
    @Redirect(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/AvatarRenderState;FF)V",
            at = @At(value = "INVOKE", target = "Lnet/minecraft/client/renderer/SubmitNodeCollector;submitModel(Lnet/minecraft/client/model/Model;Ljava/lang/Object;Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/resources/Identifier;IIILnet/minecraft/client/renderer/feature/ModelFeatureRenderer$CrumblingOverlay;)V"), require = 0)
    private void valtic$submitC1(SubmitNodeCollector c, Model model, Object st, PoseStack ps, Identifier tex, int light, int overlay, int outline, ModelFeatureRenderer.CrumblingOverlay crumb) {
        if (!cloth(c, model, st, ps, RenderTypes.entitySolid(tex), light, overlay)) c.submitModel(model, st, ps, tex, light, overlay, outline, crumb);
    }
//#endif
//#else
    @SuppressWarnings("rawtypes")
    @Redirect(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/AvatarRenderState;FF)V",
            at = @At(value = "INVOKE", target = "Lnet/minecraft/client/renderer/SubmitNodeCollector;submitModel(Lnet/minecraft/client/model/Model;Ljava/lang/Object;Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/rendertype/RenderType;III)V"), require = 0)
    private void valtic$submitB(SubmitNodeCollector c, Model model, Object st, PoseStack ps, RenderType rt, int light, int overlay, int outline) {
        if (!cloth(c, model, st, ps, rt, light, overlay)) c.submitModel(model, st, ps, rt, light, overlay, outline);
    }

    @SuppressWarnings("rawtypes")
    @Redirect(method = "submit(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/SubmitNodeCollector;ILnet/minecraft/client/renderer/entity/state/AvatarRenderState;FF)V",
            at = @At(value = "INVOKE", target = "Lnet/minecraft/client/renderer/SubmitNodeCollector;submitModel(Lnet/minecraft/client/model/Model;Ljava/lang/Object;Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/resources/Identifier;III)V"), require = 0)
    private void valtic$submitC(SubmitNodeCollector c, Model model, Object st, PoseStack ps, Identifier tex, int light, int overlay, int outline) {
        if (!cloth(c, model, st, ps, RenderTypes.entitySolid(tex), light, overlay)) c.submitModel(model, st, ps, tex, light, overlay, outline);
    }
//#endif
}
