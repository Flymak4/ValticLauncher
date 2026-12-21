package gg.valtic.menu.boost;

import gg.valtic.menu.BoostFlags;

import net.minecraft.client.renderer.culling.Frustum;
import net.minecraft.client.renderer.entity.EntityRenderer;
import net.minecraft.world.entity.Entity;
import net.minecraft.world.entity.ExperienceOrb;
import net.minecraft.world.entity.item.ItemEntity;
import net.minecraft.world.entity.projectile.AbstractArrow;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/**
 * Valtic Boost: dropped items, XP orbs and stuck arrows are a few pixels big past 48
 * blocks, but around farms and mob grinders there can be hundreds of them, each drawn
 * every frame. Skip drawing them when they're that far away.
 */
@Mixin(EntityRenderer.class)
public abstract class SmallEntityCullMixin {
    @Inject(method = "shouldRender", at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$farSmall(Entity e, Frustum f, double x, double y, double z, CallbackInfoReturnable<Boolean> cir) {
        if (!BoostFlags.ON) return;
        if ((e instanceof ItemEntity || e instanceof ExperienceOrb || e instanceof AbstractArrow)
                && e.distanceToSqr(x, y, z) > BoostFlags.SMALL_ENTITY_DIST_SQ)
            cir.setReturnValue(false);
    }
}
