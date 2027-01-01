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


import type englishCatalog from '../../_locales/en.json';

type MessageKey<Group, Prefix extends string = ''> = {
  [Name in keyof Group & string]: Group[Name] extends string
    ? `${Prefix}${Name}`
    : MessageKey<Group[Name], `${Prefix}${Name}.`>;
}[keyof Group & string];

type Key = MessageKey<typeof englishCatalog>;

export type PluralKey = Key extends infer K
  ? K extends `${infer Base}_other`
    ? Base
    : never
  : never;

export type TextKey = Exclude<Key, `${PluralKey}_${string}`>;

/** Placeholder names mapped to the Go template expression of their value. */
type Values = Record<string, string>;

// These helpers print Go template actions. The Go presenter picks the language
// when it sends the email. `$` keeps the translator in reach inside a range,
// and backquoted strings are the only ones React does not escape.
const goArguments = (values: Values) =>
  Object.entries(values)
    .map(([name, expression]) => ` \`${name}\` ${expression}`)
    .join('');

export const t = (key: TextKey, values: Values = {}) =>
  `{{$.T \`${key}\`${goArguments(values)}}}`;

export const tn = (key: PluralKey, count: string, values: Values = {}) =>
  `{{$.TN \`${key}\` ${count}${goArguments(values)}}}`;

/**
 * Prints the text around `placeholder`, so markup can stand in for it. The
 * dashes drop the whitespace that pretty-printing adds, because the catalog
 * decides whether a language puts a space there.
 */
export const tParts = (key: TextKey, placeholder: string, values: Values = {}) => {
  const parts = `$.TParts \`${key}\` \`${placeholder}\`${goArguments(values)}`;

  return { before: `{{(${parts}).Before -}}`, after: `{{- (${parts}).After}}` };
};

/** Picks a style value that depends on the reading direction. */
export const byDirection = (leftToRight: string, rightToLeft: string) =>
  `{{if $.RightToLeft}}${rightToLeft}{{else}}${leftToRight}{{end}}`;
