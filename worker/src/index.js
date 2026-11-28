// Wires the upload endpoint (handler.js) to the privacy rules and the publishers.

import rules from "./rules.json";
import { createHandler } from "./handler.js";
import { publishOnGitHub } from "./github.js";

// The first publisher's answer (the issue) goes back to the player; a Discord webhook would be one more entry.
export default createHandler({ rules, publishers: [publishOnGitHub] });
