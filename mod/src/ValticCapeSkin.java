package gg.valtic.menu;

// Valtic capes on 1.21.9 and newer (including 26.x). Those versions describe a player's skin
// and cape as "client assets" instead of plain texture names, and the drawing code changed a
// lot, so this works on the skin record by its shape (reflection) instead of by name:
// it swaps in a cape that points at the cape picture shipped in this mod's own resources
// (assets/valtic/textures/cape/<id>.png), which the game then loads like any other texture.

//#if MC>=12111
import net.minecraft.resources.Identifier;
//#else
import net.minecraft.resources.ResourceLocation;
//#endif

import java.lang.reflect.Constructor;
import java.lang.reflect.Method;
import java.lang.reflect.RecordComponent;
import java.util.HashMap;
import java.util.Map;

public final class ValticCapeSkin {
    private ValticCapeSkin() {}

    private static boolean broken;
    private static Method profileGetter;
    private static final Map<Class<?>, Object[]> shapes = new HashMap<>(); // skin class -> {ctor, accessors, capeIndex}
    private static final Map<String, Object> assets = new HashMap<>();     // cape id -> cape asset

    private static Object location(String path) {
//#if MC>=12111
        return Identifier.fromNamespaceAndPath("valtic", path);
//#elif MC>=12100
        return ResourceLocation.fromNamespaceAndPath("valtic", path);
//#else
        return new ResourceLocation("valtic", path);
//#endif
    }

    /** Called with the PlayerInfo and the skin it returned; gives back a skin with the Valtic cape, or null. */
    public static Object withCape(Object playerInfo, Object skin) {
        if (broken || skin == null) return null;
        try {
            String name = nameOf(playerInfo);
            String id = ValticCapes.frameId(ValticCapes.wornBy(name));
            if (id == null) return null;
            Class<?> sc = skin.getClass();
            if (!sc.isRecord()) return null;
            Object[] shape = shapes.get(sc);
            if (shape == null) { shape = learn(sc); if (shape == null) { broken = true; return null; } shapes.put(sc, shape); }
            Constructor<?> ctor = (Constructor<?>) shape[0];
            Method[] acc = (Method[]) shape[1];
            int capeAt = (Integer) shape[2];
            Object cape = asset(id, acc[capeAt].getReturnType());
            if (cape == null) return null;
            Object[] args = new Object[acc.length];
            for (int i = 0; i < acc.length; i++) args[i] = i == capeAt ? cape : acc[i].invoke(skin);
            return ctor.newInstance(args);
        } catch (Throwable t) {
            broken = true;
            return null;
        }
    }

    private static String nameOf(Object playerInfo) throws Exception {
        if (profileGetter == null) {
            for (Method m : playerInfo.getClass().getMethods())
                if (m.getParameterCount() == 0 && m.getReturnType().getName().equals("com.mojang.authlib.GameProfile")) { profileGetter = m; break; }
            if (profileGetter == null) throw new IllegalStateException("no profile");
        }
        Object prof = profileGetter.invoke(playerInfo);
        Method n;
        try { n = prof.getClass().getMethod("name"); } catch (NoSuchMethodException e) { n = prof.getClass().getMethod("getName"); }
        return (String) n.invoke(prof);
    }

    /** Finds the cape slot: the 2nd of the first run of same-typed components (body, cape, elytra). */
    private static Object[] learn(Class<?> sc) throws Exception {
        RecordComponent[] rc = sc.getRecordComponents();
        Class<?>[] types = new Class<?>[rc.length];
        Method[] acc = new Method[rc.length];
        for (int i = 0; i < rc.length; i++) {
            types[i] = rc[i].getType();
            acc[i] = rc[i].getAccessor();
            acc[i].setAccessible(true);
        }
        int capeAt = -1;
        for (int i = 0; i + 1 < rc.length; i++)
            if (types[i] == types[i + 1] && !types[i].isPrimitive() && types[i] != String.class) { capeAt = i + 1; break; }
        if (capeAt < 0) return null;
        Constructor<?> ctor = sc.getDeclaredConstructor(types);
        ctor.setAccessible(true);
        return new Object[]{ctor, acc, capeAt};
    }

    /** A cape asset of the given type pointing at our bundled texture. */
    private static Object asset(String id, Class<?> type) throws Exception {
        Object a = assets.get(id);
        if (a != null) return a;
        Object full = location("textures/cape/" + id + ".png");
        Object shortId = location("cape/" + id);
        Class<?> loc = full.getClass();
        java.util.List<Class<?>> cands = new java.util.ArrayList<>();
        try { Class<?>[] p = type.getPermittedSubclasses(); if (p != null) cands.addAll(java.util.Arrays.asList(p)); } catch (Throwable ignored) {}
        cands.addAll(java.util.Arrays.asList(type.getDeclaredClasses()));
        if (type.getEnclosingClass() != null) cands.addAll(java.util.Arrays.asList(type.getEnclosingClass().getDeclaredClasses()));
        if (type.isAssignableFrom(loc)) { assets.put(id, full); return full; }   // plain texture names
        // prefer a record built only from texture names: (id, texturePath)
        for (Class<?> c : cands) {
            if (!type.isAssignableFrom(c) || c.isInterface()) continue;
            for (Constructor<?> k : c.getDeclaredConstructors()) {
                Class<?>[] ps = k.getParameterTypes();
                boolean allLoc = ps.length > 0;
                for (Class<?> p : ps) allLoc &= p == loc;
                if (!allLoc) continue;
                k.setAccessible(true);
                Object[] args = new Object[ps.length];
                if (ps.length == 1) args[0] = shortId;
                else { args[0] = shortId; for (int i = 1; i < ps.length; i++) args[i] = full; }
                a = k.newInstance(args);
                assets.put(id, a);
                return a;
            }
        }
        return null;
    }
}
