// Decodes the text the game addon copies for sharing: WowMcpDump1!<base64 of a deflate-compressed JSON>!

const PREFIX = "WowMcpDump1!";
const SUFFIX = "!";
const RECOPY = "copy it again from the game (click the box, Ctrl+A, Ctrl+C)";

export class BlobError extends Error {}

export async function decodeBlob(text, maxBytes) {
  const bytes = fromBase64(payload(text));
  const json = await inflate(bytes, maxBytes);
  try {
    return JSON.parse(json);
  } catch {
    throw new BlobError("the text does not hold a dump: " + RECOPY);
  }
}

function payload(text) {
  // The game hands the text out inside the page address, so a pasted address is cut down to its text.
  const pasted = String(text).replace(/\s+/g, "");
  const clean = pasted.slice(Math.max(pasted.indexOf(PREFIX), 0));
  if (!clean.startsWith(PREFIX) || !clean.endsWith(SUFFIX) || clean.length < PREFIX.length + SUFFIX.length) {
    throw new BlobError("the text is not complete: " + RECOPY);
  }
  return clean.slice(PREFIX.length, -SUFFIX.length);
}

function fromBase64(base64) {
  if (!/^[A-Za-z0-9+/]*={0,2}$/.test(base64) || base64.length % 4 === 1) {
    throw new BlobError("the text is damaged: " + RECOPY);
  }
  try {
    return Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
  } catch {
    throw new BlobError("the text is damaged: " + RECOPY);
  }
}

// The client's compressor is not known yet, so the container is told from the first bytes.
function formats(bytes) {
  const [b0, b1] = bytes;
  if (b0 === 0x1f && b1 === 0x8b) return ["gzip"];
  if ((b0 & 0x0f) === 8 && ((b0 << 8) | b1) % 31 === 0) return ["deflate", "deflate-raw"];
  return ["deflate-raw"];
}

async function inflate(bytes, maxBytes) {
  for (const format of formats(bytes)) {
    try {
      return await readLimited(bytes, format, maxBytes);
    } catch (err) {
      if (err instanceof BlobError && err.tooLarge) throw err;
    }
  }
  throw new BlobError("the text could not be unpacked: " + RECOPY);
}

async function readLimited(bytes, format, maxBytes) {
  const reader = new Blob([bytes]).stream().pipeThrough(new DecompressionStream(format)).getReader();
  const chunks = [];
  let size = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    size += value.length;
    if (size > maxBytes) {
      await reader.cancel();
      const err = new BlobError(`the dump is larger than ${maxBytes / 1024 / 1024} MB when unpacked; please use the issue form`);
      err.tooLarge = true;
      throw err;
    }
    chunks.push(value);
  }
  return new TextDecoder("utf-8", { fatal: true }).decode(await new Blob(chunks).arrayBuffer());
}
