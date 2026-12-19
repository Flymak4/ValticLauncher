// Edge function: exchange a Minecraft access token for a Valtic friends session.
import { createClient } from "npm:@supabase/supabase-js@2";

const URL_ = Deno.env.get("SUPABASE_URL")!;
function pick(single: string, multi: string) {
  const v = Deno.env.get(single);
  if (v) return v;
  try { const o = JSON.parse(Deno.env.get(multi) ?? "{}"); return o.default ?? Object.values(o)[0] ?? ""; }
  catch { return ""; }
}
const ANON = pick("SUPABASE_ANON_KEY", "SUPABASE_PUBLISHABLE_KEYS");
const SERVICE = pick("SUPABASE_SERVICE_ROLE_KEY", "SUPABASE_SECRET_KEYS");
// Password seed: dedicated secret if set, else the service key.
const SEED = Deno.env.get("VALTIC_SEED") || SERVICE;

async function hmac(key: string, msg: string) {
  const k = await crypto.subtle.importKey("raw", new TextEncoder().encode(key),
    { name: "HMAC", hash: "SHA-256" }, false, ["sign"]);
  const sig = await crypto.subtle.sign("HMAC", k, new TextEncoder().encode(msg));
  return [...new Uint8Array(sig)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

const json = (b: unknown, s = 200) =>
  new Response(JSON.stringify(b), { status: s, headers: { "content-type": "application/json" } });

Deno.serve(async (req) => {
  if (req.method !== "POST") return json({ error: "POST only" }, 405);
  let token = "";
  try { token = (await req.json()).mc_token ?? ""; } catch { /* ignore */ }
  if (!token) return json({ error: "missing mc_token" }, 400);

  const pr = await fetch("https://api.minecraftservices.com/minecraft/profile", {
    headers: { authorization: "Bearer " + token },
  });
  if (!pr.ok) return json({ error: "invalid minecraft token" }, 401);
  const prof = await pr.json() as { id: string; name: string };
  if (!prof.id) return json({ error: "no minecraft profile" }, 401);

  const email = prof.id + "@players.valtic.app";
  const password = await hmac(SEED,"valtic:" + prof.id);
  const admin = createClient(URL_, SERVICE, { auth: { persistSession: false } });
  await admin.auth.admin.createUser({ email, password, email_confirm: true }).catch(() => {});

  const anon = createClient(URL_, ANON, { auth: { persistSession: false } });
  const { data, error } = await anon.auth.signInWithPassword({ email, password });
  if (error || !data.session) return json({ error: error?.message ?? "login failed" }, 500);

  await admin.from("profiles").upsert({
    id: data.user!.id, mc_uuid: prof.id, name: prof.name, last_seen: new Date().toISOString(),
  });

  return json({
    access_token: data.session.access_token,
    refresh_token: data.session.refresh_token,
    expires_at: data.session.expires_at,
    user_id: data.user!.id,
    name: prof.name,
    mc_uuid: prof.id,
  });
});
