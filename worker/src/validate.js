// Checks a shared dump again before it is published, with the rules the server anonymized it by (rules.json is
// generated from server/internal/sharedump). Returns the problems found; an empty list means the dump may be published.

const PLAYER_GUID = /\bPlayer-\d+-[0-9A-Fa-f]{8}\b/;
const NAME_TREATMENTS = new Set(["playerName", "guildName", "correspondent", "petName", "label"]);
const MAX_PROBLEMS = 20;

export function validate(dump, rules) {
  const problems = [];
  if (!isObject(dump) || dump.format !== rules.format || dump.formatVersion !== rules.formatVersion) {
    return [`not a ${rules.format} file of version ${rules.formatVersion}`];
  }
  if (!isObject(dump.snapshot) || !isObject(dump.snapshot.character)) {
    return ["the file has no snapshot with a character section"];
  }
  const allowed = new Set([...rules.knownSections, ...rules.metaFields]);
  for (const section of Object.keys(dump.snapshot)) {
    if (!allowed.has(section)) problems.push(`section ${section} has no privacy rules`);
  }
  const check = new Checker(rules, problems);
  check.node("", dump.snapshot);
  check.text("character", dump.character);
  return problems.slice(0, MAX_PROBLEMS);
}

class Checker {
  constructor(rules, problems) {
    this.rules = rules;
    this.problems = problems;
    this.alias = new RegExp(rules.aliasPattern);
    this.playerKeyed = new Set(rules.playerKeyed);
    this.rulesByPath = new Map();
    this.pathRules = rules.pathRules.map((rule) => ({ rule, parts: rule.path.split(".") }));
  }

  node(path, value) {
    if (this.problems.length >= MAX_PROBLEMS) return;
    if (Array.isArray(value)) {
      value.forEach((item) => this.node(path + "[]", item));
      return;
    }
    if (!isObject(value)) {
      this.text(path, value);
      return;
    }
    if (this.playerKeyed.has(path)) {
      for (const key of Object.keys(value)) {
        if (!this.alias.test(key)) this.problems.push(`${path} is keyed by a name that is not an alias`);
      }
    }
    for (const [key, child] of Object.entries(value)) {
      const childPath = path ? `${path}.${key}` : key;
      const rule = this.ruleFor(childPath, key);
      if (rule && rule.treat === "drop") {
        this.problems.push(`${childPath} must have been removed`);
      } else if (rule && typeof child === "string") {
        this.treated(childPath, child, rule, value);
      } else {
        this.node(childPath, child);
      }
    }
  }

  treated(path, text, rule, parent) {
    if (text === "") return;
    if (rule.treat === "freeText") {
      if (text !== this.rules.removedText) this.problems.push(`${path} still holds free text`);
      return;
    }
    if (!NAME_TREATMENTS.has(rule.treat) || this.alias.test(text) || keepsDefault(rule, text, parent)) return;
    this.problems.push(`${path} holds a name that is not an alias`);
  }

  text(path, value) {
    if (typeof value === "string" && PLAYER_GUID.test(value)) {
      this.problems.push(`${path || "a value"} holds a player GUID`);
    } else if (isObject(value) || Array.isArray(value)) {
      this.node(path, value);
    }
  }

  // ruleFor is cached by path: list items repeat the same paths thousands of times.
  ruleFor(path, key) {
    if (!this.rulesByPath.has(path)) this.rulesByPath.set(path, this.findRule(path, key));
    return this.rulesByPath.get(path);
  }

  findRule(path, key) {
    const have = path.split(".");
    const byPath = this.pathRules.find(({ parts }) => matches(parts, have));
    if (byPath) return byPath.rule;
    const treat = this.rules.keyRules[key];
    return treat ? { treat } : null;
  }
}

function keepsDefault(rule, text, parent) {
  if (!rule.unless) return false;
  const sibling = parent[rule.unless];
  if (typeof sibling !== "string") return Boolean(rule.needsSibling);
  return fold(sibling) === fold(text);
}

function matches(want, have) {
  return want.length === have.length && want.every((part, i) => part === "*" || part === have[i]);
}

const fold = (text) => text.trim().toLowerCase();
const isObject = (value) => value !== null && typeof value === "object" && !Array.isArray(value);
