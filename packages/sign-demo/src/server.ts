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

// ---------------------------------------------------------------------------
// Mock API (MOCK_API=true)
//
// When MOCK_API=true the server intercepts /api/sign/v1/* and returns
// realistic fixture JSON so the full UI flow is demonstrable without a
// real Probo backend. Remove this block (or set MOCK_API=false) in production.
// ---------------------------------------------------------------------------
if (process.env.MOCK_API === "true") {
  // In-memory set of subjects who have accepted (resets on server restart)
  const accepted = new Set<string>();

  // GET /api/sign/v1/documents/:signingConfigId/content
  app.get("/api/sign/v1/documents/:signingConfigId/content", (_req: Request, res: Response) => {
    res.json({
      document_version_id: "ver_01jk3mock4n5p6q7r8s9",
      major: 1,
      minor: 0,
      content_html:
        "<p>Welcome to Acme. By using our services you agree to the following terms.</p>" +
        "<p>You may use the platform for lawful purposes only. We reserve the right " +
        "to suspend accounts that violate these terms. See the full PDF for details.</p>",
      content_sha256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      pdf_url: "https://example.com/mock-tos-v1.0.pdf",
      consent_text:
        "I agree to the Acme Terms of Service (v1.0) and confirm I am at least 18 years old.",
      kind: "TERMS_OF_SERVICE",
    });
  });

  // POST /api/sign/v1/acceptances/batch
  app.post("/api/sign/v1/acceptances/batch", (req: Request, res: Response) => {
    const body = req.body as {
      external_user_id?: string;
      acceptances?: Array<{ signing_config_id: string; document_version_id: string }>;
    };
    const sub = body.external_user_id ?? "demo-user";
    accepted.add(sub);

    res.status(201).json({
      acceptances: (body.acceptances ?? []).map((a) => ({
        acceptance_id: `acc_mock_${Date.now()}`,
        subject_id: `sub_${sub.replace(/[^a-z0-9]/g, "")}`,
        signing_config_id: a.signing_config_id,
        document_version_id: a.document_version_id,
        accepted_at: new Date().toISOString(),
        mode: "TEST",
        status: "pending_seal",
      })),
    });
  });

  // POST /api/sign/v1/subjects/:externalUserId/status  (batch status)
  app.post("/api/sign/v1/subjects/:externalUserId/status", (req: Request, res: Response) => {
    const sub = Array.isArray(req.params["externalUserId"])
      ? (req.params["externalUserId"][0] ?? "")
      : (req.params["externalUserId"] ?? "");
    const body = req.body as { signing_config_ids?: string[] };
    const hasAccepted = accepted.has(sub);
    const result: Record<string, unknown> = {};

    for (const id of body.signing_config_ids ?? []) {
      result[id] = {
        external_user_id: sub,
        status: hasAccepted ? "ACCEPTED" : "REQUIRED",
        current_version_id: "ver_01jk3mock4n5p6q7r8s9",
        current_version_major: 1,
        current_version_minor: 0,
        ...(hasAccepted && {
          subject_id: `sub_${sub.replace(/[^a-z0-9]/g, "")}`,
          accepted_version_id: "ver_01jk3mock4n5p6q7r8s9",
          accepted_at: new Date().toISOString(),
        }),
      };
    }
    res.json(result);
  });

  console.log("  ⚠️  MOCK_API=true — using fixture responses (no real Probo backend)\n");
}

// ---------------------------------------------------------------------------
// GET /pdf-proxy?url=<presigned-url>
//
// The sign API returns PDF presigned URLs with Content-Disposition: attachment,
// which makes browsers download the file instead of rendering it inline. This
// proxy fetches the PDF and re-serves it with Content-Disposition: inline so
// the document viewer <iframe> can display it without triggering a download.
// ---------------------------------------------------------------------------
app.get("/pdf-proxy", async (req: Request, res: Response) => {
  const pdfUrl = req.query["url"] as string | undefined;
  if (!pdfUrl) {
    res.status(400).send("url query param required");
    return;
  }
  // Safety: only proxy URLs that point at our configured PROBO_API_URL origin
  // (or the SeaweedFS host in dev). Never proxy arbitrary URLs.
  const apiHost = new URL(PROBO_API_URL).hostname;
  let targetHost: string;
  try {
    targetHost = new URL(pdfUrl).hostname;
  } catch {
    res.status(400).send("invalid url");
    return;
  }
  // Allow same host as backend, or localhost/127.0.0.1 in dev.
  const allowedHosts = new Set([apiHost, "localhost", "127.0.0.1"]);
  if (!allowedHosts.has(targetHost)) {
    res.status(403).send("forbidden proxy target");
    return;
  }
  const upstream = await fetch(pdfUrl);
  if (!upstream.ok) {
    res.status(upstream.status).send("upstream error");
    return;
  }
  res.setHeader("Content-Type", "application/pdf");
  res.setHeader("Content-Disposition", "inline; filename=\"document.pdf\"");
  res.status(200);
  const buf = await upstream.arrayBuffer();
  res.send(Buffer.from(buf));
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
//   • Read-only endpoints (GET /content, POST /status): forward the
//     publishable key the browser sends (pk_live_... / pk_test_...).
//   • Write endpoints (POST /acceptances, /acceptances/batch,
//     /acceptances/{id}/revoke): substitute Authorization with the
//     secret key (PROBO_SECRET_KEY). The data plane only accepts sk_...
//     for acceptance recording; the browser must never hold a secret key.
//   • Inject X-Forwarded-For so the data plane can record the real client
//     IP; the browser SDK does not send ip_address in the request body.
// ---------------------------------------------------------------------------
app.all("/api/sign/v1/*", async (req: Request, res: Response) => {
  const qs = req.url.slice(req.path.length);
  const targetUrl = `${PROBO_API_URL}${req.path}${qs}`;

  const headers: Record<string, string> = {};
  for (const [k, v] of Object.entries(req.headers)) {
    // Skip content-length: we re-serialize req.body with JSON.stringify so the
    // byte count may differ from the original; let fetch recalculate it.
    if (k.toLowerCase() === "content-length") continue;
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

  // Acceptance write endpoints require the secret key, not the publishable
  // key the browser carries. Swap the Authorization header here so the
  // browser never needs to know the secret key.
  //
  // Matches: POST /api/sign/v1/documents/{id}/acceptances
  //          POST /api/sign/v1/acceptances/batch
  //          POST /api/sign/v1/acceptances/{id}/revoke
  if (req.method === "POST" && req.path.includes("/acceptances")) {
    headers["authorization"] = `Bearer ${PROBO_SECRET_KEY}`;
  }

  const hasBody = req.method !== "GET" && req.method !== "HEAD";
  // For batch acceptance writes, inject the client IP into the body so the
  // backend's ip_address field validation passes. The SDK does not send this
  // field — it expects the proxy to populate it from the client connection.
  let bodyToSend = req.body;
  if (hasBody && req.method === "POST" && req.path.includes("/acceptances")) {
    bodyToSend = { ...req.body, ip_address: clientIp };
  }
  const upstream = await fetch(targetUrl, {
    method: req.method,
    headers,
    body: hasBody ? JSON.stringify(bodyToSend) : undefined,
  });

  res.status(upstream.status);
  const ct = upstream.headers.get("content-type");
  if (ct) res.setHeader("content-type", ct);

  const text = await upstream.text();
  res.send(text);
});

// ---------------------------------------------------------------------------
// Catch-all — serve the React shell for every non-API, non-asset path so
// client-side routes like /document work without a 404. Must come last so
// it doesn't shadow /pdf-proxy or /token.
// ---------------------------------------------------------------------------
app.get(/^\/(?!api\/|app\.js).*$/, (_req: Request, res: Response) => {
  res.type("text/html").send(indexHtml);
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
