import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { deflateRawSync } from "node:zlib";
import { createHandler } from "../src/handler.js";

const rules = JSON.parse(readFileSync(new URL("../src/rules.json", import.meta.url)));
const raw = readFileSync(new URL("./sample.json", import.meta.url), "utf8");
const blobOf = (text) => `WowMcpDump1!${deflateRawSync(text).toString("base64")}!`;

function setup() {
  const published = [];
  const store = new Map();
  const env = {
    PER_IP: { limit: async () => ({ success: true }) },
    SHARES: { get: async (k) => store.get(k) ?? null, put: async (k, v) => void store.set(k, v) },
    DAILY_LIMIT: "50",
    FORM_URL: "https://github.com/example/form",
  };
  const publish = async (_env, dump, note) => {
    published.push({ dump, note });
    return { issue: "https://github.com/example/issues/1", number: 1 };
  };
  const handler = createHandler({ rules, publishers: [publish] });
  const post = (body) =>
    handler.fetch(new Request("https://share.test/dumps", { method: "POST", body: JSON.stringify(body) }), env);
  return { handler, env, post, published };
}

test("GET / serves the paste page with a strict CSP", async () => {
  const { handler, env } = setup();
  const res = await handler.fetch(new Request("https://share.test/"), env);
  assert.equal(res.status, 200);
  assert.match(res.headers.get("content-type"), /^text\/html/);
  assert.match(res.headers.get("content-security-policy"), /default-src 'none'/);
  assert.equal(res.headers.get("x-content-type-options"), "nosniff");
  assert.match(await res.text(), /Share a WowMcp dump/);
  assert.equal((await handler.fetch(new Request("https://share.test/other"), env)).status, 404);
});

test("a good blob is published", async () => {
  const { post, published } = setup();
  const res = await post({ blob: blobOf(raw), note: " hello " });
  assert.equal(res.status, 201);
  assert.equal((await res.json()).number, 1);
  assert.equal(published[0].note, "hello");
});

test("a blob with a real name is refused with problems", async () => {
  const { post, published } = setup();
  const dump = JSON.parse(raw);
  dump.snapshot.character.name = "Realname";
  const res = await post({ blob: blobOf(JSON.stringify(dump)) });
  assert.equal(res.status, 422);
  assert.ok((await res.json()).problems.length > 0);
  assert.equal(published.length, 0);
});

test("a cut blob answers 400 with the form", async () => {
  const { post } = setup();
  const res = await post({ blob: blobOf(raw).slice(0, -1) });
  assert.equal(res.status, 400);
  const body = await res.json();
  assert.match(body.error, /not complete/);
  assert.equal(body.form, "https://github.com/example/form");
});

test("the old dump body still works, and a repeat is a duplicate", async () => {
  const { post } = setup();
  assert.equal((await post({ dump: JSON.parse(raw) })).status, 201);
  const again = await post({ blob: blobOf(raw) });
  assert.equal(again.status, 200);
  assert.equal((await again.json()).duplicate, true);
});
