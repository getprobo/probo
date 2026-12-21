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

import { CaretDownIcon, PlusIcon } from "@phosphor-icons/react";
import { TwentyOneCFRPart11 } from "@probo/ui/src/Atoms/Frameworks/21CFRPart11";
import { CCPA } from "@probo/ui/src/Atoms/Frameworks/CCPA";
import { DORA } from "@probo/ui/src/Atoms/Frameworks/DORA";
import { FERPA } from "@probo/ui/src/Atoms/Frameworks/FERPA";
import { GDPR } from "@probo/ui/src/Atoms/Frameworks/GDPR";
import { HDS } from "@probo/ui/src/Atoms/Frameworks/HDS";
import { HIPAA } from "@probo/ui/src/Atoms/Frameworks/HIPAA";
import { ISO27001 } from "@probo/ui/src/Atoms/Frameworks/ISO27001";
import { ISO27701 } from "@probo/ui/src/Atoms/Frameworks/ISO27701";
import { ISO42001 } from "@probo/ui/src/Atoms/Frameworks/ISO42001";
import { NIS2 } from "@probo/ui/src/Atoms/Frameworks/NIS2";
import { PCIDSS } from "@probo/ui/src/Atoms/Frameworks/PCIDSS";
import { SOC2 } from "@probo/ui/src/Atoms/Frameworks/SOC2";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Dropdown } from "@probo/ui/src/v2/Dropdown/Dropdown";
import { DropdownItem } from "@probo/ui/src/v2/Dropdown/DropdownItem";
import { DropdownPopup } from "@probo/ui/src/v2/Dropdown/DropdownPopup";
import { DropdownSeparator } from "@probo/ui/src/v2/Dropdown/DropdownSeparator";
import { DropdownTrigger } from "@probo/ui/src/v2/Dropdown/DropdownTrigger";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { frameworkSelectorMenu } from "../variants";

interface BuiltinFramework {
  id: string;
  name: string;
  logo: (className: string) => ReactNode;
}

const builtinFrameworks: BuiltinFramework[] = [
  {
    id: "ISO27001-2022",
    name: "ISO 27001 (2022)",
    logo: className => <ISO27001 className={className} />,
  },
  {
    id: "SOC2",
    name: "SOC 2",
    logo: className => <SOC2 className={className} />,
  },
  {
    id: "HIPAA",
    name: "HIPAA",
    logo: className => <HIPAA className={className} />,
  },
  {
    id: "CCPA",
    name: "CCPA",
    logo: className => <CCPA className={className} />,
  },
  {
    id: "NIS2",
    name: "NIS 2",
    logo: className => <NIS2 className={className} />,
  },
  {
    id: "GDPR",
    name: "GDPR",
    logo: className => <GDPR className={className} />,
  },
  {
    id: "DORA",
    name: "DORA",
    logo: className => <DORA className={className} />,
  },
  {
    id: "ISO27701-2025",
    name: "ISO 27701 (2025)",
    logo: className => <ISO27701 className={className} />,
  },
  {
    id: "ISO42001-2023",
    name: "ISO 42001 (2023)",
    logo: className => <ISO42001 className={className} />,
  },
  {
    id: "21CFR-part11",
    name: "21 CFR Part 11",
    logo: className => <TwentyOneCFRPart11 className={className} />,
  },
  {
    id: "HDS",
    name: "HDS",
    logo: className => <HDS className={className} />,
  },
  {
    id: "FERPA",
    name: "FERPA",
    logo: className => <FERPA className={className} />,
  },
  {
    id: "PCI-DSS",
    name: "PCI DSS",
    logo: className => <PCIDSS className={className} />,
  },
];

interface FrameworkSelectorMenuProps {
  disabled?: boolean;
  onSelect: (frameworkId: string) => void;
}

export function FrameworkSelectorMenu({
  disabled,
  onSelect,
}: FrameworkSelectorMenuProps) {
  const { t } = useTranslation();
  const { popup, logo, customIcon } = frameworkSelectorMenu();

  return (
    <Dropdown>
      <DropdownTrigger
        render={(
          <Button
            type="button"
            variant="solid"
            size={2}
            disabled={disabled}
            iconStart={<PlusIcon />}
            iconEnd={<CaretDownIcon />}
          >
            {t("ui.frameworkSelector.new")}
          </Button>
        )}
      />
      <DropdownPopup align="end" className={popup()}>
        <DropdownItem
          iconStart={(
            <span className={customIcon()}>
              <PlusIcon size={16} />
            </span>
          )}
          onClick={() => onSelect("custom")}
        >
          {t("ui.frameworkSelector.custom.title")}
        </DropdownItem>
        <DropdownSeparator />
        {builtinFrameworks.map(framework => (
          <DropdownItem
            key={framework.id}
            iconStart={framework.logo(logo())}
            onClick={() => onSelect(framework.id)}
          >
            {framework.name}
          </DropdownItem>
        ))}
      </DropdownPopup>
    </Dropdown>
  );
}
