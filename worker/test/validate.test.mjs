import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { validate } from "../src/validate.js";
import { issueBody, dumpFileName } from "../src/github.js";

const rules = JSON.parse(readFileSync(new URL("../src/rules.json", import.meta.url)));
const sample = () => JSON.parse(readFileSync(new URL("./sample.json", import.meta.url)));

test("a dump shared by the server passes", () => {
  assert.deepEqual(validate(sample(), rules), []);
});

test("names, free text, GUIDs, realms and unknown sections are caught", () => {
  const cases = [
    [(d) => (d.snapshot.character.name = "Realname"), /character.name holds a name/],
    [(d) => (d.snapshot.character.realm = "Somewhere"), /character.realm must have been removed/],
    [(d) => (d.snapshot.note = { text: "call me at home" }), /note.text still holds free text/],
    [(d) => (d.snapshot.macros = [{ name: "Macro 1", body: "/w Friend hi" }]), /macros\[\].body still holds free text/],
    [(d) => (d.snapshot.guild = { members: [{ name: "Realname" }] }), /guild.members\[\].name holds a name/],
    [(d) => (d.snapshot.inspect = { Realname: {} }), /inspect is keyed by a name/],
    [(d) => (d.snapshot.quests = [{ text: "Player-6842-0ABCDEF1" }]), /player GUID/],
    [(d) => (d.snapshot.secretSection = {}), /secretSection has no privacy rules/],
    [(d) => (d.format = "something"), /not a wow-mcp-shared-dump file/],
  ];
  for (const [spoil, want] of cases) {
    const dump = sample();
    spoil(dump);
    const problems = validate(dump, rules);
    assert.ok(problems.some((p) => want.test(p)), `${want}: ${JSON.stringify(problems)}`);
  }
});

test("a pet still called after its family keeps the name", () => {
  const dump = sample();
  dump.snapshot.pet = { name: "Wolf", family: "Wolf" };
  assert.deepEqual(validate(dump, rules), []);
});

test("the issue keeps markup and mentions out", () => {
  const dump = sample();
  dump.character.class = "<img src=x>|Warlock";
  const body = issueBody(dump, "https://gist.example/1", "hi @someone\n**bold**");
  assert.ok(!body.includes("<img"));
  assert.ok(!body.includes("|Warlock"));
  assert.ok(body.includes("@​someone"));
  assert.ok(body.includes("> **bold**"));
  assert.equal(dumpFileName({ class: "../War lock", level: 31, locale: "enUS" }), "wow-mcp-dump-..warlock-31-enUS.json");
});
