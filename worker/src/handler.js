// The upload endpoint for anonymized dumps: POST /dumps with {"dump": <file written by wow_share_dump>, "note"?}
// or {"blob": <text copied from the game>, "note"?}, and the paste page on GET /.
// It checks the dump again, limits how often and how much can be sent, and hands it to the publishers.

import { validate } from "./validate.js";
import { decodeBlob, BlobError } from "./blob.js";
import { page } from "./page.js";

const MAX_BYTES = 5 * 1024 * 1024;
const MAX_NOTE = 1000;
const DUPLICATE_DAYS = 30;

const PAGE_HEADERS = {
  "content-type": "text/html; charset=utf-8",
  "content-security-policy":
    "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; form-action 'none'; base-uri 'none'; frame-ancestors 'none'",
  "x-content-type-options": "nosniff",
  "referrer-policy": "no-referrer",
};

export function createHandler({ rules, publishers }) {
  return {
    async fetch(request, env) {
      const url = new URL(request.url);
      if (url.pathname === "/" && (request.method === "GET" || request.method === "HEAD")) {
        return new Response(request.method === "HEAD" ? null : page, { headers: PAGE_HEADERS });
      }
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

    const body = await readBody(request);
    if (body.failure) return body.failure;
    let dump = body.json.dump;
    if (typeof body.json.blob === "string") {
      try {
        dump = await decodeBlob(body.json.blob, MAX_BYTES);
      } catch (err) {
        if (!(err instanceof BlobError)) throw err;
        return answer(400, { error: err.message, form: env.FORM_URL });
      }
    }
    const note = typeof body.json.note === "string" ? body.json.note.trim().slice(0, MAX_NOTE) : "";
    const problems = validate(dump, rules);
    if (problems.length) return answer(422, { error: "the dump does not pass the privacy check", problems });
    return share(env, dump, note);
  }

  async function share(env, dump, note) {
    const hash = await sha256(JSON.stringify(dump));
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
      const result = await publish(env, dump, note);
      published ??= result;
    }
    await env.SHARES.put(`dump:${hash}`, published.issue, { expirationTtl: DUPLICATE_DAYS * 86400 });
    return answer(201, published);
  }
}

async function readBody(request) {
  if (Number(request.headers.get("content-length") || 0) > MAX_BYTES) return { failure: tooLarge() };
  const text = await request.text();
  if (text.length > MAX_BYTES) return { failure: tooLarge() };
  try {
    return { json: JSON.parse(text) ?? {} };
  } catch {
    return { failure: answer(400, { error: "the body is not JSON" }) };
  }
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
