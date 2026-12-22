package gg.valtic.menu.boost;

import gg.valtic.menu.ValticHud;
import net.minecraft.network.chat.Component;
import net.minecraft.world.entity.player.Player;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

/** Valtic players get the V badge in front of their name (and rank) above their heads. */
@Mixin(Player.class)
public abstract class NameTagMixin {
    @Inject(method = "getDisplayName", at = @At("RETURN"), cancellable = true, require = 0)
    private void valtic$badge(CallbackInfoReturnable<Component> cir) {
        try {
            Component c = ValticHud.badged(((Player) (Object) this).getGameProfile(), cir.getReturnValue());
            if (c != null) cir.setReturnValue(c);
        } catch (Throwable ignored) {
        }
    }
}
