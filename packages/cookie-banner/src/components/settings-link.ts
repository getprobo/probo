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

import { CCPA_OPT_OUT_ICON, CCPA_PRIVACY_CHOICES_LABEL } from "../html";
import { getGpcLabel } from "../i18n";
import type { ProboCookieBannerRoot } from "./cookie-banner-root";

const AUTO_ATTR = "data-probo-auto";

export class ProboSettingsLink extends HTMLElement {
  private root: ProboCookieBannerRoot | null = null;
  private attached = false;
  private pendingOpen = false;

  connectedCallback(): void {
    this.root = this.findRoot();

    if (this.root) {
      this.attach(this.root);
    } else {
      document.addEventListener("probo-ready", this.onProboReady, { once: true });
    }

    this.addEventListener("click", this.handleClick);
    this.addEventListener("keydown", this.handleKeydown);
  }

  disconnectedCallback(): void {
    this.removeEventListener("click", this.handleClick);
    this.removeEventListener("keydown", this.handleKeydown);
    document.removeEventListener("probo-ready", this.onProboReady);
    if (this.root) {
      this.root.removeEventListener("probo-ready", this.onRootReady);
      this.root.removeEventListener("probo-consent", this.onConsent);
    }
    this.root = null;
    this.attached = false;
    this.pendingOpen = false;
  }

  private attach(root: ProboCookieBannerRoot): void {
    this.root = root;

    if (!this.attached) {
      this.attached = true;
      root.addEventListener("probo-consent", this.onConsent);
    }

    try {
      this.applyContent(root);
      this.applyGpc(root.gpcApplied, root.bannerConfig.language);
    } catch {
      root.addEventListener("probo-ready", this.onRootReady, { once: true });
    }

    this.flushPendingOpen();
  }

  private onRootReady = (e: Event): void => {
    if (!this.root) return;
    const detail = (e as CustomEvent).detail as {
      gpcApplied?: boolean;
      config?: { language?: string };
    };
    this.applyContent(this.root);
    this.applyGpc(!!detail.gpcApplied, detail.config?.language ?? "en");
  };

  private applyContent(root: ProboCookieBannerRoot): void {
    this.style.display = "inline-flex";
    this.style.alignItems = "center";
    this.style.gap = "6px";
    this.style.cursor = "pointer";

    if (!this.hasAttribute("role")) {
      this.setAttribute("role", "button");
    }
    if (!this.hasAttribute("tabindex")) {
      this.tabIndex = 0;
    }

    // FTR: CCPA always uses the statutory Alternative Opt-out Link label + icon,
    // even when the integrator provided children (those are for other regs).
    if (root.layout?.settings_link === "ccpa_privacy_choices") {
      this.replaceChildren();
      this.setAttribute(AUTO_ATTR, "");

      const label = document.createElement("span");
      label.textContent = CCPA_PRIVACY_CHOICES_LABEL;
      this.styleInheritedText(label);
      this.append(label);

      const icon = document.createElement("span");
      icon.style.display = "inline-flex";
      icon.style.flexShrink = "0";
      icon.style.height = "1em";
      icon.style.width = "auto";
      icon.innerHTML = CCPA_OPT_OUT_ICON;
      const svg = icon.querySelector("svg");
      if (svg) {
        svg.style.height = "100%";
        svg.style.width = "auto";
        svg.removeAttribute("width");
        svg.removeAttribute("height");
      }
      this.append(icon);
      return;
    }

    if (this.hasConsumerChildren()) return;

    this.replaceChildren();
    this.setAttribute(AUTO_ATTR, "");

    const text =
      root.bannerConfig.texts?.aria_cookie_settings ?? "Cookie settings";
    const label = document.createElement("span");
    label.textContent = text;
    this.styleInheritedText(label);
    this.append(label);
    this.setAttribute("aria-label", text);
  }

  /** Auto-filled text inherits typography/color from the host. */
  private styleInheritedText(el: HTMLElement): void {
    el.style.color = "inherit";
    el.style.font = "inherit";
    el.style.lineHeight = "inherit";
  }

  private hasConsumerChildren(): boolean {
    if (this.hasAttribute(AUTO_ATTR)) return false;
    // FTR: Whitespace-only text nodes (e.g. from a pretty-printed empty element) do
    // not count as consumer content, so the documented empty-element usage
    // still gets the fallback label.
    return Array.from(this.childNodes).some(
      node =>
        node.nodeType === Node.ELEMENT_NODE ||
        (node.nodeType === Node.TEXT_NODE && (node.textContent?.trim().length ?? 0) > 0),
    );
  }

  private applyGpc(applied: boolean, language: string): void {
    this.querySelector("[data-probo-gpc]")?.remove();
    if (!applied) return;

    const badge = document.createElement("span");
    badge.setAttribute("data-probo-gpc", "");
    badge.textContent = getGpcLabel(language);
    badge.style.fontSize = "11px";
    badge.style.fontWeight = "600";
    badge.style.whiteSpace = "nowrap";
    this.append(badge);
  }

  private onConsent = (e: Event): void => {
    if (!this.root) return;
    const { action } = (e as CustomEvent).detail as { action?: string };
    if (action === "GPC") {
      this.applyGpc(true, this.root.bannerConfig.language);
    } else {
      this.applyGpc(false, this.root.bannerConfig.language);
    }
  };

  private findRoot(): ProboCookieBannerRoot | null {
    const direct = document.querySelector("probo-cookie-banner-root") as ProboCookieBannerRoot | null;
    if (direct) return direct;

    const themed = document.querySelector("probo-cookie-banner");
    if (themed?.shadowRoot) {
      return themed.shadowRoot.querySelector("probo-cookie-banner-root") as ProboCookieBannerRoot | null;
    }

    return null;
  }

  private onProboReady = (e: Event): void => {
    const root = (e as CustomEvent).target as ProboCookieBannerRoot | null;
    if (root?.tagName.toLowerCase() === "probo-cookie-banner-root") {
      this.attach(root);
      return;
    }

    const found = this.findRoot();
    if (found) {
      this.attach(found);
      return;
    }

    if (this.pendingOpen) {
      document.addEventListener("probo-ready", this.onProboReady, { once: true });
    }
  };

  private flushPendingOpen(): void {
    if (!this.pendingOpen || !this.root) {
      return;
    }
    this.pendingOpen = false;
    this.root.setState(this.root.reopenState);
  }

  private handleClick = (e: Event): void => {
    e.preventDefault();
    const root = this.findRoot() ?? this.root;
    if (root && root !== this.root) {
      this.attach(root);
    }
    // FTR: Header/footer links often connect before the banner root exists, and
    // the themed host defines this element mid-connectedCallback — before
    // it writes the root into its shadow tree. Re-resolve on click and
    // fall back to the document event the root already listens for. If
    // nobody is listening yet, keep the request and open when a root
    // attaches.
    if (root) {
      this.pendingOpen = false;
      root.setState(root.reopenState);
      return;
    }
    this.pendingOpen = true;
    document.addEventListener("probo-ready", this.onProboReady, { once: true });
    document.dispatchEvent(new CustomEvent("probo-open-preferences"));
  };

  private handleKeydown = (e: KeyboardEvent): void => {
    if (e.key !== "Enter" && e.key !== " ") return;
    e.preventDefault();
    this.handleClick(e);
  };
}
