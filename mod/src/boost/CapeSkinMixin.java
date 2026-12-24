package gg.valtic.menu.boost;

import gg.valtic.menu.ValticCapeSkin;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/** Valtic capes on 1.21.9+ and 26.x: swaps the cape in the skin a player's info hands out. */
@Mixin(targets = "net.minecraft.client.multiplayer.PlayerInfo")
public abstract class CapeSkinMixin {
    @SuppressWarnings({"rawtypes", "unchecked"})
    @Inject(method = "getSkin", at = @At("RETURN"), cancellable = true, require = 0)
    private void valtic$cape(CallbackInfoReturnable cir) {
        try {
            Object s = ValticCapeSkin.withCape(this, cir.getReturnValue());
            if (s != null) cir.setReturnValue(s);
        } catch (Throwable ignored) {
        }
    }
}
