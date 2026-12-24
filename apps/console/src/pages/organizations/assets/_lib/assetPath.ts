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

const deactivatedOrigin = "deactivated";

export function assetsPath(organizationId: string) {
  return `/organizations/${organizationId}/registries/assets`;
}

export function newAssetPath(organizationId: string) {
  return `${assetsPath(organizationId)}/new`;
}

export function assetRegionsPath(organizationId: string) {
  return `${assetsPath(organizationId)}/regions`;
}

// Regions is one table. The list view does not apply there, so the
// Regions URL drops `view` and the back link restores the list search.
export function assetRegionsSearch(current: URLSearchParams | string) {
  const params = new URLSearchParams(current);
  params.delete("view");
  const value = params.toString();
  return value === "" ? "" : `?${value}`;
}

export interface AssetRegionsLocationState {
  assetsSearch?: string;
}

export function deactivatedAssetsPath(organizationId: string) {
  return `${assetsPath(organizationId)}/deactivated`;
}

export function assetDocumentPath(organizationId: string, documentId: string) {
  return `/organizations/${organizationId}/governance/documents/${documentId}`;
}

export function assetPath(organizationId: string, assetId: string) {
  return `${assetsPath(organizationId)}/${assetId}`;
}

export function assetDetailSearch(
  fromDeactivated: boolean,
  current: URLSearchParams,
) {
  const params = new URLSearchParams(current);
  params.delete("from");
  if (fromDeactivated) {
    params.set("view", "deactivated");
  } else {
    params.delete("view");
  }

  const value = params.toString();
  return value === "" ? "" : `?${value}`;
}

export function assetListSearch(current: URLSearchParams, fromDeactivated: boolean) {
  return assetDetailSearch(fromDeactivated, current);
}

export function isDeactivatedOrigin(from: string | null) {
  return from === deactivatedOrigin;
}
