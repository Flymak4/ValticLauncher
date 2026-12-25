package gg.valtic.menu;

import com.mojang.blaze3d.vertex.PoseStack;
import com.mojang.blaze3d.vertex.VertexConsumer;
import org.joml.Matrix3f;
import org.joml.Matrix4f;
import org.joml.Vector3f;
import org.joml.Vector4f;

/**
 * The Valtic wavy cape, shared by every Minecraft version. The cape is drawn as thin strips
 * hanging from the shoulders. Each strip bends a little further back than the one above it,
 * and a ripple runs down the cloth.
 *
 * Smoothness: everything here is driven by values Minecraft already blends between ticks
 * (the player's age in ticks including the partial tick, and the walk animation amount), so
 * the cloth moves every frame instead of jumping 20 times a second.
 *
 * No clipping: no strip ever bends towards the body, only away from it.
 */
public final class ValticCapeCloth {
    private ValticCapeCloth() {}

    private static final int SEG = 16;

    /**
     * @param pose  cape pose (the vanilla cape transform is already applied)
     * @param speed 0 standing, 1 sprinting (blended, e.g. walk animation amount)
     * @param age   age in ticks including the partial tick
     */
    public static void draw(PoseStack.Pose pose, VertexConsumer vc, int light, int overlay, float speed, float age) {
        Matrix4f m = pose.pose();
        Matrix3f n = pose.normal();
        float sp = Math.max(0f, Math.min(1f, speed));
        // constant time base: changing speed changes how big the ripples are, never jumps them
        double t = age * 0.30;
        float[] py = new float[SEG + 1], pz = new float[SEG + 1], ang = new float[SEG];
        float len = 16f / SEG;
        float prev = 0f;
        for (int i = 0; i < SEG; i++) {
            float k = (i + 0.5f) / SEG;
            double lean = k * (0.06 + sp * 0.45);
            double ripple = Math.sin(t - i * 0.42) * (0.05 + sp * 0.22) * k
                    + Math.sin(t * 1.9 - i * 0.8) * (0.015 + sp * 0.08) * k;
            float a = (float) (lean + ripple);
            // never towards the body, and no sharp kinks between strips
            if (a < 0f) a = 0f;
            if (a < prev - 0.12f) a = prev - 0.12f;
            ang[i] = a;
            prev = a;
            py[i + 1] = py[i] + (float) Math.cos(a) * len;
            pz[i + 1] = pz[i] + (float) Math.sin(a) * len;
        }
        float s = 1f / 16f;
        for (int i = 0; i < SEG; i++) {
            float y0 = py[i], y1 = py[i + 1], z0 = pz[i], z1 = pz[i + 1];
            float v0 = (1f + 16f * i / SEG) / 32f, v1 = (1f + 16f * (i + 1) / SEG) / 32f;
            float c = (float) Math.cos(ang[i]), sn = (float) Math.sin(ang[i]);
            quad(m, n, vc, light, overlay, s, -5, y0, z0 - 1, 5, y1, z1 - 1, 1f / 64, 11f / 64, v0, v1, 0, sn, -c);
            quad(m, n, vc, light, overlay, s, 5, y0, z0, -5, y1, z1, 22f / 64, 12f / 64, v0, v1, 0, -sn, c);
            side(m, n, vc, light, overlay, s, -5, y0, z0, y1, z1, 0f, 1f / 64, v0, v1, -1);
            side(m, n, vc, light, overlay, s, 5, y0, z0, y1, z1, 11f / 64, 12f / 64, v0, v1, 1);
        }
        quad(m, n, vc, light, overlay, s, -5, 0, -1, 5, 0, 0, 1f / 64, 11f / 64, 0f, 1f / 32, 0, -1, 0);
        float yb = py[SEG], zb = pz[SEG];
        quad(m, n, vc, light, overlay, s, -5, yb, zb, 5, yb, zb - 1, 11f / 64, 21f / 64, 0f, 1f / 32, 0, 1, 0);
    }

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
