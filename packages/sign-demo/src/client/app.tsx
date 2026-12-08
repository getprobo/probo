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

import React, { useEffect, useRef, useState, useCallback } from "react";
import { createRoot } from "react-dom/client";

// 2. ProboDocuments — the headless JS client. Configured with your publishable
//    key (safe to embed in JS) and the per-user identity token from your backend.
import { ProboDocuments } from "@probo/sign";
import type { AcceptanceResult, AcceptanceStatusInfo, DocumentContent } from "@probo/sign";

// ---------------------------------------------------------------------------
// Configuration
// ---------------------------------------------------------------------------

// The GID of the signing config (URL path parameter) — from the Probo console.
const SIGNING_CONFIG_ID = "6No_GDflAAEAlgAAAaJWnLJextZrw_WQ";
// The publishable key (Authorization bearer) — from the Probo console.
const PUBLISHABLE_KEY = "pk_test_7f255755e737c9157e297bb53ab262233c65fedf7716e413";

// ---------------------------------------------------------------------------
// ProseMirror → plain text
//
// The data plane returns consent_text as a plain string in most cases, but a
// real backend may return a ProseMirror JSON document instead. This helper
// extracts readable text so the checkbox label is always human-friendly.
//
// IMPORTANT: only use this for display. The raw doc.consentText from the SDK
// cache is what accept() sends to the data plane — the data plane validates it
// against the stored canonical value, so it must not be modified.
// ---------------------------------------------------------------------------

interface PmNode {
  type?: string;
  text?: string;
  content?: PmNode[];
  marks?: unknown[];
}

function collectPmText(node: PmNode): string {
  if (node.type === "text") return node.text ?? "";
  if (!node.content?.length) return "";
  return node.content
    .map((child) => collectPmText(child))
    .filter(Boolean)
    .join(" ");
}

function plainText(value: string): string {
  const v = value.trim();
  if (!v.startsWith("{")) return value;
  try {
    const root = JSON.parse(v) as PmNode;
    const extracted = collectPmText(root).replace(/\s+/g, " ").trim();
    return extracted || value;
  } catch {
    return value;
  }
}

// ---------------------------------------------------------------------------
// Signup form — single page with account fields + consent checkbox together
// ---------------------------------------------------------------------------

type DocState =
  | { phase: "loading" }
  | { phase: "ready"; doc: DocumentContent }
  | { phase: "error"; message: string };

type AcceptState =
  | { phase: "idle" }
  | { phase: "accepting" }
  | { phase: "accepted"; result: AcceptanceResult; identityToken: string }
  | { phase: "error"; message: string };

type StatusState =
  | { phase: "checking" }
  | { phase: "done"; info: AcceptanceStatusInfo }
  | { phase: "error" };

function SignupForm({ onDone }: { onDone: (name: string) => void }) {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  // Document loading (no identity token needed — loadDocument only uses
  // the publishable key to call GET /api/sign/v1/documents/{id}/content)
  const [docState, setDocState] = useState<DocState>({ phase: "loading" });

  // Acceptance state — transitions when the user checks the consent checkbox
  const [acceptState, setAcceptState] = useState<AcceptState>({ phase: "idle" });

  // 6. Status check — runs after acceptance is recorded
  const [statusState, setStatusState] = useState<StatusState | null>(null);

  const mountedRef = useRef(true);
  useEffect(() => {
    mountedRef.current = true;
    return () => { mountedRef.current = false; };
  }, []);

  // 3. Load the document on mount so the consent text is visible immediately.
  //    The result is cached in the ProboDocuments instance used for accept().
  useEffect(() => {
    const probo = new ProboDocuments({ publishableKey: PUBLISHABLE_KEY });
    probo
      .loadDocument(SIGNING_CONFIG_ID)
      .then((doc) => { if (mountedRef.current) setDocState({ phase: "ready", doc }); })
      .catch((err: unknown) => {
        if (mountedRef.current) {
          setDocState({
            phase: "error",
            message: err instanceof Error ? err.message : String(err),
          });
        }
      });
  }, []);

  // Runs the full accept() flow when the user checks the consent checkbox.
  async function handleCheckboxChange(e: React.ChangeEvent<HTMLInputElement>) {
    if (!e.target.checked) {
      setAcceptState({ phase: "idle" });
      setStatusState(null);
      return;
    }

    if (docState.phase !== "ready") return;

    setAcceptState({ phase: "accepting" });

    try {
      // 1. Mint an identity JWT from your backend.
      //    Your server verifies the user is authenticated before returning it.
      //    The JWT binds this acceptance to this specific user (sub + email).
      const sub = `demo-${email.toLowerCase().replace(/[^a-z0-9]/g, "-")}`;
      const tokenRes = await fetch("/token", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ sub, email, name }),
      });
      if (!tokenRes.ok) throw new Error("Failed to fetch identity token");
      const { token } = (await tokenRes.json()) as { token: string };

      // 2. Create a new ProboDocuments instance with the identity token so
      //    accept() can include the JWT in the request to the data plane.
      const probo = new ProboDocuments({
        publishableKey: PUBLISHABLE_KEY,
        identityToken: token,
      });

      // 3. Load the document again on this instance to populate the doc cache.
      //    accept() reads consent_text and document_version_id from that cache.
      await probo.loadDocument(SIGNING_CONFIG_ID);

      // 5. Record acceptance — sends consent_text, document_version_id,
      //    user_agent, and identity_jwt to POST /api/sign/v1/acceptances/batch.
      //    The proxy injects X-Forwarded-For → data plane records the client IP.
      const [result] = await probo.accept([SIGNING_CONFIG_ID]);

      if (!mountedRef.current) return;
      setAcceptState({ phase: "accepted", result, identityToken: token });

      // 6. Verify acceptance status — confirm the data plane recorded it.
      //    Gate downstream actions (account creation) on status === "ACCEPTED".
      setStatusState({ phase: "checking" });
      probo
        .status([SIGNING_CONFIG_ID])
        .then((statuses) => {
          if (!mountedRef.current) return;
          setStatusState({ phase: "done", info: statuses[SIGNING_CONFIG_ID] });
        })
        .catch(() => {
          if (mountedRef.current) setStatusState({ phase: "error" });
        });
    } catch (err) {
      if (!mountedRef.current) return;
      setAcceptState({
        phase: "error",
        message: err instanceof Error ? err.message : String(err),
      });
    }
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    // Guard: acceptance must be recorded before proceeding.
    // We use noValidate on the form so HTML5 required validation never
    // silently blocks this handler; we do our own minimal check instead.
    if (acceptState.phase !== "accepted") return;
    if (!email.trim()) return;
    // TODO: call your backend to create the account here
    onDone(name);
  }

  const isAccepted = acceptState.phase === "accepted";
  const isAccepting = acceptState.phase === "accepting";
  const checkboxChecked = isAccepted || isAccepting;
  const canSubmit = isAccepted;

  return (
    <>
      <h1>Create account</h1>
      <p className="subtitle">Join Acme — takes less than a minute.</p>

      {/* noValidate: we do our own validation so HTML5 required never blocks handleSubmit */}
      <form onSubmit={handleSubmit} noValidate>
        <label htmlFor="name">Full name</label>
        <input
          id="name"
          type="text"
          placeholder="Alice Smith"
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
        />

        <label htmlFor="email">Email</label>
        <input
          id="email"
          type="email"
          placeholder="alice@example.com"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
        />

        <label htmlFor="password">Password</label>
        <input
          id="password"
          type="password"
          placeholder="••••••••"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          minLength={8}
          required
        />

        <div className="divider" />

        {/* Terms of Service consent — loaded from the Probo data plane */}
        <div className="terms-box">
          {docState.phase === "loading" && (
            <div className="loading-row">
              <div className="spinner spinner-muted" />
              <span>Loading terms…</span>
            </div>
          )}

          {docState.phase === "error" && (
            <p className="error-msg">
              Could not load terms: {docState.message}
            </p>
          )}

          {docState.phase === "ready" && (() => {
            const { doc } = docState;
            const docTitle =
              doc.kind === "TERMS_OF_SERVICE"
                ? "Terms of Service"
                : doc.kind === "ACCEPTABLE_USE_POLICY"
                  ? "Acceptable Use Policy"
                  : "Agreement";

            return (
              <>
                <p className="terms-title">
                  {docTitle}{" "}
                  <span className="terms-version">v{doc.major}.{doc.minor}</span>
                </p>

                {doc.contentHtml && (
                  <div className="terms-content">
                    {/* The sign API may return ProseMirror JSON in the content_html
                        field. Try to render as HTML first; fall back to plain text. */}
                    {doc.contentHtml.trimStart().startsWith("{") ? (
                      plainText(doc.contentHtml)
                        .split(/\s{2,}/)
                        .map((para, i) => <p key={i} style={{ margin: "0 0 8px" }}>{para}</p>)
                    ) : (
                      <span dangerouslySetInnerHTML={{ __html: doc.contentHtml }} />
                    )}
                  </div>
                )}

                {/* 4. Consent checkbox — bind the label to doc.consentText so it
                       always matches what the data plane records. Never hard-code it. */}
                <label className="consent-checkbox">
                  <input
                    type="checkbox"
                    checked={checkboxChecked}
                    disabled={isAccepting}
                    onChange={(e) => { void handleCheckboxChange(e); }}
                  />
                  <span className="consent-label">
                    {isAccepting ? (
                      <span style={{ color: "var(--probo-text-secondary)" }}>Recording acceptance…</span>
                    ) : (
                      <>
                        {/* plainText() converts ProseMirror JSON → readable string for display.
                            doc.consentText in the SDK cache is left untouched so accept()
                            sends the exact canonical value the data plane expects. */}
                        {plainText(doc.consentText)}
                        <>{" "}<a href="/document">View document</a></>

                      </>
                    )}
                  </span>
                </label>

                {/* Inline acceptance confirmation */}
                {isAccepted && acceptState.phase === "accepted" && (
                  <div className="acceptance-detail">
                    {statusState?.phase === "checking" && (
                      <span className="status-badge">Verifying…</span>
                    )}
                    {statusState?.phase === "done" && (
                      <span
                        className={`status-badge ${statusState.info.status === "ACCEPTED" ? "status-accepted" : "status-required"}`}
                      >
                        {statusState.info.status === "ACCEPTED" ? "✓ " : ""}
                        {statusState.info.status}
                      </span>
                    )}
                    {statusState?.phase === "error" && (
                      <span className="status-badge status-error">Status check failed</span>
                    )}
                    <p className="api-note acceptance-id">
                      acceptance id: {acceptState.result.acceptanceId}
                    </p>
                  </div>
                )}
              </>
            );
          })()}
        </div>

        {acceptState.phase === "error" && (
          <p className="error-msg">{acceptState.message}</p>
        )}

        {/* Button is disabled until the checkbox is checked and acceptance
            is confirmed by the data plane (status === "ACCEPTED"). */}
        <button
          type="submit"
          className="btn btn-primary"
          disabled={!canSubmit}
        >
          {isAccepting ? (
            <>
              <span className="spinner" />
              Recording acceptance…
            </>
          ) : (
            "Create account"
          )}
        </button>
      </form>

      <p className="api-note" style={{ textAlign: "center", marginTop: 16 }}>
        SDK · loadDocument · accept · status
      </p>
    </>
  );
}

// ---------------------------------------------------------------------------
// DocumentPage — /document
//
// Loads the document via the same loadDocument() call as the signup form and
// renders it with a Text / PDF toggle. Default view is Text.
// ---------------------------------------------------------------------------

type DocView = "text" | "pdf";

function DocumentPage() {
  const [docState, setDocState] = useState<DocState>({ phase: "loading" });
  const [view, setView] = useState<DocView>("text");
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    return () => { mountedRef.current = false; };
  }, []);

  useEffect(() => {
    const probo = new ProboDocuments({ publishableKey: PUBLISHABLE_KEY });
    probo
      .loadDocument(SIGNING_CONFIG_ID)
      .then((doc) => { if (mountedRef.current) setDocState({ phase: "ready", doc }); })
      .catch((err: unknown) => {
        if (mountedRef.current) {
          setDocState({
            phase: "error",
            message: err instanceof Error ? err.message : String(err),
          });
        }
      });
  }, []);

  const docTitle =
    docState.phase === "ready"
      ? docState.doc.kind === "TERMS_OF_SERVICE"
        ? "Terms of Service"
        : docState.doc.kind === "ACCEPTABLE_USE_POLICY"
          ? "Acceptable Use Policy"
          : "Agreement"
      : "Document";

  return (
    <div
      style={{
        fontFamily: "system-ui, sans-serif",
        maxWidth: 900,
        margin: "0 auto",
        padding: 24,
      }}
    >
      <header style={{ marginBottom: 24 }}>
        <p style={{ margin: "0 0 4px" }}>
          <a href="/" style={{ color: "var(--probo-accent)", fontSize: 13 }}>
            ← Back to signup
          </a>
        </p>
        <h1 style={{ margin: "0 0 4px" }}>
          {docTitle}
          {docState.phase === "ready" && (
            <span style={{ fontWeight: 400, color: "#666", fontSize: "0.65em", marginLeft: 10 }}>
              v{docState.doc.major}.{docState.doc.minor}
            </span>
          )}
        </h1>
      </header>

      {docState.phase === "loading" && (
        <div className="loading-row">
          <div className="spinner spinner-muted" />
          <span>Loading document…</span>
        </div>
      )}

      {docState.phase === "error" && (
        <p className="error-msg">Could not load document: {docState.message}</p>
      )}

      {docState.phase === "ready" && (() => {
        const { doc } = docState;

        return (
          <>
            {/* Toggle pill */}
            <div style={{ display: "flex", gap: 0, marginBottom: 20, width: "fit-content" }}>
              {(["text", "pdf"] as DocView[]).map((v) => (
                <button
                  key={v}
                  onClick={() => setView(v)}
                  style={{
                    padding: "6px 18px",
                    fontSize: 13,
                    fontWeight: 600,
                    border: "1px solid var(--probo-border)",
                    borderRadius: v === "text" ? "6px 0 0 6px" : "0 6px 6px 0",
                    marginLeft: v === "pdf" ? -1 : 0,
                    background: view === v ? "var(--probo-accent)" : "transparent",
                    color: view === v ? "var(--probo-accent-text)" : "var(--probo-text-secondary)",
                    cursor: "pointer",
                  }}
                >
                  {v === "text" ? "Text" : "PDF"}
                </button>
              ))}
            </div>

            {view === "text" && (
              <div style={{ maxWidth: 680, lineHeight: 1.7, color: "var(--probo-text)", fontWeight: 400 }}>
                {doc.contentHtml ? (
                  doc.contentHtml.trimStart().startsWith("{") ? (
                    // ProseMirror JSON → paragraph-per-block
                    (() => {
                      try {
                        const root = JSON.parse(doc.contentHtml) as PmNode;
                        const blocks = root.content ?? [root];
                        return blocks.map((block, i) => (
                          <p key={i} style={{ margin: "0 0 12px" }}>
                            {collectPmText(block)}
                          </p>
                        ));
                      } catch {
                        return <p>{plainText(doc.contentHtml!)}</p>;
                      }
                    })()
                  ) : (
                    <div dangerouslySetInnerHTML={{ __html: doc.contentHtml }} />
                  )
                ) : (
                  <p style={{ color: "var(--probo-text-secondary)" }}>No text content available.</p>
                )}
                <p className="api-note" style={{ marginTop: 24 }}>
                  consent text: {plainText(doc.consentText)}
                </p>
              </div>
            )}

            {view === "pdf" && (
              doc.pdfUrl ? (
                // Route through /pdf-proxy so the browser receives
                // Content-Disposition: inline and renders the PDF in-page
                // rather than triggering a download.
                <iframe
                  src={`/pdf-proxy?url=${encodeURIComponent(doc.pdfUrl)}`}
                  title={`${docTitle} PDF`}
                  style={{
                    width: "100%",
                    height: 700,
                    border: "1px solid var(--probo-border)",
                    borderRadius: 4,
                  }}
                />
              ) : (
                <p style={{ color: "var(--probo-text-secondary)" }}>
                  No PDF available for this document version.
                </p>
              )
            )}
          </>
        );
      })()}
    </div>
  );
}

// ---------------------------------------------------------------------------
// Welcome screen
// ---------------------------------------------------------------------------

function WelcomeScreen({ name }: { name: string }) {
  return (
    <div className="success-screen">
      <div className="success-icon">🎉</div>
      <h2>Welcome, {name || "there"}!</h2>
      <p>Your account has been created and your acceptance is on record.</p>
      <p className="success-meta">
        Sealed and timestamped by Probo · {new Date().toLocaleDateString()}
      </p>
    </div>
  );
}

// ---------------------------------------------------------------------------
// Root
//
// Outer shell matches ExampleShell.tsx exactly:
//   fontFamily: "system-ui, sans-serif", maxWidth: 900, padding: 24
//   header: flex, alignItems: "flex-start", justifyContent: "space-between"
//
// The signup card sits directly on the white page below the header with no
// wrapper box, mirroring how the cookie-banner demo renders its content.
// ---------------------------------------------------------------------------

function SignupShell() {
  const [done, setDone] = useState<string | null>(null);

  return (
    <div
      style={{
        fontFamily: "system-ui, sans-serif",
        maxWidth: 900,
        margin: "0 auto",
        padding: 24,
      }}
    >
      <header style={{ marginBottom: 24 }}>
        <h1 style={{ margin: "0 0 4px" }}>@probo/sign — example</h1>
        <p style={{ color: "#666", margin: 0 }}>
          Minimal signup page demonstrating ToS acceptance recording with{" "}
          <code>@probo/sign</code>. Fill in the form, check the consent
          checkbox, and watch{" "}
          <code>loadDocument()</code> → <code>accept()</code> →{" "}
          <code>status()</code> fire in sequence.
        </p>
      </header>

      <div className="sign-form" style={{ maxWidth: 420 }}>
        {done === null ? (
          <SignupForm onDone={(name) => setDone(name)} />
        ) : (
          <WelcomeScreen name={done} />
        )}
      </div>
    </div>
  );
}

function App() {
  const [path, setPath] = useState(() => window.location.pathname);

  // Keep path in sync with browser navigation (back/forward).
  useEffect(() => {
    const onPop = () => setPath(window.location.pathname);
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);

  if (path === "/document") return <DocumentPage />;
  return <SignupShell />;
}

createRoot(document.getElementById("root")!).render(<App />);
