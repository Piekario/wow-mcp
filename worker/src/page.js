// The paste page served on GET /: the player pastes the text from `/mcp share` and sends it to POST /dumps.

export const page = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Share a WowMcp dump</title>
<style>
  :root { color-scheme: light dark; --bg: #fff; --fg: #1d1d1f; --muted: #5f6368; --line: #c4c7cc; --accent: #0b5cad; --ok: #1a7f37; --bad: #b3261e; }
  @media (prefers-color-scheme: dark) { :root { --bg: #16181c; --fg: #e8eaed; --muted: #a0a4ab; --line: #444950; --accent: #7db7ff; --ok: #56d364; --bad: #ff8a80; } }
  body { margin: 0 auto; max-width: 42rem; padding: 1rem; background: var(--bg); color: var(--fg); font: 1rem/1.5 system-ui, sans-serif; }
  label { display: block; margin-top: 1rem; font-weight: 600; }
  textarea, input { box-sizing: border-box; width: 100%; padding: .5rem; border: 1px solid var(--line); border-radius: 4px; background: var(--bg); color: var(--fg); font: inherit; }
  textarea { height: 14rem; font-family: ui-monospace, monospace; font-size: .85rem; }
  button { margin-top: 1rem; padding: .6rem 1.4rem; border: 0; border-radius: 4px; background: var(--accent); color: var(--bg); font: inherit; font-weight: 600; cursor: pointer; }
  button:disabled { opacity: .5; cursor: wait; }
  #status { margin-top: 1rem; }
  #status.ok { color: var(--ok); }
  #status.bad { color: var(--bad); }
  a { color: var(--accent); }
  .hint { color: var(--muted); font-size: .9rem; }
</style>
</head>
<body>
<main>
<h1>Share a WowMcp dump</h1>
<p>The address the game gives you with <code>/mcp share</code> holds an anonymized dump: your character, realm, guild and other players' names are replaced in the game.
This page checks that again before anything is published, and the result becomes a public issue in the wow-mcp project on GitHub.</p>
<form id="form">
  <label for="blob">Text from the game (filled in when you opened the address from the game; you can also paste it here)</label>
  <textarea id="blob" required spellcheck="false" autocomplete="off"></textarea>
  <label for="note">Note (optional)</label>
  <input id="note" maxlength="1000" autocomplete="off">
  <p class="hint">For example what did not work for you. Up to 1000 characters; it is published with the dump.</p>
  <button id="send" type="submit">Share</button>
</form>
<div id="status" role="status" aria-live="polite" tabindex="-1"></div>
</main>
<script>
const form = document.getElementById("form");
const send = document.getElementById("send");
const status = document.getElementById("status");

function show(kind, ...parts) {
  status.className = kind;
  status.replaceChildren(...parts);
}

function text(tag, content) {
  const el = document.createElement(tag);
  el.textContent = content;
  return el;
}

function link(url, label) {
  const a = text("a", label);
  if (typeof url === "string" && url.startsWith("https://github.com/")) a.href = url;
  return a;
}

function succeeded(data) {
  const said = data.duplicate ? "Thank you. This dump was already shared: " : "Thank you, your dump is shared: ";
  show("ok", text("span", said), link(data.issue, "the issue on GitHub"));
}

function failed(data) {
  const parts = [text("div", data.error || "Something went wrong.")];
  if (Array.isArray(data.problems)) {
    const list = document.createElement("ul");
    for (const problem of data.problems) list.append(text("li", String(problem)));
    parts.push(list);
  }
  if (data.form) parts.push(link(data.form, "Use the issue form instead"));
  show("bad", ...parts);
}

// The dump arrives after the # of the address, which the browser does not send anywhere. It is moved into the
// box and taken out of the address, so the long text does not stay in the history entry.
if (location.hash.length > 1) {
  const unescaped = location.hash.slice(1).replace(/%([0-9A-Fa-f]{2})/g, (_, hex) => String.fromCharCode(parseInt(hex, 16)));
  document.getElementById("blob").value = unescaped;
  history.replaceState(null, "", location.pathname);
  show("", text("span", "Your dump from the game is filled in. Add a note if you like and press Share."));
  send.focus();
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  send.disabled = true;
  show("", text("span", "Sending..."));
  try {
    const response = await fetch("/dumps", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ blob: document.getElementById("blob").value, note: document.getElementById("note").value }),
    });
    const data = await response.json();
    if (response.ok) succeeded(data); else failed(data);
  } catch {
    failed({ error: "Could not reach the server. Check your connection and try again." });
  } finally {
    send.disabled = false;
    status.focus();
  }
});
</script>
</body>
</html>
`;
