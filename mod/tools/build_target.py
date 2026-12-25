"""Builds the Valtic menu mod for one loader + Minecraft target.

    python3 mod/tools/build_target.py fabric 26.4.1
    python3 mod/tools/build_target.py neoforge 1.21.1 --dry   (only writes the project)

Targets and versions live in internal/core/modjars/targets.json (the launcher reads the
same file to pick a jar). Sources in mod/src use //#if MC>=12102 style switches.
The jar lands in mod/out/valtic-menu-<loader>-<mc>.jar.
"""
import json, os, re, shutil, subprocess, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))  # mod/
REPO = os.path.dirname(ROOT)
LOOM = "1.19.7"
MODDEV = "2.0.151"
FABRIC_LOADER = "0.20.1"
BOOST_TARGETS = {"1.21.1"}   # versions Valtic Boost's own mixins are written and checked for


def mc_code(v):
    p = [int(x) for x in re.findall(r"\d+", v)[:3]] + [0, 0, 0]
    if p[0] == 1:          # 1.21.4 -> 12104
        return 10000 + p[1] * 100 + p[2]
    return p[0] * 10000 + p[1] * 100 + p[2]   # 26.4.1 -> 260401


def preprocess(text, mc):
    gg = "GuiGraphicsExtractor" if mc >= 260100 else "GuiGraphics"   # GG_CLASS
    text = re.sub(r"\bGG\b", gg, text)
    out, stack = [], []  # stack of (active_parent, taken, active)
    active = True
    for line in text.split("\n"):
        s = line.strip()
        m = re.match(r"//#(if|elif|else|endif)\b(.*)", s)
        if m:
            kind, cond = m.group(1), m.group(2).strip()
            ev = lambda c: bool(eval(c.replace("&&", " and ").replace("||", " or "), {"MC": mc}))
            if kind == "if":
                stack.append([active, False, active])
                t = active and ev(cond)
                stack[-1][1] = t
                active = t
            elif kind == "elif":
                parent, taken, _ = stack[-1]
                t = parent and not taken and ev(cond)
                stack[-1][1] = taken or t
                active = t
            elif kind == "else":
                parent, taken, _ = stack[-1]
                active = parent and not taken
                stack[-1][1] = True
            else:
                active = stack.pop()[0]
            out.append(line)
            continue
        out.append(line if active else "//" + line)
    if stack:
        raise SystemExit("unclosed //#if")
    return "\n".join(out)


def main():
    loader, target = sys.argv[1], sys.argv[2]
    dry = "--dry" in sys.argv
    t = next(x for x in json.load(open(os.path.join(REPO, "internal/core/modjars/targets.json"))) if x["mc"] == target)
    mc = mc_code(target)
    obf = mc < 260000
    d = os.path.join(ROOT, "build", f"{loader}-{target}")
    shutil.rmtree(d, ignore_errors=True)
    jdir = os.path.join(d, "src/main/java/gg/valtic/menu")
    rdir = os.path.join(d, "src/main/resources")
    os.makedirs(jdir)
    os.makedirs(rdir)
    core = os.path.join(ROOT, "core/src/main/java/gg/valtic/menu")
    for name in os.listdir(core):
        if name.endswith(".java"):
            shutil.copy(os.path.join(core, name), jdir)
    for name in sorted(os.listdir(os.path.join(ROOT, "src"))):
        if name.endswith(".java"):
            open(os.path.join(jdir, name), "w").write(preprocess(open(os.path.join(ROOT, "src", name)).read(), mc))
    # assets: the Valtic V badge glyph (tab list)
    adir = os.path.join(ROOT, "assets")
    if os.path.isdir(adir):
        shutil.copytree(adir, os.path.join(rdir, "assets"))
    # Valtic Boost's own in-game optimisations (mixins), for the versions they're written for
    # Mixins: the V badge above Valtic players' heads goes into every version; Valtic Boost's
    # own optimisations only into the versions they're written and checked for.
    boost = True
    names = ["NameTagMixin", "ZoomFovMixin", "ZoomScrollMixin"] + (["ZoomCameraMixin"] if mc >= 260100 else []) + (["CrosshairMixin"] if mc < 260100 else ["CrosshairNewMixin"] + (["CrosshairHudMixin"] if mc >= 260200 else [])) + (["CapeMixin"] if 12002 <= mc < 12109 else ["CapeSkinMixin"] if mc >= 12109 else ["CapeOldMixin"]) + (["WavyCapeMixin"] if mc <= 12101 else ["WavyCapeStateMixin"] if mc < 12109 else ["WavyCapeSubmitMixin"]) + (["ElytraCloserMixin"] if mc <= 12101 else ["WingsCloserMixin"] if mc < 12109 else ["WingsSubmitCloserMixin"]) + (["DebugOverlayMixin", "SmallEntityCullMixin"] if target in BOOST_TARGETS else [])
    if boost:
        bdir = os.path.join(jdir, "boost")
        os.makedirs(bdir)
        for name in names:
            open(os.path.join(bdir, name + ".java"), "w").write(preprocess(open(os.path.join(ROOT, "src/boost", name + ".java")).read(), mc))
        cfg = {"required": False, "minVersion": "0.8", "package": "gg.valtic.menu.boost",
               "compatibilityLevel": "JAVA_%d" % t["java"], "client": names,
               "injectors": {"defaultRequire": 0}}
        if loader == "fabric" and obf:
            cfg["refmap"] = f"valtic-menu-{loader}-{target}-refmap.json"
        json.dump(cfg, open(os.path.join(rdir, "valtic_boost.mixins.json"), "w"), indent=2)
    sub = os.path.join(jdir, loader)
    os.makedirs(sub)
    entry = "ValticMenuFabric.java" if loader == "fabric" else "ValticMenuNeoForge.java"
    open(os.path.join(sub, entry), "w").write(preprocess(open(os.path.join(ROOT, "src", loader, entry)).read(), mc))

    java = t["java"]
    name = f"valtic-menu-{loader}-{target}"
    if loader == "fabric":
        plugin = "net.fabricmc.fabric-loom-remap" if obf else "net.fabricmc.fabric-loom"
        dep = "modImplementation" if obf else "implementation"
        mappings = "    mappings loom.officialMojangMappings()\n" if obf else ""
        open(os.path.join(d, "settings.gradle"), "w").write(
            "pluginManagement { repositories { maven { url = 'https://maven.fabricmc.net/' }; gradlePluginPortal(); mavenCentral() } }\n"
            f"rootProject.name = '{name}'\n")
        open(os.path.join(d, "build.gradle"), "w").write(f"""plugins {{ id '{plugin}' version '{LOOM}' }}
version = '1.0.0'
base {{ archivesName = '{name}' }}
java {{ toolchain {{ languageVersion = JavaLanguageVersion.of({java}) }} }}
repositories {{ maven {{ url = 'https://maven.fabricmc.net/' }} }}
dependencies {{
    minecraft 'com.mojang:minecraft:{target}'
{mappings}    {dep} 'net.fabricmc:fabric-loader:{FABRIC_LOADER}'
    {dep} 'net.fabricmc.fabric-api:fabric-api:{t["fabricApi"]}'
}}
tasks.withType(JavaCompile).configureEach {{ it.options.release = {java} }}
""")
        json.dump({
            "schemaVersion": 1, "id": "valtic_menu", "version": "1.0.0", "name": "Valtic Menu",
            "description": "Valtic's main menu, drawn by the Valtic Launcher.", "authors": ["Valtic"],
            "license": "All-Rights-Reserved", "environment": "client",
            "entrypoints": {"client": ["gg.valtic.menu.fabric.ValticMenuFabric"]},
            **({"mixins": ["valtic_boost.mixins.json"]} if boost else {}),
            "depends": {"fabricloader": ">=0.14.21", "fabric-api": "*", "minecraft": f">={t['min']} <={t['max']}", "java": f">={java}"},
        }, open(os.path.join(rdir, "fabric.mod.json"), "w"), indent=2)
    else:
        open(os.path.join(d, "settings.gradle"), "w").write(
            "pluginManagement { repositories { gradlePluginPortal(); maven { url = 'https://maven.neoforged.net/releases' } } }\n"
            f"rootProject.name = '{name}'\n")
        open(os.path.join(d, "build.gradle"), "w").write(f"""plugins {{
    id 'java-library'
    id 'net.neoforged.moddev' version '{MODDEV}'
}}
version = '1.0.0'
base {{ archivesName = '{name}' }}
java {{ toolchain {{ languageVersion = JavaLanguageVersion.of({java}) }} }}
neoForge {{
    version = '{t["neoforge"]}'
    mods {{ valtic_menu {{ sourceSet sourceSets.main }} }}
}}
tasks.withType(JavaCompile).configureEach {{ it.options.release = {java} }}
""")
        os.makedirs(os.path.join(rdir, "META-INF"))
        open(os.path.join(rdir, "META-INF/neoforge.mods.toml"), "w").write(f"""modLoader="javafml"
loaderVersion="[1,)"
license="All-Rights-Reserved"

[[mods]]
modId="valtic_menu"
version="1.0.0"
displayName="Valtic Menu"
description="Valtic's main menu, drawn by the Valtic Launcher."

[[dependencies.valtic_menu]]
modId="minecraft"
type="required"
versionRange="[{t['min']},{t['max']}]"
ordering="NONE"
side="CLIENT"
""" + ('\n[[mixins]]\nconfig="valtic_boost.mixins.json"\n' if boost else ""))
    if dry:
        print("wrote", d)
        return
    envs = [k for k in os.environ if re.fullmatch(r"JAVA_HOME_\d+_X64", k)]
    cmd = ["gradle", "build", "--no-daemon", "--stacktrace"]
    if envs:
        cmd.append("-Porg.gradle.java.installations.fromEnv=" + ",".join(envs))
    import time
    for attempt in range(4):   # Maven Central sometimes rate-limits; wait and try again
        r = subprocess.run(cmd, cwd=d)
        if r.returncode == 0:
            break
        if attempt < 3:
            time.sleep(45 * (attempt + 1))
    if r.returncode != 0:
        raise SystemExit(r.returncode)
    libs = os.path.join(d, "build/libs")
    jar = [f for f in os.listdir(libs) if f.endswith(".jar") and "-sources" not in f and "-dev" not in f][0]
    os.makedirs(os.path.join(ROOT, "out"), exist_ok=True)
    shutil.copy(os.path.join(libs, jar), os.path.join(ROOT, "out", name + ".jar"))
    print("built", name)
    if loader == "neoforge" and target == "1.21.1" and os.environ.get("GITHUB_ACTIONS"):
        build_voxy()


# Voxy (LOD far view) for the Valtic SMP pack: the community NeoForge 1.21.1 port, built from source
# and shipped inside the launcher (it has no downloadable release).
VOXY_REPO = "https://github.com/j-shelfwood/voxy-neoforge"
VOXY_COMMIT = "89636aa8261f46c6e31c14f2d9a55a9e40b93f59"


def build_voxy():
    try:
        d = os.path.join(ROOT, "build", "voxy-neoforge")
        if not os.path.isdir(os.path.join(d, ".git")):
            shutil.rmtree(d, ignore_errors=True)
            subprocess.run(["git", "clone", "-q", VOXY_REPO, d], check=True, timeout=300)
        subprocess.run(["git", "-C", d, "checkout", "-q", VOXY_COMMIT], check=True, timeout=120)
        env = dict(os.environ)
        if env.get("JAVA_HOME_21_X64"):
            env["JAVA_HOME"] = env["JAVA_HOME_21_X64"]
        gw = os.path.join(d, "gradlew")
        os.chmod(gw, 0o755)
        r = subprocess.run([gw, "build", "-x", "test", "--no-daemon", "--console=plain"], cwd=d, env=env, timeout=1800)
        if r.returncode != 0:
            print("voxy build failed (the menu mod is still fine)")
            return
        libs = os.path.join(d, "build", "libs")
        jars = [f for f in os.listdir(libs) if f.endswith(".jar") and not any(x in f for x in ("-sources", "-dev", "-slim", "-javadoc"))]
        jars.sort(key=lambda f: os.path.getsize(os.path.join(libs, f)), reverse=True)
        if not jars:
            print("voxy build made no jar")
            return
        shutil.copy(os.path.join(libs, jars[0]), os.path.join(ROOT, "out", "extra-voxy-neoforge-1.21.1.jar"))
        print("built voxy", jars[0], os.path.getsize(os.path.join(libs, jars[0])))
    except Exception as e:
        print("voxy build skipped:", e)


if __name__ == "__main__":
    main()
