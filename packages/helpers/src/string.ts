// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

export function sprintf(str: string, ...params: unknown[]): string {
    let i = 0;
    return str.replace(/%(\d+)?s/g, (_, ...args) => {
        if (args[0]) {
            return params[parseInt(args[0]) - 1] as string;
        }
        return params[i++] as string;
    });
}

export function faviconUrl(url?: string | null): string | null {
    if (!url) {
        return null;
    }

    try {
        const parsedUrl = new URL(url);
        return `https://www.google.com/s2/favicons?domain=${parsedUrl.hostname}&sz=64`;
    } catch (e) {
        return null;
    }
}

export function clampUtf8(value: string, maxBytes: number): string {
    const encoder = new TextEncoder();
    let result = "";
    let bytes = 0;

    for (const char of value) {
        const size = encoder.encode(char).length;
        if (bytes + size > maxBytes) {
            break;
        }

        result += char;
        bytes += size;
    }

    return result;
}

export function emptyToNull(value: string | null | undefined): string | null {
    if (value == null || value.trim() === "") {
        return null;
    }
    return value;
}

export function slugify(str: string): string {
    return str
        .normalize("NFD") // split an accented letter in the base letter and the acent
        .replace(/[\u0300-\u036f]/g, "") // remove all previously split accents
        .toLowerCase()
        .trim()
        .replace(/[^a-z0-9 ]/g, "") // remove all chars not letters, numbers and spaces (to be replaced)
        .replace(/\s+/g, "-");
}

// "İ".toLowerCase() is an "i" plus a combining dot, which a typed "i" lacks.
function lowerCase(value: string): string {
    return value.toLowerCase().replace(/i\u0307/g, "i");
}

export function equalsIgnoringCase(a: string, b: string): boolean {
    return lowerCase(a) === lowerCase(b);
}

// Turkish writes "ı" as "I" in capitals, which toLowerCase() turns into "i".
// A search takes the two for one letter, so that "ırak" finds "Irak".
export function matchesSearch(text: string, query: string): boolean {
    const fold = (value: string) => lowerCase(value).replace(/ı/g, "i");

    return fold(text).includes(fold(query));
}
