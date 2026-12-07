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

import { MagnifyingGlassIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectList } from "@probo/ui/src/v2/Select/SelectList";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useRef, useState, useTransition } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useLazyLoadQuery, usePaginationFragment } from "react-relay";

import type { AssetThirdPartySelect_organization$key } from "#/__generated__/core/AssetThirdPartySelect_organization.graphql";
import type { AssetThirdPartySelectQuery } from "#/__generated__/core/AssetThirdPartySelectQuery.graphql";
import type {
  AssetThirdPartySelectRefetchQuery,
  ThirdPartyFilter,
} from "#/__generated__/core/AssetThirdPartySelectRefetchQuery.graphql";

import { assetInlineSelect, assetSelectPopup } from "./variants";

const pageSize = 10;
const searchDebounceMs = 300;

function partyFilter(query: string | null): ThirdPartyFilter {
  return { level: 1, query };
}

const assetThirdPartySelectQuery = graphql`
  query AssetThirdPartySelectQuery($organizationId: ID!, $filter: ThirdPartyFilter) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        ...AssetThirdPartySelect_organization @arguments(filter: $filter)
      }
    }
  }
`;

const assetThirdPartySelectFragment = graphql`
  fragment AssetThirdPartySelect_organization on Organization
  @refetchable(queryName: "AssetThirdPartySelectRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 10 }
    after: { type: "CursorKey", defaultValue: null }
    filter: { type: "ThirdPartyFilter", defaultValue: null }
  ) {
    thirdParties(
      first: $first
      after: $after
      orderBy: { direction: ASC, field: NAME }
      filter: $filter
    ) @connection(key: "AssetThirdPartySelect_thirdParties", filters: ["filter"]) @required(action: THROW) {
      edges {
        node {
          id
          name
        }
      }
    }
  }
`;

interface AssetThirdPartyOption {
  id: string;
  name: string;
}

interface AssetThirdPartySelectProps {
  organizationId: string;
  value: string[];
  disabled: boolean;
  label: string;
  // Id of the combobox when a visible label points at it with htmlFor.
  id?: string;
  labeled?: boolean;
  size?: 1 | 2;
  placeholder?: string;
  emptyLabel?: string;
  known?: readonly AssetThirdPartyOption[];
  onOpenChange?: (open: boolean) => void;
  onValueChange: (value: string[]) => void;
}

export function AssetThirdPartySelect(props: AssetThirdPartySelectProps) {
  const {
    organizationId,
    value,
    disabled,
    label,
    id,
    labeled = true,
    size = 2,
    placeholder,
    known = [],
    onOpenChange,
    onValueChange,
  } = props;
  const { t } = useTranslation("organizations/assets");
  const [input, setInput] = useState("");
  const [seenNames, setSeenNames] = useState<ReadonlyMap<string, string>>(() => new Map());
  const [graphqlQuery, setGraphqlQuery] = useState<string | null>(null);
  const [, startTransition] = useTransition();
  const skipFirstRefetch = useRef(true);
  const data = useLazyLoadQuery<AssetThirdPartySelectQuery>(
    assetThirdPartySelectQuery,
    { organizationId, filter: partyFilter(null) },
  );
  const {
    data: organization,
    loadNext,
    hasNext,
    isLoadingNext,
    refetch,
  } = usePaginationFragment<
    AssetThirdPartySelectRefetchQuery,
    AssetThirdPartySelect_organization$key
  >(
    assetThirdPartySelectFragment,
    data.node.__typename === "Organization" ? data.node : null,
  );

  useEffect(() => {
    const handle = setTimeout(() => {
      const next = input.trim();
      setGraphqlQuery(next === "" ? null : next);
    }, searchDebounceMs);
    return () => {
      clearTimeout(handle);
    };
  }, [input]);

  useEffect(() => {
    if (skipFirstRefetch.current) {
      skipFirstRefetch.current = false;
      return;
    }

    startTransition(() => {
      refetch({ filter: partyFilter(graphqlQuery) }, { fetchPolicy: "network-only" });
    });
  }, [graphqlQuery, refetch]);

  const fetched: AssetThirdPartyOption[] = (organization?.thirdParties?.edges ?? []).flatMap((edge) => {
    const node = edge?.node;
    if (node == null) {
      return [];
    }
    return [{ id: node.id, name: node.name }];
  });
  const fetchedIds = new Set(fetched.map(party => party.id));
  const parties = [
    ...known.filter(party => !fetchedIds.has(party.id)),
    ...fetched,
  ];
  let recordedNames = seenNames;
  if (parties.some(party => seenNames.get(party.id) !== party.name)) {
    const next = new Map(seenNames);
    for (const party of parties) {
      next.set(party.id, party.name);
    }
    recordedNames = next;
    setSeenNames(next);
  }
  const partyIds = new Set(parties.map(party => party.id));
  // The select drops selected values that are not mounted as items. Keep those
  // parties mounted, and hide them while a search has filtered them out.
  const retained = value.flatMap((id) => {
    if (partyIds.has(id)) {
      return [];
    }
    return [{ id, name: recordedNames.get(id) ?? id }];
  });
  const names = new Map([...retained, ...parties].map(party => [party.id, party.name]));
  const { root: inlineRoot } = assetInlineSelect();
  const { root, list, more, empty } = assetSelectPopup();

  const control = (
    <div className={inlineRoot()}>
      <Select<string, true>
        id={id}
        multiple
        value={value}
        disabled={disabled}
        onOpenChange={onOpenChange}
        onValueChange={onValueChange}
      >
        <SelectTrigger
          size={size}
          placeholder={placeholder ?? label}
          // Field's label points at the wrapper, which is not labelable.
          // The trigger button needs the name itself.
          aria-label={labeled || id == null ? label : undefined}
        >
          {(selected: readonly string[]) => (
            selected.length === 0
              ? null
              : selected.map(id => names.get(id) ?? id).join(", ")
          )}
        </SelectTrigger>
        <SelectPopup alignItemWithTrigger={false}>
          <div className={root()}>
            <div
              onKeyDown={(event) => {
                if (event.key !== "Escape") {
                  event.stopPropagation();
                }
              }}
            >
              <TextField
                autoFocus
                size={size}
                icon={<MagnifyingGlassIcon />}
                value={input}
                onValueChange={setInput}
                aria-label={t("list.columns.thirdParties")}
                placeholder={t("list.columns.thirdParties")}
              />
            </div>
            <div className={list()}>
              <SelectList>
                {retained.map(party => (
                  <SelectItem key={party.id} value={party.id} hidden={graphqlQuery != null}>
                    {party.name}
                  </SelectItem>
                ))}
                {parties.map(party => (
                  <SelectItem key={party.id} value={party.id}>
                    {party.name}
                  </SelectItem>
                ))}
              </SelectList>
              {parties.length === 0 && (
                <Text size={2} color="faint" className={empty()}>
                  {t("list.placeholders.noThirdPartyMatches")}
                </Text>
              )}
            </div>
            {hasNext && (
              <Button
                variant="ghost"
                color="neutral"
                size={1}
                className={more()}
                loading={isLoadingNext}
                onClick={() => {
                  loadNext(pageSize);
                }}
              >
                {t("list.actions.loadMore")}
              </Button>
            )}
          </div>
        </SelectPopup>
      </Select>
    </div>
  );

  if (!labeled) {
    return control;
  }

  return <Field label={label}>{control}</Field>;
}
