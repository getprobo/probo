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

import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger, type SelectTriggerProps } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Suspense } from "react";
import { useTranslation } from "react-i18next";

import { UserSelectOption } from "#/components/form/UserSelectOption";
import { usePeople } from "#/hooks/graph/PeopleGraph";
import { useOrganizationId } from "#/hooks/useOrganizationId";

interface TreatmentPlanOwnerSelectProps extends Pick<
  SelectTriggerProps,
  "id" | "ref" | "onBlur" | "aria-describedby" | "aria-invalid" | "aria-required"
> {
  value: string;
  // Names the current owner when they are no longer in the active people list.
  ownerName: string | null;
  disabled?: boolean;
  onValueChange: (value: string) => void;
}

export function TreatmentPlanOwnerSelect(props: TreatmentPlanOwnerSelectProps) {
  const { t } = useTranslation();

  return (
    <Suspense
      fallback={(
        <Select value={null} disabled>
          <SelectTrigger id={props.id} placeholder={t("peopleSelectField.placeholder")} />
        </Select>
      )}
    >
      <TreatmentPlanOwnerSelectOptions {...props} />
    </Suspense>
  );
}

function TreatmentPlanOwnerSelectOptions(props: TreatmentPlanOwnerSelectProps) {
  const {
    value,
    ownerName,
    disabled,
    onValueChange,
    id,
    ref,
    onBlur,
    "aria-describedby": ariaDescribedBy,
    "aria-invalid": ariaInvalid,
    "aria-required": ariaRequired,
  } = props;
  const { t } = useTranslation();
  const people = usePeople(useOrganizationId(), { contractEnded: false });
  const options = value === "" || ownerName == null || people.some(person => person.id === value)
    ? people
    : [...people, { id: value, fullName: ownerName, emailAddress: null, avatar: null }];

  function option(person: (typeof options)[number]) {
    return (
      <UserSelectOption
        fullName={person.fullName}
        emailAddress={person.emailAddress}
        avatarUrl={person.avatar?.downloadUrl}
      />
    );
  }

  return (
    <Select<string>
      value={value || null}
      disabled={disabled}
      onValueChange={next => onValueChange(next ?? "")}
    >
      <SelectTrigger
        id={id}
        ref={ref}
        onBlur={onBlur}
        aria-describedby={ariaDescribedBy}
        aria-invalid={ariaInvalid}
        aria-required={ariaRequired}
        placeholder={t("peopleSelectField.placeholder")}
      >
        {(selected: string | null) => {
          const person = options.find(candidate => candidate.id === selected);
          return person == null ? null : option(person);
        }}
      </SelectTrigger>
      <SelectPopup>
        {options.map(person => (
          <SelectItem key={person.id} value={person.id}>{option(person)}</SelectItem>
        ))}
      </SelectPopup>
    </Select>
  );
}
