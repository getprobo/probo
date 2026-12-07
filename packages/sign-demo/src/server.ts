// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import express, { type Request, type Response } from "express";
import { build } from "esbuild";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

// 1. signIdentity() — mint identity JWTs on the server so the browser cannot
//    forge acceptances on behalf of other users.
import { signIdentity } from "@probo/sign/node";

const __dirname = dirname(fileURLToPath(import.meta.url));
const SIGN_SRC = join(__dirname, "../../sign/src");

// ---------------------------------------------------------------------------
// Configuration — set these in your environment
// ---------------------------------------------------------------------------

// TODO: replace with your organization secret key from the Probo console
//       (Settings → Signing secrets → Rotate secret key — shown once)
const PROBO_SECRET_KEY = process.env.PROBO_SECRET_KEY ?? "sk_test_replace_with_your_secret_key";

// TODO: replace with the URL of the Probo backend you are testing against
const PROBO_API_URL = process.env.PROBO_API_URL ?? "https://app.probo.com";

const PORT = parseInt(process.env.PORT ?? "3000", 10);

// ---------------------------------------------------------------------------
// Bundle the React client at startup
// ---------------------------------------------------------------------------

const { outputFiles } = await build({
  entryPoints: [join(__dirname, "client/app.tsx")],
  bundle: true,
  write: false,
  format: "iife",
  jsx: "automatic",
  jsxImportSource: "react",
  // Resolve @probo/sign from source so the demo works without a prior build step
  alias: {
    "@probo/sign/react": join(SIGN_SRC, "react/index.tsx"),
    "@probo/sign": join(SIGN_SRC, "index.ts"),
  },
  target: ["chrome90"],
  define: {
    "process.env.NODE_ENV": JSON.stringify("development"),
    // Injected by the sign package's build.mjs; replicate it here for the demo
    "__SDK_VERSION__": JSON.stringify("0.1.0-demo"),
  },
});

const clientBundle = outputFiles[0].text;
const indexHtml = readFileSync(join(__dirname, "client/index.html"), "utf8");

// ---------------------------------------------------------------------------
// Express app
// ---------------------------------------------------------------------------

const app = express();
app.use(express.json());

// Serve the bundled React client
app.get("/app.js", (_req: Request, res: Response) => {
  res.type("application/javascript").send(clientBundle);
});

// Serve the HTML shell
app.get("/", (_req: Request, res: Response) => {
  res.type("text/html").send(indexHtml);
});

// ---------------------------------------------------------------------------
// POST /token
//
// Your backend mints a short-lived identity JWT and passes it to the browser.
// The JWT asserts who the logged-in user is so the data plane can verify that
// the browser is acting on behalf of a real, known user — not a forged request.
//
// In your product this endpoint would be behind an auth check that confirms
// the request comes from a legitimately logged-in session.
// ---------------------------------------------------------------------------
app.post("/token", (req: Request, res: Response) => {
  const { sub, email, name } = req.body as {
    sub?: string;
    email?: string;
    name?: string;
  };

  if (!sub || !email) {
    res.status(400).json({ error: "sub and email are required" });
    return;
  }

  // TODO: verify the caller is actually logged in before minting the JWT
  const token = signIdentity(PROBO_SECRET_KEY, {
    sub,
    email,
    name,
    expiresIn: "10m",
  });

  res.json({ token });
});

// ---------------------------------------------------------------------------
// Proxy /api/sign/v1/* → Probo backend
//
// All data-plane requests (loadDocument, status checks, batch acceptances) flow
// through this proxy so the browser never holds a secret key.
//
// Key responsibilities of the proxy layer:
//   • Forward the Authorization header (publishable key from the browser)
//   • Inject X-Forwarded-For so the data plane can record the real client IP;
//     the browser SDK does not send ip_address in the request body — the
//     backend derives it from this header.
//   • Never let sk_live_... / sk_test_... keys reach the browser.
// ---------------------------------------------------------------------------
app.all("/api/sign/v1/*", async (req: Request, res: Response) => {
  const qs = req.url.slice(req.path.length);
  const targetUrl = `${PROBO_API_URL}${req.path}${qs}`;

  const headers: Record<string, string> = {};
  for (const [k, v] of Object.entries(req.headers)) {
    if (typeof v === "string") headers[k] = v;
  }
  // Replace the host header so the upstream sees its own domain
  headers["host"] = new URL(PROBO_API_URL).host;
  // Record the real client IP for the acceptance audit trail
  const clientIp =
    (typeof req.headers["x-forwarded-for"] === "string"
      ? req.headers["x-forwarded-for"].split(",")[0].trim()
      : null) ??
    req.socket.remoteAddress ??
    "127.0.0.1";
  headers["x-forwarded-for"] = clientIp;

  const hasBody = req.method !== "GET" && req.method !== "HEAD";
  const upstream = await fetch(targetUrl, {
    method: req.method,
    headers,
    body: hasBody ? JSON.stringify(req.body) : undefined,
  });

  res.status(upstream.status);
  const ct = upstream.headers.get("content-type");
  if (ct) res.setHeader("content-type", ct);

  const text = await upstream.text();
  res.send(text);
});

// ---------------------------------------------------------------------------
// Start
// ---------------------------------------------------------------------------

app.listen(PORT, () => {
  console.log(`\n  Probo sign demo  →  http://localhost:${PORT}\n`);
  console.log(`  PROBO_API_URL : ${PROBO_API_URL}`);
  console.log(
    `  Secret key    : ${PROBO_SECRET_KEY.startsWith("sk_test_replace") ? "⚠️  placeholder — set PROBO_SECRET_KEY" : "✓ configured"}\n`,
  );
});
