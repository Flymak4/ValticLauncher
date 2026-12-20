package gg.valtic.menu.boost;

/** Valtic Boost's in-game optimisations. Only active when the launcher has Boost switched on. */
public final class BoostFlags {
    public static final boolean ON = "1".equals(System.getenv("VALTIC_BOOST"));
    /** Small things (dropped items, XP orbs, arrows) aren't drawn further away than this. */
    public static final double SMALL_ENTITY_DIST_SQ = 48.0 * 48.0;
    /** The F3 screen's text is rebuilt this often instead of every frame. */
    public static final long DEBUG_REFRESH_MS = 200;

    private BoostFlags() {}
}
