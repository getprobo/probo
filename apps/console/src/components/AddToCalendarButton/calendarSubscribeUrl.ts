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

export type CalendarProvider = "google" | "outlook" | "office365" | "apple";

export function buildCalendarSubscribeUrl(
  provider: CalendarProvider,
  feed: { feedUrl: string; webcalUrl: string },
): string {
  switch (provider) {
    case "google":
      // Google rejects https feed URLs in `cid` ("Unable to add calendar").
      return `https://calendar.google.com/calendar/render?cid=${encodeURIComponent(feed.webcalUrl)}`;
    case "outlook":
      return `https://outlook.live.com/calendar/0/addfromweb?url=${encodeURIComponent(feed.feedUrl)}`;
    case "office365":
      return `https://outlook.office.com/calendar/0/addfromweb?url=${encodeURIComponent(feed.feedUrl)}`;
    case "apple":
      return feed.webcalUrl;
  }
}
