import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { deflateRawSync, deflateSync, gzipSync } from "node:zlib";
import { decodeBlob, BlobError } from "../src/blob.js";
import { validate } from "../src/validate.js";

const rules = JSON.parse(readFileSync(new URL("../src/rules.json", import.meta.url)));
const raw = readFileSync(new URL("./sample.json", import.meta.url), "utf8");
const sample = JSON.parse(raw);
const blobOf = (bytes) => `WowMcpDump1!${Buffer.from(bytes).toString("base64")}!`;
const MAX = 5 * 1024 * 1024;

test("raw deflate, zlib and gzip decode to the same dump that passes validate", async () => {
  for (const pack of [deflateRawSync, deflateSync, gzipSync]) {
    const dump = await decodeBlob(blobOf(pack(raw)), MAX);
    assert.deepEqual(dump, sample);
    assert.deepEqual(validate(dump, rules), []);
  }
});

test("a pasted page address is cut down to its text", async () => {
  const blob = blobOf(deflateRawSync(raw));
  assert.deepEqual(await decodeBlob(`https://share.piekasz.tv/#${blob}`, MAX), sample);
});

test("whitespace and line breaks anywhere are tolerated", async () => {
  const body = blobOf(deflateRawSync(raw)).slice(12, -1).replace(/(.{20})/g, "$1\n ");
  assert.deepEqual(await decodeBlob(`\n  WowMcp Dump1!${body} !\n`, MAX), sample);
});

test("broken input throws BlobError", async () => {
  const good = blobOf(deflateRawSync(raw));
  const cases = {
    "cut at the end": good.slice(0, -1),
    "cut in the middle": good.slice(0, 40),
    "no prefix": good.slice(12),
    "bad base64": "WowMcpDump1!not base64 ***!",
    "garbage bytes": blobOf(Buffer.from("this is not compressed data at all")),
    "not JSON": blobOf(deflateRawSync("hello")),
    "empty": "",
  };
  for (const [name, text] of Object.entries(cases)) {
    await assert.rejects(decodeBlob(text, MAX), BlobError, name);
  }
});

test("an over-limit payload is stopped", async () => {
  const bomb = blobOf(deflateRawSync(Buffer.alloc(2 * 1024 * 1024, "a")));
  await assert.rejects(decodeBlob(bomb, 1024 * 1024), (err) => err instanceof BlobError && /larger than/.test(err.message));
});

test("the copies the addon makes inside the game pass the privacy check", async () => {
  for (const file of ["WowMcp.json", "WowMcp_legacy.json", "WowMcp_forever.json", "WowMcp_dede.json"]) {
    const made = readFileSync(new URL(`../../server/testdata/ingame/${file}`, import.meta.url), "utf8");
    assert.deepEqual(validate(await decodeBlob(blobOf(deflateRawSync(made)), MAX), rules), [], file);
  }
});
