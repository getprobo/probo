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

import React, { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";

// 2. ProboDocuments — the headless JS client. Configured with your publishable
//    key (safe to embed in JS) and the per-user identity token from your backend.
import { ProboDocuments } from "@probo/sign";
import type { AcceptanceResult, AcceptanceStatusInfo, DocumentContent } from "@probo/sign";

// ---------------------------------------------------------------------------
// Configuration
// ---------------------------------------------------------------------------

// TODO: replace with your publishable key (pk_live_... or pk_test_...) from
//       the Probo console (Document → Signing config → Publishable key).
//       The publishable key is used as the signing config ID in SDK calls.
const SIGNING_CONFIG_ID = "pk_test_replace_with_your_publishable_key";

// ---------------------------------------------------------------------------
// Step 1 — Account details
// ---------------------------------------------------------------------------

interface AccountDetailsProps {
  onContinue: (sub: string, email: string, name: string) => void;
}

function AccountDetails({ onContinue }: AccountDetailsProps) {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    // Derive a stable external user ID from the email. In your product this
    // would be the user's existing database ID (UUID, integer, etc.).
    const sub = `demo-${email.toLowerCase().replace(/[^a-z0-9]/g, "-")}`;
    onContinue(sub, email, name);
    void password; // consumed by real signup; not used in demo
  }

  return (
    <>
      <h1>Create account</h1>
      <p className="subtitle">Join Acme — takes less than a minute.</p>
      <form onSubmit={handleSubmit}>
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
        <button type="submit" className="btn btn-primary">
          Continue to terms →
        </button>
      </form>
    </>
  );
}

// ---------------------------------------------------------------------------
// Step 2 — Terms acceptance
//
// Core integration steps:
//   1. POST /token  — your backend mints an identity JWT for the logged-in user
//   2. ProboDocuments  — create client with publishableKey + identityToken
//   3. loadDocument()  — fetch current consent text, HTML, PDF URL
//   4. Render consent checkbox using doc.consentText
//   5. accept()  — record acceptance when user checks the box
// ---------------------------------------------------------------------------

interface TermsAcceptanceProps {
  sub: string;
  email: string;
  name: string;
  onAccepted: (acceptance: AcceptanceResult, identityToken: string) => void;
}

type LoadState =
  | { phase: "loading" }
  | { phase: "ready"; doc: DocumentContent; identityToken: string; probo: ProboDocuments }
  | { phase: "submitting" }
  | { phase: "error"; message: string };

function TermsAcceptance({ sub, email, name, onAccepted }: TermsAcceptanceProps) {
  const [state, setState] = useState<LoadState>({ phase: "loading" });
  const [checked, setChecked] = useState(false);
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    return () => { mountedRef.current = false; };
  }, []);

  useEffect(() => {
    setState({ phase: "loading" });
    setChecked(false);

    async function load() {
      try {
        // 1. Mint an identity JWT from your backend.
        //    Your server verifies the user is authenticated before returning it.
        const tokenRes = await fetch("/token", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ sub, email, name }),
        });
        if (!tokenRes.ok) throw new Error("Failed to fetch identity token");
        const { token } = (await tokenRes.json()) as { token: string };

        // 2. Create the ProboDocuments client with the publishable key and
        //    the identity JWT. The JWT embeds sub/email so accept() can send
        //    them to the data plane without exposing the secret key to the browser.
        const probo = new ProboDocuments({
          publishableKey: SIGNING_CONFIG_ID,
          identityToken: token,
          // baseUrl defaults to window.location.origin; the demo proxy forwards
          // /api/sign/v1/* to the Probo backend configured via PROBO_API_URL.
        });

        // 3. Load the current document version.
        //    Returns: consentText, contentHtml, pdfUrl, documentVersionId, etc.
        //    The SDK caches this so accept() can retrieve it without re-fetching.
        const doc = await probo.loadDocument(SIGNING_CONFIG_ID);

        if (mountedRef.current) {
          setState({ phase: "ready", doc, identityToken: token, probo });
        }
      } catch (err) {
        if (mountedRef.current) {
          setState({ phase: "error", message: err instanceof Error ? err.message : String(err) });
        }
      }
    }

    void load();
  }, [sub, email, name]);

  async function handleChange(e: React.ChangeEvent<HTMLInputElement>) {
    if (!e.target.checked) { setChecked(false); return; }
    if (state.phase !== "ready") return;

    const { doc, identityToken, probo } = state;
    setChecked(true);
    setState({ phase: "submitting" });

    try {
      // 5. Record acceptance.
      //    The SDK sends: consent_text (from doc cache), document_version_id,
      //    user_agent (from navigator), and identity_jwt (from ProboDocuments).
      //    The proxy layer injects X-Forwarded-For → data plane records the IP.
      const [acceptance] = await probo.accept([SIGNING_CONFIG_ID]);

      void doc; // doc already captured by probo's cache
      onAccepted(acceptance, identityToken);
    } catch (err) {
      setChecked(false);
      setState({ phase: "error", message: err instanceof Error ? err.message : String(err) });
    }
  }

  if (state.phase === "loading" || state.phase === "submitting") {
    return (
      <>
        <h1>Terms of service</h1>
        <p className="subtitle">
          {state.phase === "loading" ? "Loading document…" : "Recording acceptance…"}
        </p>
        <div
          className="terms-box"
          style={{ display: "flex", justifyContent: "center", alignItems: "center", padding: 40 }}
        >
          <div
            className="spinner"
            style={{
              borderColor: "rgba(37,99,235,.2)",
              borderTopColor: "#2563eb",
              width: 24,
              height: 24,
            }}
          />
        </div>
      </>
    );
  }

  if (state.phase === "error") {
    return (
      <>
        <h1>Terms of service</h1>
        <p className="error-msg">{state.message}</p>
        <button
          className="btn btn-primary"
          onClick={() => { setState({ phase: "loading" }); }}
        >
          Retry
        </button>
      </>
    );
  }

  const { doc } = state;
  const docTitle =
    doc.kind === "TERMS_OF_SERVICE"
      ? "Terms of Service"
      : doc.kind === "ACCEPTABLE_USE_POLICY"
        ? "Acceptable Use Policy"
        : "Agreement";

  return (
    <>
      <h1>Terms of service</h1>
      <p className="subtitle">Please review and accept our terms to continue.</p>

      <div className="terms-box">
        <p className="terms-title">
          {docTitle}{" "}
          <span style={{ fontWeight: 400, color: "#64748b" }}>
            v{doc.major}.{doc.minor}
          </span>
        </p>

        {doc.contentHtml && (
          <div
            style={{
              fontSize: 13,
              color: "#555",
              maxHeight: 140,
              overflowY: "auto",
              marginBottom: 14,
              paddingRight: 4,
            }}
            dangerouslySetInnerHTML={{ __html: doc.contentHtml }}
          />
        )}

        {/* 4. Consent checkbox — use doc.consentText so the label exactly matches
               what the data plane will verify on the server. Never hard-code this string. */}
        <label className="consent-checkbox">
          <input
            type="checkbox"
            checked={checked}
            onChange={(e) => { void handleChange(e); }}
          />
          <span className="consent-label">
            {doc.consentText}
            {doc.pdfUrl && (
              <>
                {" "}
                <a href={doc.pdfUrl} target="_blank" rel="noopener noreferrer">
                  View PDF
                </a>
              </>
            )}
          </span>
        </label>
      </div>

      <p className="api-note">SDK · loadDocument("{SIGNING_CONFIG_ID.slice(0, 20)}…")</p>
    </>
  );
}

// ---------------------------------------------------------------------------
// Step 3 — Acceptance confirmation + status check
//
// 6. After accept() returns, call probo.status() to verify the acceptance is
//    recorded. Gate downstream actions (account creation, feature access) on
//    status === "ACCEPTED".
// ---------------------------------------------------------------------------

interface AcceptanceConfirmedProps {
  identityToken: string;
  acceptance: AcceptanceResult;
  onCreateAccount: () => void;
}

type StatusState =
  | { phase: "checking" }
  | { phase: "done"; info: AcceptanceStatusInfo }
  | { phase: "error" };

function AcceptanceConfirmed({ identityToken, acceptance, onCreateAccount }: AcceptanceConfirmedProps) {
  const [statusState, setStatusState] = useState<StatusState>({ phase: "checking" });

  useEffect(() => {
    // 6. Status check — confirm the acceptance is recorded before proceeding.
    //    In production: gate account creation / feature access on this check.
    const probo = new ProboDocuments({
      publishableKey: SIGNING_CONFIG_ID,
      identityToken,
    });

    probo
      .status([SIGNING_CONFIG_ID])
      .then((statuses) => {
        const info = statuses[SIGNING_CONFIG_ID];
        setStatusState({ phase: "done", info });
      })
      .catch(() => setStatusState({ phase: "error" }));
  }, [identityToken]);

  const isAccepted =
    statusState.phase === "done" && statusState.info.status === "ACCEPTED";

  return (
    <>
      <h1>Terms accepted</h1>
      <p className="subtitle">Your acceptance has been recorded by Probo.</p>

      <div className="terms-box">
        <p className="terms-title">Acceptance details</p>
        <table style={{ fontSize: 13, borderCollapse: "collapse", width: "100%" }}>
          <tbody>
            <tr>
              <td style={{ color: "#64748b", paddingRight: 12, paddingBottom: 6, verticalAlign: "top" }}>ID</td>
              <td style={{ fontFamily: "monospace", fontSize: 11, wordBreak: "break-all" }}>
                {acceptance.acceptanceId}
              </td>
            </tr>
            <tr>
              <td style={{ color: "#64748b", paddingRight: 12, paddingBottom: 6, verticalAlign: "top" }}>Version</td>
              <td style={{ fontFamily: "monospace", fontSize: 11, wordBreak: "break-all" }}>
                {acceptance.documentVersionId}
              </td>
            </tr>
            <tr>
              <td style={{ color: "#64748b", paddingRight: 12, paddingBottom: 6 }}>Accepted</td>
              <td>{new Date(acceptance.acceptedAt).toLocaleString()}</td>
            </tr>
            <tr>
              <td style={{ color: "#64748b", paddingRight: 12 }}>Mode</td>
              <td>{acceptance.mode}</td>
            </tr>
          </tbody>
        </table>

        <div style={{ marginTop: 14 }}>
          {statusState.phase === "checking" && (
            <span className="status-badge" style={{ background: "#f1f5f9", color: "#64748b" }}>
              Verifying…
            </span>
          )}
          {statusState.phase === "done" && (
            <span
              className={`status-badge ${statusState.info.status === "ACCEPTED" ? "status-accepted" : "status-required"}`}
            >
              {statusState.info.status === "ACCEPTED" ? "✓ " : ""}
              {statusState.info.status}
            </span>
          )}
          {statusState.phase === "error" && (
            <span className="status-badge status-error">Status check failed</span>
          )}
        </div>
        <p className="api-note">SDK · probo.status(["{SIGNING_CONFIG_ID.slice(0, 20)}…"])</p>
      </div>

      <button
        className="btn btn-primary"
        disabled={!isAccepted}
        onClick={onCreateAccount}
      >
        {isAccepted ? "Create account →" : "Verifying acceptance…"}
      </button>
    </>
  );
}

// ---------------------------------------------------------------------------
// Step 4 — Welcome screen
// ---------------------------------------------------------------------------

function WelcomeScreen({ name }: { name: string }) {
  return (
    <div className="success-screen">
      <div className="success-icon">🎉</div>
      <h2>Welcome, {name || "there"}!</h2>
      <p>Your account has been created and your acceptance is on record.</p>
      <p style={{ marginTop: 20, fontSize: 12, color: "#94a3b8" }}>
        Sealed and timestamped by Probo · {new Date().toLocaleDateString()}
      </p>
    </div>
  );
}

// ---------------------------------------------------------------------------
// Root — four-step signup flow
// ---------------------------------------------------------------------------

type AppStep =
  | { name: "details" }
  | { name: "terms"; sub: string; email: string; fullName: string }
  | {
      name: "confirmed";
      fullName: string;
      identityToken: string;
      acceptance: AcceptanceResult;
    }
  | { name: "done"; fullName: string };

function App() {
  const [step, setStep] = useState<AppStep>({ name: "details" });

  return (
    <div className="card">
      <p className="logo">Acme</p>

      {step.name === "details" && (
        <AccountDetails
          onContinue={(sub, email, name) =>
            setStep({ name: "terms", sub, email, fullName: name })
          }
        />
      )}

      {step.name === "terms" && (
        <TermsAcceptance
          sub={step.sub}
          email={step.email}
          name={step.fullName}
          onAccepted={(acceptance, identityToken) =>
            setStep({
              name: "confirmed",
              fullName: step.fullName,
              identityToken,
              acceptance,
            })
          }
        />
      )}

      {step.name === "confirmed" && (
        <AcceptanceConfirmed
          identityToken={step.identityToken}
          acceptance={step.acceptance}
          onCreateAccount={() =>
            setStep({ name: "done", fullName: step.fullName })
          }
        />
      )}

      {step.name === "done" && <WelcomeScreen name={step.fullName} />}
    </div>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
