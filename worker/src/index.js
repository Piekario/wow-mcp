// The upload endpoint for anonymized dumps: POST /dumps with {"dump": <file written by wow_share_dump>, "note"?}.
// It checks the dump again, limits how often and how much can be sent, and hands it to the publishers.

import rules from "./rules.json";
import { validate } from "./validate.js";
import { publishOnGitHub } from "./github.js";

const MAX_BYTES = 5 * 1024 * 1024;
const MAX_NOTE = 1000;
const DUPLICATE_DAYS = 30;

// The first publisher's answer (the issue) goes back to the player; a Discord webhook would be one more entry.
const publishers = [publishOnGitHub];

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname !== "/dumps") return answer(404, { error: "not found" });
    if (request.method !== "POST") return answer(405, { error: "use POST" });
    try {
      return await receive(request, env);
    } catch (err) {
      console.error(err);
      return answer(502, { error: "the dump could not be published; please use the issue form", form: env.FORM_URL });
    }
  },
};

async function receive(request, env) {
  const ip = request.headers.get("cf-connecting-ip") || "unknown";
  const { success } = await env.PER_IP.limit({ key: ip });
  if (!success) return answer(429, { error: "too many dumps from this address; try again in a minute" });

  if (Number(request.headers.get("content-length") || 0) > MAX_BYTES) return tooLarge();
  const text = await request.text();
  if (text.length > MAX_BYTES) return tooLarge();

  let body;
  try {
    body = JSON.parse(text);
  } catch {
    return answer(400, { error: "the body is not JSON" });
  }
  const note = typeof body.note === "string" ? body.note.trim().slice(0, MAX_NOTE) : "";
  const problems = validate(body.dump, rules);
  if (problems.length) return answer(422, { error: "the dump does not pass the privacy check", problems });

  const hash = await sha256(JSON.stringify(body.dump));
  const known = await env.SHARES.get(`dump:${hash}`);
  if (known) return answer(200, { issue: known, duplicate: true });

  const day = `day:${new Date().toISOString().slice(0, 10)}`;
  const today = Number((await env.SHARES.get(day)) || 0);
  if (today >= Number(env.DAILY_LIMIT)) {
    return answer(429, { error: "today's limit of shared dumps is reached; try tomorrow or use the issue form", form: env.FORM_URL });
  }
  await env.SHARES.put(day, String(today + 1), { expirationTtl: 2 * 86400 });

  let published;
  for (const publish of publishers) {
    const result = await publish(env, body.dump, note);
    published ??= result;
  }
  await env.SHARES.put(`dump:${hash}`, published.issue, { expirationTtl: DUPLICATE_DAYS * 86400 });
  return answer(201, published);
}

function tooLarge() {
  return answer(413, { error: `the dump is larger than ${MAX_BYTES / 1024 / 1024} MB; please use the issue form` });
}

async function sha256(text) {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
  return [...new Uint8Array(digest)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

function answer(status, body) {
  return new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json" } });
}
