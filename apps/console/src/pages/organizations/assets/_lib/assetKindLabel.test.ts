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

import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

import { createInstance, type Resource, type TFunction } from "i18next";
import { describe, expect, it } from "vitest";

import { assetKindLabel, assetKindProvider } from "./assetKindLabel";

const assetKinds = [
  "aws.apigateway.rest_api",
  "aws.cloudfront.distribution",
  "aws.dynamodb.table",
  "aws.ec2.address",
  "aws.ec2.instance",
  "aws.ec2.internet_gateway",
  "aws.ec2.nat_gateway",
  "aws.ec2.security_group",
  "aws.ec2.subnet",
  "aws.ec2.transit_gateway",
  "aws.ec2.vpc",
  "aws.ec2.vpc_endpoint",
  "aws.ec2.vpc_peering_connection",
  "aws.ec2.vpn_connection",
  "aws.ecs.service",
  "aws.eks.cluster",
  "aws.elasticloadbalancing.load_balancer",
  "aws.lambda.function",
  "aws.rds.db_automated_backup",
  "aws.rds.db_instance",
  "aws.rds.db_parameter_group",
  "aws.rds.db_snapshot",
  "aws.rds.db_subnet_group",
  "aws.route53.hosted_zone",
  "aws.s3.bucket",
  "gcp.compute.instance",
  "gcp.compute.network",
  "gcp.compute.subnetwork",
  "gcp.compute.firewall",
  "gcp.compute.route",
  "gcp.compute.disk",
  "gcp.compute.address",
  "gcp.compute.forwarding_rule",
  "gcp.compute.backend_service",
  "gcp.storage.bucket",
  "gcp.sql.instance",
  "gcp.container.cluster",
  "gcp.dns.managed_zone",
  "azure.compute.disk",
  "azure.compute.virtual_machine",
  "azure.containerservice.managed_cluster",
  "azure.network.backend_address_pool",
  "azure.network.dns_zone",
  "azure.network.load_balancer",
  "azure.network.network_interface",
  "azure.network.network_security_group",
  "azure.network.public_ip_address",
  "azure.network.subnet",
  "azure.network.virtual_network",
  "azure.sql.server",
  "azure.storage.storage_account",
  "github.organization",
  "github.repository",
] as const;

describe("assetKindLabel", () => {
  const t = ((key: string, options?: { defaultValue?: string }) => {
    if (key === "list.kinds.aws.ec2.instance") {
      return "EC2 instance";
    }
    return options?.defaultValue ?? key;
  }) as TFunction;

  it("uses the catalog label for a known kind", () => {
    expect(assetKindLabel("aws.ec2.instance", t)).toBe("EC2 instance");
  });

  it("keeps an unknown kind as its stored id", () => {
    expect(assetKindLabel("custom.widget", t)).toBe("custom.widget");
  });

  it("is empty when the asset has no kind", () => {
    expect(assetKindLabel(null, t)).toBeNull();
    expect(assetKindLabel(undefined, t)).toBeNull();
    expect(assetKindLabel("  ", t)).toBeNull();
  });
});

describe("assetKindProvider", () => {
  it("reads the provider from the kind prefix", () => {
    expect(assetKindProvider("aws.ec2.instance")).toBe("AWS");
    expect(assetKindProvider("azure.compute.virtual_machine")).toBe("AZURE");
    expect(assetKindProvider("gcp.compute.instance")).toBe("GCP");
    expect(assetKindProvider("github.organization")).toBe("GITHUB");
    expect(assetKindProvider("github.repository")).toBe("GITHUB");
  });

  it("is empty when the kind has no provider prefix", () => {
    expect(assetKindProvider("custom")).toBeNull();
    expect(assetKindProvider(".instance")).toBeNull();
    expect(assetKindProvider("  ")).toBeNull();
  });
});

describe("asset kind catalogs", () => {
  const localesDir = join(dirname(fileURLToPath(import.meta.url)), "../_locales");

  it("names every discovered kind in each locale", () => {
    const leaves = ["en-US", "fr-FR", "nl-NL", "tr-TR"].map(locale => ({
      locale,
      labels: unsuffixedKindLeaves(readCatalog(join(localesDir, `${locale}.json`))),
    }));
    const [english, ...rest] = leaves;
    expect(english?.labels.size).toBe(assetKinds.length);

    for (const kind of assetKinds) {
      const label = english?.labels.get(kind);
      expect(label, kind).toEqual(expect.any(String));
      expect(label?.trim(), kind).not.toBe("");
      expect(label, kind).not.toBe(kind);
    }

    for (const catalog of rest) {
      expect([...catalog.labels.keys()].sort(), catalog.locale).toEqual([...assetKinds].sort());
      for (const kind of assetKinds) {
        const label = catalog.labels.get(kind);
        expect(label?.trim(), `${catalog.locale} ${kind}`).not.toBe("");
        expect(label, `${catalog.locale} ${kind}`).not.toBe(kind);
      }
    }

    const french = rest.find(catalog => catalog.locale === "fr-FR");
    expect(french?.labels.get("aws.apigateway.rest_api")).toBe("API Gateway");
  });

  it("resolves a kind through the assets catalog", async () => {
    const catalog = readCatalog(join(localesDir, "en-US.json"));
    const i18n = createInstance();
    await i18n.init({
      lng: "en-US",
      fallbackLng: "en-US",
      defaultNS: "organizations/assets",
      ns: ["organizations/assets"],
      resources: {
        "en-US": {
          "organizations/assets": catalog as Resource,
        },
      },
      interpolation: { escapeValue: false },
    });

    const t = i18n.getFixedT("en-US", "organizations/assets");
    expect(assetKindLabel("aws.ec2.instance", t)).toBe("EC2 instance");
    expect(assetKindLabel("azure.compute.virtual_machine", t)).toBe("Virtual machine");
    expect(assetKindLabel("azure.network.load_balancer", t)).toBe("Load balancer");
    expect(assetKindLabel("azure.network.backend_address_pool", t)).toBe("Backend address pool");
    expect(t("list.kinds.aws.ec2.instance", {
      count: 0,
      defaultValue: "aws.ec2.instance",
    })).toBe("EC2 instances");
    expect(t("list.kinds.aws.ec2.instance", {
      count: 1,
      defaultValue: "aws.ec2.instance",
    })).toBe("EC2 instance");
    expect(t("list.kinds.aws.ec2.instance", {
      count: 2,
      defaultValue: "aws.ec2.instance",
    })).toBe("EC2 instances");
    expect(t("regions.kindCount", {
      count: 0,
      kind: t("list.kinds.aws.ec2.instance", {
        count: 0,
        defaultValue: "aws.ec2.instance",
      }),
    })).toBe("0 EC2 instances");
    expect(t("regions.kindCount", {
      count: 1,
      kind: t("list.kinds.aws.ec2.instance", {
        count: 1,
        defaultValue: "aws.ec2.instance",
      }),
    })).toBe("1 EC2 instance");
    expect(t("regions.kindCount", {
      count: 2,
      kind: t("list.kinds.aws.ec2.instance", {
        count: 2,
        defaultValue: "aws.ec2.instance",
      }),
    })).toBe("2 EC2 instances");
  });

  it("uses the French singular for a count of 0 or 1", async () => {
    const catalog = readCatalog(join(localesDir, "fr-FR.json"));
    const i18n = createInstance();
    await i18n.init({
      lng: "fr-FR",
      fallbackLng: "en-US",
      defaultNS: "organizations/assets",
      ns: ["organizations/assets"],
      resources: {
        "fr-FR": {
          "organizations/assets": catalog as Resource,
        },
      },
      interpolation: { escapeValue: false },
    });

    const t = i18n.getFixedT("fr-FR", "organizations/assets");
    expect(assetKindLabel("aws.ec2.instance", t)).toBe("Instance EC2");
    expect(t("list.kinds.aws.ec2.instance", {
      count: 0,
      defaultValue: "aws.ec2.instance",
    })).toBe("Instance EC2");
    expect(t("list.kinds.aws.ec2.instance", {
      count: 1,
      defaultValue: "aws.ec2.instance",
    })).toBe("Instance EC2");
    expect(t("list.kinds.aws.ec2.instance", {
      count: 2,
      defaultValue: "aws.ec2.instance",
    })).toBe("Instances EC2");
    expect(t("regions.kindCount", {
      count: 0,
      kind: t("list.kinds.aws.ec2.instance", {
        count: 0,
        defaultValue: "aws.ec2.instance",
      }),
    })).toBe("0 Instance EC2");
    expect(t("regions.kindCount", {
      count: 1,
      kind: t("list.kinds.aws.ec2.instance", {
        count: 1,
        defaultValue: "aws.ec2.instance",
      }),
    })).toBe("1 Instance EC2");
    expect(t("regions.kindCount", {
      count: 2,
      kind: t("list.kinds.aws.ec2.instance", {
        count: 2,
        defaultValue: "aws.ec2.instance",
      }),
    })).toBe("2 Instances EC2");
  });

  it("names a plural label for every discovered kind in each locale", () => {
    for (const locale of ["en-US", "fr-FR", "nl-NL", "tr-TR"]) {
      const catalog = readCatalog(join(localesDir, `${locale}.json`));
      const labels = kindLeaves(catalog);
      expect(record(record(catalog)?.regions)?.kindPlurals, locale).toBeUndefined();
      const pluralKeys = [...labels.keys()]
        .filter(key => key.endsWith("_one") || key.endsWith("_other"))
        .sort();
      const expectedKeys = assetKinds
        .flatMap(kind => [`${kind}_one`, `${kind}_other`])
        .sort();
      expect(pluralKeys, locale).toEqual(expectedKeys);
      for (const kind of assetKinds) {
        const one = labels.get(`${kind}_one`);
        const other = labels.get(`${kind}_other`);
        expect(one, `${locale} ${kind}_one`).toEqual(expect.any(String));
        expect(one?.trim(), `${locale} ${kind}_one`).not.toBe("");
        expect(other, `${locale} ${kind}_other`).toEqual(expect.any(String));
        expect(other?.trim(), `${locale} ${kind}_other`).not.toBe("");
      }
    }
  });
});

function readCatalog(path: string): unknown {
  return JSON.parse(readFileSync(path, "utf8")) as unknown;
}

function kindLeaves(catalog: unknown): Map<string, string> {
  const list = record(catalog)?.list;
  const kinds = record(list)?.kinds;
  const labels = new Map<string, string>();
  collect(kinds, [], labels);
  return labels;
}

function collect(node: unknown, path: string[], labels: Map<string, string>) {
  if (typeof node === "string") {
    labels.set(path.join("."), node);
    return;
  }

  const entries = record(node);
  if (entries == null) {
    return;
  }

  for (const [key, value] of Object.entries(entries)) {
    collect(value, [...path, key], labels);
  }
}

function unsuffixedKindLeaves(catalog: unknown): Map<string, string> {
  const labels = new Map<string, string>();
  for (const [key, value] of kindLeaves(catalog)) {
    if (key.endsWith("_one") || key.endsWith("_other")) {
      continue;
    }
    labels.set(key, value);
  }
  return labels;
}

function record(value: unknown): Record<string, unknown> | null {
  if (value == null || typeof value !== "object" || Array.isArray(value)) {
    return null;
  }
  return value as Record<string, unknown>;
}
