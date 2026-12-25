package gg.valtic.menu.boost;

import gg.valtic.menu.ValticCapes;
import net.minecraft.client.multiplayer.PlayerInfo;
import net.minecraft.resources.ResourceLocation;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Shadow;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/** Valtic capes on 1.20.1 (before skins became one record). The elytra uses the cape too. */
@Mixin(PlayerInfo.class)
public abstract class CapeOldMixin {
    @Shadow public abstract com.mojang.authlib.GameProfile getProfile();

    @Inject(method = "getCapeLocation", at = @At("RETURN"), cancellable = true, require = 0)
    private void valtic$cape(CallbackInfoReturnable<ResourceLocation> cir) {
        try {
            ResourceLocation cape = ValticCapes.capeFor(getProfile().getName());
            if (cape != null) cir.setReturnValue(cape);
        } catch (Throwable ignored) {
        }
    }
}
