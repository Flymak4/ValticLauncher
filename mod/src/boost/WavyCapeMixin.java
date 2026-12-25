package gg.valtic.menu.boost;

import com.mojang.blaze3d.vertex.PoseStack;
import com.mojang.blaze3d.vertex.VertexConsumer;
import gg.valtic.menu.ValticHud;
import net.minecraft.client.model.PlayerModel;
import net.minecraft.client.renderer.entity.layers.CapeLayer;
import org.joml.Matrix3f;
import org.joml.Matrix4f;
import org.joml.Vector3f;
import org.joml.Vector4f;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.Redirect;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;
import net.minecraft.client.player.AbstractClientPlayer;
import net.minecraft.client.renderer.MultiBufferSource;

/**
 * Valtic wavy capes: instead of one stiff slab, the cape is drawn as thin strips that ripple
 * like cloth (on every cape, Valtic or Mojang). Switch it off in Right Shift > Utility.
 */
@Mixin(CapeLayer.class)
public abstract class WavyCapeMixin {
    private static final int SEG = 16;
    /** How fast the player being drawn is moving (0 = standing, ~1 = sprinting). */
    private static float speed, fall;

    @Inject(method = "render(Lcom/mojang/blaze3d/vertex/PoseStack;Lnet/minecraft/client/renderer/MultiBufferSource;ILnet/minecraft/client/player/AbstractClientPlayer;FFFFFF)V", at = @At("HEAD"), require = 0)
    private void valtic$speed(PoseStack ps, MultiBufferSource buf, int light, AbstractClientPlayer p, float limbSwing, float limbSwingAmount, float pt, float age, float yaw, float pitch, CallbackInfo ci) {
        try {
            double vx = p.getX() - p.xo, vz = p.getZ() - p.zo, vy = p.getY() - p.yo;
            speed = (float) Math.min(1.0, Math.sqrt(vx * vx + vz * vz) / 0.28 + limbSwingAmount * 0.3);
            fall = (float) Math.max(-1, Math.min(1, -vy / 0.5));
        } catch (Throwable t) {
            speed = 0;
            fall = 0;
        }
    }

    @SuppressWarnings({"rawtypes"})
    @Redirect(method = "render", at = @At(value = "INVOKE", target = "Lnet/minecraft/client/model/PlayerModel;renderCloak(Lcom/mojang/blaze3d/vertex/PoseStack;Lcom/mojang/blaze3d/vertex/VertexConsumer;II)V"), require = 0)
    private void valtic$wavy(PlayerModel model, PoseStack ps, VertexConsumer vc, int light, int overlay) {
        if (!ValticHud.wavyCapes()) { model.renderCloak(ps, vc, light, overlay); return; }
        try {
            draw(ps, vc, light, overlay);
        } catch (Throwable t) {
            model.renderCloak(ps, vc, light, overlay);
        }
    }

    private static void draw(PoseStack ps, VertexConsumer vc, int light, int overlay) {
        PoseStack.Pose pose = ps.last();
        Matrix4f m = pose.pose();
        Matrix3f n = pose.normal();
        float sp = speed, fl = fall;
        // faster, bigger ripples the quicker you move; the cloth also curls back in the wind
        double t = (System.nanoTime() / 1e9) * (5.0 + sp * 9.0);
        float s = 1f / 16f;
        // spine of the cape: start at the shoulders, each strip bends a little more and ripples
        float[] py = new float[SEG + 1], pz = new float[SEG + 1], ang = new float[SEG];
        py[0] = 0; pz[0] = 0;
        float len = 16f / SEG;
        for (int i = 0; i < SEG; i++) {
            float k = (i + 0.5f) / SEG;
            double amp = 0.10 + sp * 0.32 + Math.abs(fl) * 0.15;
            ang[i] = (float) (k * (0.10 + sp * 0.55 + fl * 0.35) + Math.sin(t - i * (0.45 + sp * 0.2)) * amp * k);
            py[i + 1] = py[i] + (float) Math.cos(ang[i]) * len;
            pz[i + 1] = pz[i] + (float) Math.sin(ang[i]) * len;
        }
        for (int i = 0; i < SEG; i++) {
            float y0 = py[i], y1 = py[i + 1], z0 = pz[i], z1 = pz[i + 1];
            float v0 = (1f + 16f * i / SEG) / 32f, v1 = (1f + 16f * (i + 1) / SEG) / 32f;
            float c = (float) Math.cos(ang[i]), sn = (float) Math.sin(ang[i]);
            // north face (outside, z-1) and south face (inside, z 0)
            quad(m, n, vc, light, overlay, s, -5, y0, z0 - 1, 5, y1, z1 - 1, 1f / 64, 11f / 64, v0, v1, 0, sn, -c);
            quad(m, n, vc, light, overlay, s, 5, y0, z0, -5, y1, z1, 22f / 64, 12f / 64, v0, v1, 0, -sn, c);
            // edges
            side(m, n, vc, light, overlay, s, -5, y0, z0, y1, z1, 0f, 1f / 64, v0, v1, -1);
            side(m, n, vc, light, overlay, s, 5, y0, z0, y1, z1, 11f / 64, 12f / 64, v0, v1, 1);
        }
        // top edge
        quad(m, n, vc, light, overlay, s, -5, 0, -1, 5, 0, 0, 1f / 64, 11f / 64, 0f, 1f / 32, 0, -1, 0);
        // bottom edge
        float yb = py[SEG], zb = pz[SEG];
        quad(m, n, vc, light, overlay, s, -5, yb, zb, 5, yb, zb - 1, 11f / 64, 21f / 64, 0f, 1f / 32, 0, 1, 0);
    }

    /** A flat strip from (x0,ya,za) to (x1,yb,zb), drawn both ways so culling can't hide it. */
    private static void quad(Matrix4f m, Matrix3f n, VertexConsumer vc, int light, int ov, float s,
                             float x0, float ya, float za, float x1, float yb, float zb,
                             float u0, float u1, float v0, float v1, float nx, float ny, float nz) {
        float[][] p = {{x0, ya, za, u0, v0}, {x1, ya, za, u1, v0}, {x1, yb, zb, u1, v1}, {x0, yb, zb, u0, v1}};
        for (int[] order : new int[][]{{0, 1, 2, 3}, {3, 2, 1, 0}})
            for (int i : order) vert(m, n, vc, light, ov, s, p[i][0], p[i][1], p[i][2], p[i][3], p[i][4], nx, ny, nz);
    }

    private static void side(Matrix4f m, Matrix3f n, VertexConsumer vc, int light, int ov, float s,
                             float x, float ya, float za, float yb, float zb, float u0, float u1, float v0, float v1, float nx) {
        float[][] p = {{x, ya, za - 1, u0, v0}, {x, ya, za, u1, v0}, {x, yb, zb, u1, v1}, {x, yb, zb - 1, u0, v1}};
        for (int[] order : new int[][]{{0, 1, 2, 3}, {3, 2, 1, 0}})
            for (int i : order) vert(m, n, vc, light, ov, s, p[i][0], p[i][1], p[i][2], p[i][3], p[i][4], nx, 0, 0);
    }

    private static void vert(Matrix4f m, Matrix3f n, VertexConsumer vc, int light, int ov, float s,
                             float x, float y, float z, float u, float v, float nx, float ny, float nz) {
        Vector4f p = m.transform(new Vector4f(x * s, y * s, z * s, 1f));
        Vector3f nn = n.transform(new Vector3f(nx, ny, nz)).normalize();
//#if MC>=12100
        vc.addVertex(p.x(), p.y(), p.z(), 0xFFFFFFFF, u, v, ov, light, nn.x(), nn.y(), nn.z());
//#else
        vc.vertex(p.x(), p.y(), p.z(), 1f, 1f, 1f, 1f, u, v, ov, light, nn.x(), nn.y(), nn.z());
//#endif
    }
}
