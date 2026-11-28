// Publishes an accepted dump on GitHub: the file as a secret gist, an issue that links it, and the issue in the
// project board. Every call uses the token in env.GITHUB_TOKEN (scopes: public_repo, gist, project).

const API = "https://api.github.com";

export async function publishOnGitHub(env, dump, note) {
  const gist = await call(env, "POST", "/gists", {
    description: `wow-mcp shared dump: ${describe(dump.character)}`,
    public: false,
    files: { [dumpFileName(dump.character)]: { content: JSON.stringify(dump, null, 1) } },
  });
  const issue = await call(env, "POST", `/repos/${env.REPO}/issues`, {
    title: `Shared dump: ${describe(dump.character)}`,
    body: issueBody(dump, gist.html_url, note),
    labels: [env.LABEL],
  });
  await addToProject(env, issue.node_id);
  return { issue: issue.html_url, number: issue.number };
}

async function addToProject(env, contentId) {
  const found = await graphql(env, "query($login:String!,$number:Int!){user(login:$login){projectV2(number:$number){id}}}", {
    login: env.PROJECT_OWNER,
    number: Number(env.PROJECT_NUMBER),
  });
  await graphql(env, "mutation($p:ID!,$c:ID!){addProjectV2ItemById(input:{projectId:$p,contentId:$c}){item{id}}}", {
    p: found.user.projectV2.id,
    c: contentId,
  });
}

async function graphql(env, query, variables) {
  const answer = await call(env, "POST", "/graphql", { query, variables });
  if (answer.errors) throw new Error(`GitHub GraphQL: ${answer.errors.map((e) => e.message).join("; ")}`);
  return answer.data;
}

async function call(env, method, path, body) {
  const response = await fetch(API + path, {
    method,
    headers: {
      authorization: `Bearer ${env.GITHUB_TOKEN}`,
      accept: "application/vnd.github+json",
      "user-agent": "wow-mcp-share",
      "content-type": "application/json",
    },
    body: JSON.stringify(body),
  });
  if (!response.ok) throw new Error(`GitHub ${method} ${path}: ${response.status} ${await response.text()}`);
  return response.json();
}

export function issueBody(dump, gistUrl, note) {
  const c = dump.character || {};
  const report = dump.report || {};
  const rows = [
    ["Class", c.class],
    ["Race", c.race],
    ["Faction", c.faction],
    ["Level", c.level],
    ["Language", c.locale],
    ["Client", [c.clientVersion, c.clientBuild].filter(Boolean).join(" build ")],
    ["Addon", c.addonVersion],
    ["Server", dump.serverVersion],
  ].filter(([, value]) => value !== undefined && value !== "");
  const lines = [
    "A dump sent from wow-mcp with the player's consent. The upload endpoint checked the anonymization again before publishing it.",
    "",
    "| | |",
    "|---|---|",
    ...rows.map(([key, value]) => `| ${key} | ${plain(value)} |`),
    "",
    `**The dump:** ${gistUrl}`,
    "",
    `Sections: ${(report.sections || []).map(plain).join(", ")}`,
  ];
  if (report.sectionsLeftOut && report.sectionsLeftOut.length) {
    lines.push(`Left out (no privacy rules yet): ${report.sectionsLeftOut.map(plain).join(", ")}`);
  }
  if (note) lines.push("", "**The player's note:**", "", ...quote(note));
  return lines.join("\n");
}

export function dumpFileName(c = {}) {
  const parts = ["wow-mcp-dump", plain(c.class || "unknown").toLowerCase(), plain(c.level ?? ""), plain(c.locale || "")];
  return parts.filter(Boolean).join("-").replace(/ /g, "") + ".json";
}

function describe(c = {}) {
  return [c.class, c.level, c.locale, c.clientVersion]
    .filter((v) => v !== undefined && v !== "")
    .map(plain)
    .join(" ");
}

// plain keeps a value from the dump short and free of markup: it lands in a public issue.
function plain(value) {
  return String(value)
    .replace(/[^A-Za-z0-9 ._-]/g, "")
    .slice(0, 40);
}

// quote keeps the player's note inside a quote and stops it from mentioning people.
function quote(note) {
  return note
    .replace(/@/g, "@​")
    .split(/\r?\n/)
    .map((line) => `> ${line}`);
}
