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

import { describe, expect, it } from "vitest";

import { buildCalendarSubscribeUrl } from "./calendarSubscribeUrl";

const feed = {
  feedUrl: "https://console.getprobo.com/api/calendar/v1/audit-programs/AQIDBAUGBwgAmQAAAZuV92pgEhmrze__/calendar.ics?token=token",
  webcalUrl: "webcal://console.getprobo.com/api/calendar/v1/audit-programs/AQIDBAUGBwgAmQAAAZuV92pgEhmrze__/calendar.ics?token=token",
};

describe("buildCalendarSubscribeUrl", () => {
  it("builds a Google Calendar add-by-URL link with the encoded webcal feed URL", () => {
    const url = new URL(buildCalendarSubscribeUrl("google", feed));

    expect(url.origin + url.pathname).toBe("https://calendar.google.com/calendar/render");
    expect(url.searchParams.get("cid")).toBe(feed.webcalUrl);
  });

  it("builds an Outlook add-from-web link with the encoded https feed URL", () => {
    const url = new URL(buildCalendarSubscribeUrl("outlook", feed));

    expect(url.origin + url.pathname).toBe("https://outlook.live.com/calendar/0/addfromweb");
    expect(url.searchParams.get("url")).toBe(feed.feedUrl);
  });

  it("builds an Office 365 add-from-web link with the encoded https feed URL", () => {
    const url = new URL(buildCalendarSubscribeUrl("office365", feed));

    expect(url.origin + url.pathname).toBe("https://outlook.office.com/calendar/0/addfromweb");
    expect(url.searchParams.get("url")).toBe(feed.feedUrl);
  });

  it("returns the webcal URL for Apple Calendar", () => {
    expect(buildCalendarSubscribeUrl("apple", feed)).toBe(feed.webcalUrl);
  });
});
