package gg.valtic.menu;

import com.mojang.blaze3d.platform.Lighting;
import com.mojang.blaze3d.vertex.PoseStack;
import com.mojang.blaze3d.vertex.VertexConsumer;
import net.minecraft.client.Minecraft;
import net.minecraft.client.gui.GuiGraphics;
import net.minecraft.client.model.PlayerModel;
import net.minecraft.client.model.geom.ModelLayers;
import net.minecraft.client.player.AbstractClientPlayer;
import net.minecraft.client.renderer.texture.OverlayTexture;
import net.minecraft.client.resources.PlayerSkin;
import net.minecraft.util.Mth;

/** Draws the signed-in player's skin as a 3D model, looking at the mouse. */
public final class PlayerPreview {
    private PlayerModel<AbstractClientPlayer> wide, slim;

    private PlayerModel<AbstractClientPlayer> model(boolean isSlim) {
        Minecraft mc = Minecraft.getInstance();
        if (isSlim) {
            if (slim == null) slim = new PlayerModel<>(mc.getEntityModels().bakeLayer(ModelLayers.PLAYER_SLIM), true);
            return slim;
        }
        if (wide == null) wide = new PlayerModel<>(mc.getEntityModels().bakeLayer(ModelLayers.PLAYER), false);
        return wide;
    }

    public PlayerSkin skin() {
        Minecraft mc = Minecraft.getInstance();
        return mc.getSkinManager().getInsecureSkin(mc.getGameProfile());
    }

    /** feetX/feetY: where the feet stand; size: pixels per block. */
    public void render(GuiGraphics g, float feetX, float feetY, float size, int mouseX, int mouseY, float time) {
        PlayerSkin skin = skin();
        PlayerModel<AbstractClientPlayer> m = model(skin.model() == PlayerSkin.Model.SLIM);
        float headY = feetY - size * 1.75f;
        float f = (float) Math.atan((feetX - mouseX) / 40.0f);
        float p = (float) Math.atan((headY - mouseY) / 40.0f);

        m.young = false;
        m.head.yRot = -f * 20.0f * Mth.DEG_TO_RAD;
        m.head.xRot = -p * 20.0f * Mth.DEG_TO_RAD;
        m.head.zRot = 0;
        m.body.yRot = 0;
        m.rightArm.xRot = Mth.sin(time * 0.067f) * 0.05f;
        m.leftArm.xRot = -Mth.sin(time * 0.067f) * 0.05f;
        m.rightArm.zRot = Mth.cos(time * 0.09f) * 0.05f + 0.05f;
        m.leftArm.zRot = -(Mth.cos(time * 0.09f) * 0.05f + 0.05f);
        m.rightLeg.xRot = 0;
        m.leftLeg.xRot = 0;
        m.hat.copyFrom(m.head);
        m.jacket.copyFrom(m.body);
        m.leftSleeve.copyFrom(m.leftArm);
        m.rightSleeve.copyFrom(m.rightArm);
        m.leftPants.copyFrom(m.leftLeg);
        m.rightPants.copyFrom(m.rightLeg);

        PoseStack ps = g.pose();
        ps.pushPose();
        ps.translate(feetX, feetY, 150.0f);
        ps.scale(size, size, -size);
        ps.translate(0.0f, -1.501f, 0.0f);
        Lighting.setupForEntityInInventory();
        VertexConsumer vc = g.bufferSource().getBuffer(m.renderType(skin.texture()));
        m.renderToBuffer(ps, vc, 15728880, OverlayTexture.NO_OVERLAY);
        g.flush();
        Lighting.setupFor3DItems();
        ps.popPose();
    }
}
