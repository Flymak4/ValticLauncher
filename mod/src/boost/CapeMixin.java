package gg.valtic.menu.boost;

import gg.valtic.menu.ValticCapes;
import net.minecraft.client.multiplayer.PlayerInfo;
import net.minecraft.client.resources.PlayerSkin;
import net.minecraft.resources.ResourceLocation;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Shadow;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/** Puts the Valtic cape a player wears on their back (seen by Valtic players). */
@Mixin(PlayerInfo.class)
public abstract class CapeMixin {
    @Shadow public abstract com.mojang.authlib.GameProfile getProfile();

    @Inject(method = "getSkin", at = @At("RETURN"), cancellable = true, require = 0)
    private void valtic$cape(CallbackInfoReturnable<PlayerSkin> cir) {
        try {
            ResourceLocation cape = ValticCapes.capeFor(getProfile().getName());
            if (cape == null) return;
            PlayerSkin s = cir.getReturnValue();
            cir.setReturnValue(new PlayerSkin(s.texture(), s.textureUrl(), cape, s.elytraTexture(), s.model(), s.secure()));
        } catch (Throwable ignored) {
        }
    }
}
