package gg.valtic.menu.boost;

import gg.valtic.menu.BoostFlags;

import java.util.ArrayList;
import java.util.List;
import net.minecraft.client.gui.components.DebugScreenOverlay;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Unique;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/**
 * Valtic Boost: the F3 screen builds dozens of strings every frame (and asks the world
 * for chunk and light info to do it). Rebuild it 5 times a second instead; you can't
 * read faster than that anyway.
 */
@Mixin(DebugScreenOverlay.class)
public abstract class DebugOverlayMixin {
    @Unique private List<String> valtic$game, valtic$sys;
    @Unique private long valtic$gameAt, valtic$sysAt;

    @Inject(method = "getGameInformation", at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$gameCached(CallbackInfoReturnable<List<String>> cir) {
        if (BoostFlags.ON && valtic$game != null && System.currentTimeMillis() - valtic$gameAt < BoostFlags.DEBUG_REFRESH_MS)
            cir.setReturnValue(new ArrayList<>(valtic$game));
    }

    @Inject(method = "getGameInformation", at = @At("RETURN"), require = 0)
    private void valtic$gameStore(CallbackInfoReturnable<List<String>> cir) {
        if (!BoostFlags.ON) return;
        long now = System.currentTimeMillis();
        if (valtic$game == null || now - valtic$gameAt >= BoostFlags.DEBUG_REFRESH_MS) {
            valtic$game = new ArrayList<>(cir.getReturnValue());
            valtic$gameAt = now;
        }
    }

    @Inject(method = "getSystemInformation", at = @At("HEAD"), cancellable = true, require = 0)
    private void valtic$sysCached(CallbackInfoReturnable<List<String>> cir) {
        if (BoostFlags.ON && valtic$sys != null && System.currentTimeMillis() - valtic$sysAt < BoostFlags.DEBUG_REFRESH_MS)
            cir.setReturnValue(new ArrayList<>(valtic$sys));
    }

    @Inject(method = "getSystemInformation", at = @At("RETURN"), require = 0)
    private void valtic$sysStore(CallbackInfoReturnable<List<String>> cir) {
        if (!BoostFlags.ON) return;
        long now = System.currentTimeMillis();
        if (valtic$sys == null || now - valtic$sysAt >= BoostFlags.DEBUG_REFRESH_MS) {
            valtic$sys = new ArrayList<>(cir.getReturnValue());
            valtic$sysAt = now;
        }
    }
}
