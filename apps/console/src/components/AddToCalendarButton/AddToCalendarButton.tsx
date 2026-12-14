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

import {
  AppleLogoIcon,
  CalendarPlusIcon,
  DownloadSimpleIcon,
  LinkSimpleIcon,
} from "@phosphor-icons/react";
import { downloadFile } from "@probo/helpers";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import { GoogleLogo } from "@probo/ui/src/v2/GoogleLogo/GoogleLogo";
import { MicrosoftLogo } from "@probo/ui/src/v2/MicrosoftLogo/MicrosoftLogo";
import { OutlookLogo } from "@probo/ui/src/v2/OutlookLogo/OutlookLogo";
import useToast from "@probo/ui/src/v2/Toaster/useToast";
import { useCallback, useState } from "react";
import { useTranslation } from "react-i18next";

import { buildCalendarSubscribeUrl, type CalendarProvider } from "./calendarSubscribeUrl";

export interface CalendarExportPayload {
  data: string;
  filename: string;
  feedUrl: string;
  webcalUrl: string;
}

export interface AddToCalendarButtonProps {
  onFetchCalendar: () => Promise<CalendarExportPayload>;
  disabled?: boolean;
  align?: "start" | "center" | "end";
}

export function AddToCalendarButton({
  onFetchCalendar,
  disabled = false,
  align = "end",
}: AddToCalendarButtonProps) {
  const { t } = useTranslation();
  const toast = useToast();
  const [isPending, setIsPending] = useState(false);
  const isDisabled = disabled || isPending;

  const runAction = useCallback(async (action: (calendar: CalendarExportPayload) => Promise<void> | void) => {
    setIsPending(true);
    try {
      const calendar = await onFetchCalendar();
      await action(calendar);
    } finally {
      setIsPending(false);
    }
  }, [onFetchCalendar]);

  const handleOpenProvider = useCallback((provider: CalendarProvider) => {
    const popup = provider === "apple" ? null : window.open("", "_blank");
    if (popup) {
      popup.opener = null;
    }

    void runAction((calendar) => {
      const url = buildCalendarSubscribeUrl(provider, calendar);

      if (provider === "apple") {
        window.location.href = url;
        return;
      }

      if (popup) {
        popup.location.replace(url);
        return;
      }

      window.open(url, "_blank", "noopener,noreferrer");
    }).catch(() => {
      popup?.close();
    });
  }, [runAction]);

  const handleDownloadIcal = useCallback(() => {
    void runAction((calendar) => {
      downloadFile(calendar.data, calendar.filename);
    }).catch(() => {});
  }, [runAction]);

  const handleCopyFeedUrl = useCallback(() => {
    void runAction(async (calendar) => {
      const showCopyError = () => {
        toast.add({
          title: t("common.error"),
          description: t("addToCalendarButton.feedCopyFailed"),
          type: "error",
        });
      };

      if (!navigator.clipboard?.writeText) {
        showCopyError();
        return;
      }

      try {
        await navigator.clipboard.writeText(calendar.webcalUrl);
        toast.add({
          title: t("addToCalendarButton.feedCopied"),
          type: "success",
        });
      } catch {
        showCopyError();
      }
    }).catch(() => {});
  }, [runAction, toast, t]);

  return (
    <Dropdown>
      <DropdownTrigger
        render={(
          <Button
            variant="soft"
            color="neutral"
            iconStart={<CalendarPlusIcon />}
            disabled={isDisabled}
          >
            {t("addToCalendarButton.trigger")}
          </Button>
        )}
      />
      <DropdownPopup align={align}>
        <DropdownItem
          disabled={isDisabled}
          iconStart={<GoogleLogo className="size-4 shrink-0" />}
          onClick={() => handleOpenProvider("google")}
        >
          {t("addToCalendarButton.providers.google")}
        </DropdownItem>
        <DropdownItem
          disabled={isDisabled}
          iconStart={<AppleLogoIcon weight="fill" className="size-4 shrink-0" />}
          onClick={() => handleOpenProvider("apple")}
        >
          {t("addToCalendarButton.providers.apple")}
        </DropdownItem>
        <DropdownItem
          disabled={isDisabled}
          iconStart={<MicrosoftLogo className="size-4 shrink-0" />}
          onClick={() => handleOpenProvider("office365")}
        >
          {t("addToCalendarButton.providers.office365")}
        </DropdownItem>
        <DropdownItem
          disabled={isDisabled}
          iconStart={<OutlookLogo className="size-4 shrink-0" />}
          onClick={() => handleOpenProvider("outlook")}
        >
          {t("addToCalendarButton.providers.outlook")}
        </DropdownItem>
        <DropdownItem
          disabled={isDisabled}
          iconStart={<DownloadSimpleIcon className="size-4 shrink-0" />}
          onClick={handleDownloadIcal}
        >
          {t("addToCalendarButton.downloadIcal")}
        </DropdownItem>
        <DropdownItem
          disabled={isDisabled}
          iconStart={<LinkSimpleIcon className="size-4 shrink-0" />}
          onClick={handleCopyFeedUrl}
        >
          {t("addToCalendarButton.copyWebcalUrl")}
        </DropdownItem>
      </DropdownPopup>
    </Dropdown>
  );
}
