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

import type { AssetOwnerSelect_organization$key } from "#/__generated__/core/AssetOwnerSelect_organization.graphql";
import type { AssetOwnerSelectQuery } from "#/__generated__/core/AssetOwnerSelectQuery.graphql";
import type {
  AssetOwnerSelectRefetchQuery,
  ProfileFilter,
} from "#/__generated__/core/AssetOwnerSelectRefetchQuery.graphql";
import { UserSelectOption } from "#/components/form/UserSelectOption";

import { assetInlineSelect, assetSelectPopup } from "./variants";

const pageSize = 10;
const searchDebounceMs = 300;

function ownerFilter(query: string | null): ProfileFilter {
  return {
    states: ["ACTIVE", "PENDING"],
    contractEnded: false,
    query,
  };
}

const assetOwnerSelectQuery = graphql`
  query AssetOwnerSelectQuery($organizationId: ID!, $filter: ProfileFilter) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        ...AssetOwnerSelect_organization @arguments(filter: $filter)
      }
    }
  }
`;

const assetOwnerSelectFragment = graphql`
  fragment AssetOwnerSelect_organization on Organization
  @refetchable(queryName: "AssetOwnerSelectRefetchQuery")
  @argumentDefinitions(
    first: { type: "Int", defaultValue: 10 }
    after: { type: "CursorKey", defaultValue: null }
    filter: { type: "ProfileFilter", defaultValue: null }
  ) {
    profiles(
      first: $first
      after: $after
      orderBy: { direction: ASC, field: FULL_NAME }
      filter: $filter
    ) @connection(key: "AssetOwnerSelect_profiles", filters: ["filter"]) @required(action: THROW) {
      edges {
        node {
          id
          fullName
          emailAddress
          avatar {
            downloadUrl
          }
        }
      }
    }
  }
`;

interface AssetOwnerOption {
  id: string;
  fullName: string;
  emailAddress: string | null;
  avatarUrl: string | null;
}

interface AssetOwnerSelectProps {
  organizationId: string;
  value: string | null;
  currentName: string | null;
  currentEmail: string | null;
  currentAvatarUrl: string | null;
  disabled: boolean;
  label: string;
  emptyLabel: string;
  onValueChange: (
    value: string | null,
    owner: {
      fullName: string;
      emailAddress: string | null;
      avatarUrl: string | null;
    } | null,
  ) => void;
}

export function AssetOwnerSelect(props: AssetOwnerSelectProps) {
  const {
    organizationId,
    value,
    currentName,
    currentEmail,
    currentAvatarUrl,
    disabled,
    label,
    emptyLabel,
    onValueChange,
  } = props;
  const { t } = useTranslation("organizations/assets");
  const [input, setInput] = useState("");
  const [graphqlQuery, setGraphqlQuery] = useState<string | null>(null);
  const [, startTransition] = useTransition();
  const skipFirstRefetch = useRef(true);
  const data = useLazyLoadQuery<AssetOwnerSelectQuery>(
    assetOwnerSelectQuery,
    { organizationId, filter: ownerFilter(null) },
  );
  const {
    data: organization,
    loadNext,
    hasNext,
    isLoadingNext,
    refetch,
  } = usePaginationFragment<
    AssetOwnerSelectRefetchQuery,
    AssetOwnerSelect_organization$key
  >(
    assetOwnerSelectFragment,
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
      refetch({ filter: ownerFilter(graphqlQuery) }, { fetchPolicy: "network-only" });
    });
  }, [graphqlQuery, refetch]);

  const loaded: AssetOwnerOption[] = (organization?.profiles?.edges ?? []).flatMap((edge) => {
    const node = edge?.node;
    if (node == null) {
      return [];
    }
    return [{
      id: node.id,
      fullName: node.fullName,
      emailAddress: node.emailAddress,
      avatarUrl: node.avatar?.downloadUrl ?? null,
    }];
  });
  const options = [...loaded];
  if (value != null && currentName != null && !options.some(person => person.id === value)) {
    options.push({
      id: value,
      fullName: currentName,
      emailAddress: currentEmail,
      avatarUrl: currentAvatarUrl,
    });
  }
  // The select drops a value that is not mounted as an item. Keep the current
  // owner mounted, and hide that item while a search has filtered them out.
  const retained = value != null && !loaded.some(person => person.id === value)
    ? options.find(person => person.id === value) ?? {
      id: value,
      fullName: currentName ?? "",
      emailAddress: currentEmail,
      avatarUrl: currentAvatarUrl,
    }
    : null;
  const { root: inlineRoot } = assetInlineSelect();
  const { root, list, more, empty } = assetSelectPopup();

  function ownerOption(person: AssetOwnerOption, size: 1 | 2) {
    return (
      <UserSelectOption
        fullName={person.fullName}
        emailAddress={person.emailAddress}
        avatarUrl={person.avatarUrl}
        size={size}
      />
    );
  }

  return (
    <div className={inlineRoot()}>
      <Select
        value={value}
        disabled={disabled}
        onValueChange={(next: string | null) => {
          if (next === value) {
            return;
          }
          const person = next == null
            ? null
            : options.find(option => option.id === next)
              ?? (retained?.id === next ? retained : null);
          onValueChange(next, person == null
            ? null
            : {
                fullName: person.fullName,
                emailAddress: person.emailAddress,
                avatarUrl: person.avatarUrl,
              });
        }}
      >
        <SelectTrigger size={1} aria-label={label} placeholder={emptyLabel}>
          {(selected: string | null) => {
            const person = selected == null ? null : options.find(option => option.id === selected);
            return person == null ? null : ownerOption(person, 1);
          }}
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
                size={1}
                icon={<MagnifyingGlassIcon />}
                value={input}
                onValueChange={setInput}
                aria-label={t("list.columns.owner")}
                placeholder={t("list.columns.owner")}
              />
            </div>
            <div className={list()}>
              <SelectList>
                <SelectItem value={null}>{emptyLabel}</SelectItem>
                {retained != null && (
                  <SelectItem value={retained.id} hidden={graphqlQuery != null || retained.fullName === ""}>
                    {ownerOption(retained, 2)}
                  </SelectItem>
                )}
                {loaded.map(person => (
                  <SelectItem key={person.id} value={person.id}>
                    {ownerOption(person, 2)}
                  </SelectItem>
                ))}
              </SelectList>
              {loaded.length === 0 && (
                <Text size={2} color="faint" className={empty()}>
                  {t("list.placeholders.noPeople")}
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
}
