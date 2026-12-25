#!/usr/bin/env bash
# Dumps the Minecraft API surface the Valtic menu uses, for each supported version,
# plus the current loader/tool versions. Output goes to the api-dump branch.
set -u
OUT=${1:-out}; mkdir -p "$OUT"; cd "$OUT"
W=$(mktemp -d)
curl -fsSL https://piston-meta.mojang.com/mc/game/version_manifest_v2.json -o "$W/manifest.json"

CLASSES="Hud HudElement CapeLayer PlayerCapeModel SubmitNodeCollector OrderedSubmitNodeCollector PlayerRenderState AvatarRenderState HumanoidRenderState LivingEntityRenderState EntityRenderState ModelPart Model EntityModel RenderType RenderTypes PlayerModel PlayerRenderer AvatarRenderer RenderLayer GpuFormat Gui TextureProvider TextureHandle RenderSystem GpuDevice GpuTexture GpuTextureView GpuSampler SamplerCache TextureFormat AddressMode FilterMode CommandEncoder PanoramaRenderer Panorama CubeMap MouseButtonInfo GuiGraphics GuiGraphicsExtractor GuiPipeline Screen TitleScreen Minecraft Window NativeImage DynamicTexture AbstractTexture TextureManager ResourceLocation Identifier SelectWorldScreen JoinMultiplayerScreen OptionsScreen ConnectScreen ServerAddress ServerData ServerList RenderPipelines MouseButtonEvent SimpleSoundInstance Component"
GREPS="UI_BUTTON_CLICK guiTextured GUI_TEXTURED"

# pick release ids
python3 - "$W/manifest.json" > "$W/ids.txt" <<'EOF'
import json,sys,re
m=json.load(open(sys.argv[1]))
rel=[v for v in m['versions'] if v['type']=='release']
want=['1.20.1','1.20.4','1.20.6','1.21.1','1.21.3','1.21.4','1.21.5','1.21.8','1.21.10','1.21.11']
out=[]
for w in want:
    for v in rel:
        if v['id']==w: out.append((w,v['url']))
for minor in ['26.1','26.2','26.3','26.4']:
    c=[v for v in rel if re.fullmatch(re.escape(minor)+r'(\.\d+)?',v['id'])]
    if c: out.append((c[0]['id'],c[0]['url']))  # manifest is newest first
for i,u in out: print(i,u)
print('ALL', ' '.join(v['id'] for v in rel[:60]), file=open('/dev/stderr','w'))
EOF
python3 -c "import json;m=json.load(open('$W/manifest.json'));print(' '.join(v['id'] for v in m['versions'] if v['type']=='release'][:80]))" > releases.txt

while read -r ID URL; do
  F="$ID.txt"; : > "$F"
  curl -fsSL "$URL" -o "$W/v.json"
  python3 - "$W/v.json" >> "$F" <<'EOF'
import json,sys
v=json.load(open(sys.argv[1]))
print('JAVA', v.get('javaVersion',{}).get('majorVersion'))
d=v['downloads']
print('CLIENT', d['client']['url'])
print('MAPPINGS', d.get('client_mappings',{}).get('url','none'))
EOF
  MAP=$(awk '/^MAPPINGS/{print $2}' "$F")
  if [ "$MAP" != "none" ]; then
    curl -fsSL "$MAP" -o "$W/map.txt"
    for C in $CLASSES; do
      awk -v c="$C" '
        /^#/ { next }
        /^[^ ]/ { p = 0; split($1, a, "."); if (a[length(a)] == c) p = 1 }
        p { print }' "$W/map.txt" | grep -v '^    [0-9]*:[0-9]*:void lambda\|lambda\$' >> "$F"
    done
    for G in $GREPS; do grep -n "$G" "$W/map.txt" | head -5 >> "$F"; done
  else
    curl -fsSL "$(awk '/^CLIENT/{print $2}' "$F")" -o "$W/client.jar"
    unzip -Z1 "$W/client.jar" | grep '^net/minecraft\|^com/mojang' | grep -v '\$' > "$W/list.txt"
    echo "== CLASSLIST (filtered)" >> "$F"
    grep -iE 'client/renderer/texture/|renderpearl/api/textures/|renderpearl/api/device/|Panorama|CubeMap|ConnectScreen|MouseButton|systems/RenderSystem' "$W/list.txt" | head -200 >> "$F"
    for C in $CLASSES; do
      for P in $(grep -E "/$C\.class$" "$W/list.txt"); do
        CN=${P%.class}; CN=${CN//\//.}
        echo "== javap $CN" >> "$F"
        javap -protected -cp "$W/client.jar" "$CN" >> "$F" 2>&1
      done
    done
    echo "== private screen members of Minecraft" >> "$F"
    javap -p -cp "$W/client.jar" net.minecraft.client.Minecraft | grep -i "screen" >> "$F"
    echo "== greps" >> "$F"
    for G in $GREPS; do
      for P in net/minecraft/sounds/SoundEvents.class; do javap -public -cp "$W/client.jar" "${P%.class}" 2>/dev/null | grep "$G" >> "$F"; done
    done
  fi
  echo "dumped $ID"
done < "$W/ids.txt"

# tool / loader versions
{
  echo "== fabric loader"; curl -fsSL https://meta.fabricmc.net/v2/versions/loader | python3 -c "import json,sys;print([x['version'] for x in json.load(sys.stdin)[:5]])"
  echo "== loom"; curl -fsSL https://maven.fabricmc.net/net/fabricmc/fabric-loom/maven-metadata.xml | grep -o '<version>[^<]*</version>' | tail -15
  echo "== moddev"; curl -fsSL https://maven.neoforged.net/releases/net/neoforged/moddev-gradle/maven-metadata.xml | grep -o '<version>[^<]*</version>' | tail -8
  echo "== neoforge (last 60)"; curl -fsSL https://maven.neoforged.net/releases/net/neoforged/neoforge/maven-metadata.xml | grep -o '<version>[^<]*</version>' | tail -60 | tr '\n' ' '; echo
  echo "== neoforge 20.x/21.x tails"
  curl -fsSL https://maven.neoforged.net/releases/net/neoforged/neoforge/maven-metadata.xml | grep -o '<version>[^<]*</version>' | sed 's/<[^>]*>//g' | awk -F. '{k=$1"."$2; last[k]=$0} END{for(k in last) print k, last[k]}' | sort -V
  echo "== gradle"; curl -fsSL https://services.gradle.org/versions/current | python3 -c "import json,sys;print(json.load(sys.stdin)['version'])"
  for ID in $(awk '{print $1}' "$W/ids.txt"); do
    echo "== fabric-api $ID"
    curl -fsSL "https://api.modrinth.com/v2/project/fabric-api/version?game_versions=%5B%22$ID%22%5D" | python3 -c "import json,sys;print([x['version_number'] for x in json.load(sys.stdin)[:2]])"
  done
} > tools.txt 2>&1
ls -la
