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

import type { ComponentProps, FC } from "react";

import { Anthropic } from "./Anthropic";
import { Apollo } from "./Apollo";
import { Asana } from "./Asana";
import { Attio } from "./Attio";
import { Authentik } from "./Authentik";
import { AWS } from "./AWS";
import { Azure } from "./Azure";
import { BetterStack } from "./BetterStack";
import { Bitbucket } from "./Bitbucket";
import { Bitwarden } from "./Bitwarden";
import { Brevo } from "./Brevo";
import { Brex } from "./Brex";
import { CalCom } from "./CalCom";
import { Calendly } from "./Calendly";
import { Clerk } from "./Clerk";
import { ClickHouse } from "./ClickHouse";
import { ClickUp } from "./ClickUp";
import { Cloudflare } from "./Cloudflare";
import { Crisp } from "./Crisp";
import { Cursor } from "./Cursor";
import { Datadog } from "./Datadog";
import { Daytona } from "./Daytona";
import { Deepgram } from "./Deepgram";
import { DocuSign } from "./DocuSign";
import { Dotfile } from "./Dotfile";
import { ElasticCloud } from "./ElasticCloud";
import { ElevenLabs } from "./ElevenLabs";
import { Figma } from "./Figma";
import { Front } from "./Front";
import { GCP } from "./GCP";
import { GitHub } from "./GitHub";
import { GitLab } from "./GitLab";
import { Google } from "./Google";
import { GoogleAnalytics } from "./GoogleAnalytics";
import { Grafana } from "./Grafana";
import { Heroku } from "./Heroku";
import { HubSpot } from "./HubSpot";
import { IncidentIO } from "./IncidentIO";
import { Intercom } from "./Intercom";
import { Langfuse } from "./Langfuse";
import { Linear } from "./Linear";
import { Mercury } from "./Mercury";
import { Metabase } from "./Metabase";
import { Microsoft } from "./Microsoft";
import { Monday } from "./Monday";
import { MongoDB } from "./MongoDB";
import { Neon } from "./Neon";
import { Netlify } from "./Netlify";
import { NewRelic } from "./NewRelic";
import { Notion } from "./Notion";
import { Nuki } from "./Nuki";
import { Okta } from "./Okta";
import { OnePassword } from "./OnePassword";
import { OpenAI } from "./OpenAI";
import { OpenRouter } from "./OpenRouter";
import { OVHcloud } from "./OVHcloud";
import { PagerDuty } from "./PagerDuty";
import { Plain } from "./Plain";
import { PlanetScale } from "./PlanetScale";
import { PostHog } from "./PostHog";
import { Pylon } from "./Pylon";
import { Qovery } from "./Qovery";
import { Railway } from "./Railway";
import { Render } from "./Render";
import { Resend } from "./Resend";
import { Retool } from "./Retool";
import { Scaleway } from "./Scaleway";
import { Segment } from "./Segment";
import { SendGrid } from "./SendGrid";
import { Sentry } from "./Sentry";
import { SigNoz } from "./SigNoz";
import { Slack } from "./Slack";
import { Square } from "./Square";
import { Supabase } from "./Supabase";
import { Tailscale } from "./Tailscale";
import { Tally } from "./Tally";
import { Twingate } from "./Twingate";
import { UniFi } from "./UniFi";
import { UpCloud } from "./UpCloud";
import { Vercel } from "./Vercel";
import { Yousign } from "./Yousign";
import { Zendesk } from "./Zendesk";

const thirdParties: Record<string, FC<ComponentProps<"svg">>> = {
  AWS: AWS,
  AZURE: Azure,
  ANTHROPIC: Anthropic,
  APOLLO: Apollo,
  ASANA: Asana,
  ATTIO: Attio,
  AUTHENTIK: Authentik,
  BETTER_STACK: BetterStack,
  BITBUCKET: Bitbucket,
  BITWARDEN: Bitwarden,
  BREVO: Brevo,
  BREX: Brex,
  CAL_COM: CalCom,
  CALENDLY: Calendly,
  CLERK: Clerk,
  CLICKHOUSE: ClickHouse,
  CLICKUP: ClickUp,
  CLOUDFLARE: Cloudflare,
  CRISP: Crisp,
  CURSOR: Cursor,
  DATADOG: Datadog,
  DAYTONA: Daytona,
  DEEPGRAM: Deepgram,
  DOCUSIGN: DocuSign,
  DOTFILE: Dotfile,
  ELASTIC_CLOUD: ElasticCloud,
  ELEVENLABS: ElevenLabs,
  FIGMA: Figma,
  FRONT: Front,
  GCP: GCP,
  GITHUB: GitHub,
  GITLAB: GitLab,
  GOOGLE: Google,
  GOOGLE_ANALYTICS: GoogleAnalytics,
  GOOGLE_WORKSPACE: Google,
  GRAFANA: Grafana,
  HEROKU: Heroku,
  HUBSPOT: HubSpot,
  INCIDENT_IO: IncidentIO,
  INTERCOM: Intercom,
  LANGFUSE: Langfuse,
  LINEAR: Linear,
  LINEAR_SYNC: Linear,
  MERCURY: Mercury,
  METABASE: Metabase,
  MICROSOFT: Microsoft,
  MICROSOFT_365: Microsoft,
  MONDAY: Monday,
  MONGODB_ATLAS: MongoDB,
  NEON: Neon,
  NETLIFY: Netlify,
  NEW_RELIC: NewRelic,
  NOTION: Notion,
  NUKI: Nuki,
  OKTA: Okta,
  ONE_PASSWORD: OnePassword,
  ONEPASSWORD: OnePassword,
  OPENAI: OpenAI,
  OPENROUTER: OpenRouter,
  OVHCLOUD: OVHcloud,
  OVHCLOUD_US: OVHcloud,
  PAGERDUTY: PagerDuty,
  PLAIN: Plain,
  PLANETSCALE: PlanetScale,
  POSTHOG: PostHog,
  PYLON: Pylon,
  QOVERY: Qovery,
  RAILWAY: Railway,
  RENDER: Render,
  RESEND: Resend,
  RETOOL: Retool,
  SCALEWAY: Scaleway,
  SEGMENT: Segment,
  SENDGRID: SendGrid,
  SENTRY: Sentry,
  SIGNOZ: SigNoz,
  SLACK: Slack,
  SQUARE: Square,
  SUPABASE: Supabase,
  TAILSCALE: Tailscale,
  TALLY: Tally,
  TWINGATE: Twingate,
  UNIFI: UniFi,
  UPCLOUD: UpCloud,
  VERCEL: Vercel,
  YOUSIGN: Yousign,
  ZENDESK: Zendesk,
};

type ThirdPartyLogoProps = ComponentProps<"svg"> & {
  /** The thirdParty/brand name (case-insensitive, supports enum values like GOOGLE_WORKSPACE). */
  thirdParty: string;
  /** When true, renders the SVG in monochrome, adapting to the current theme. */
  tint?: boolean;
};

export function hasThirdPartyLogo(thirdParty: string): boolean {
  return thirdParties[thirdParty.toUpperCase()] != null;
}

export function ThirdPartyLogo({ thirdParty, tint, ...props }: ThirdPartyLogoProps) {
  const Component = thirdParties[thirdParty.toUpperCase()];
  if (!Component) return null;

  if (tint) {
    return (
      <Component
        {...props}
        className={["grayscale brightness-0 dark:invert", props.className]
          .filter(Boolean)
          .join(" ")}
      />
    );
  }

  return <Component {...props} />;
}
