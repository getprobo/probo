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

import { MagnifyingGlassIcon, XIcon } from "@phosphor-icons/react";
import { Button } from "@probo/ui/src/v2/Button/Button";
import { Field } from "@probo/ui/src/v2/form/Field";
import { TextField } from "@probo/ui/src/v2/form/TextField";
import { IconButton } from "@probo/ui/src/v2/IconButton/IconButton";
import { Link } from "@probo/ui/src/v2/Link/Link";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectItem } from "@probo/ui/src/v2/Select/SelectItem";
import { SelectList } from "@probo/ui/src/v2/Select/SelectList";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectTrigger } from "@probo/ui/src/v2/Select/SelectTrigger";
import { Text } from "@probo/ui/src/v2/typography/Text";
import { useEffect, useLayoutEffect, useRef, useState, useTransition } from "react";
import { useTranslation } from "react-i18next";
import { graphql, useLazyLoadQuery, usePaginationFragment } from "react-relay";

import type { ThirdPartyMultiSelect_organization$key } from "#/__generated__/core/ThirdPartyMultiSelect_organization.graphql";
import type { ThirdPartyMultiSelectQuery } from "#/__generated__/core/ThirdPartyMultiSelectQuery.graphql";
import type {
  ThirdPartyFilter,
  ThirdPartyMultiSelectRefetchQuery,
} from "#/__generated__/core/ThirdPartyMultiSelectRefetchQuery.graphql";
import { thirdPartyHref } from "#/pages/organizations/third-parties/_lib/thirdPartySections";

import { ThirdPartyAvatar } from "./ThirdPartyAvatar";
import { thirdPartyMultiSelect } from "./variants";

const pageSize = 10;
const searchDebounceMs = 300;

function partyFilter(query: string | null): ThirdPartyFilter {
  return { level: 1, query };
}

const multiSelectQuery = graphql`
  query ThirdPartyMultiSelectQuery($organizationId: ID!, $filter: ThirdPartyFilter) {
    node(id: $organizationId) @required(action: THROW) {
      __typename
      ... on Organization {
        ...ThirdPartyMultiSelect_organization @arguments(filter: $filter)
      }
    }
  }
`;

const multiSelectFragment = graphql`
  fragment ThirdPartyMultiSelect_organization on Organization
  @refetchable(queryName: "ThirdPartyMultiSelectRefetchQuery")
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
    ) @connection(key: "ThirdPartyMultiSelect_thirdParties", filters: ["filter"]) @required(action: THROW) {
      edges {
        node {
          id
          name
          websiteUrl
        }
      }
    }
  }
`;

export interface ThirdPartyOption {
  id: string;
  name: string;
  websiteUrl?: string | null;
}

interface ThirdPartyMultiSelectProps {
  organizationId: string;
  value: string[];
  disabled: boolean;
  label: string;
  // Id of the combobox when a visible label points at it with htmlFor.
  id?: string;
  labeled?: boolean;
  size?: 1 | 2;
  // "list" renders selected third parties as rows above the picker; "inline"
  // keeps them inside the trigger for tight layouts where a list shifts siblings.
  selectionDisplay?: "list" | "inline";
  // Keeps the selection visible but not editable. Inline, the popup still
  // opens to name what a collapsed count stands for.
  readOnly?: boolean;
  // Links each selected third party to its page. Leave it off in creation
  // forms, where following the link would drop the draft.
  linked?: boolean;
  known?: readonly ThirdPartyOption[];
  onOpenChange?: (open: boolean) => void;
  onValueChange: (value: string[]) => void;
}

export function ThirdPartyMultiSelect(props: ThirdPartyMultiSelectProps) {
  const {
    organizationId,
    value,
    disabled,
    label,
    id,
    labeled = true,
    size = 2,
    selectionDisplay = "list",
    readOnly = false,
    linked = false,
    known = [],
    onOpenChange,
    onValueChange,
  } = props;
  const { t } = useTranslation();
  const [input, setInput] = useState("");
  const [seenParties, setSeenParties] = useState<ReadonlyMap<string, ThirdPartyOption>>(() => new Map());
  const [graphqlQuery, setGraphqlQuery] = useState<string | null>(null);
  const [, startTransition] = useTransition();
  const skipFirstRefetch = useRef(true);
  const data = useLazyLoadQuery<ThirdPartyMultiSelectQuery>(
    multiSelectQuery,
    { organizationId, filter: partyFilter(null) },
    { fetchPolicy: "store-and-network" },
  );
  const {
    data: organization,
    loadNext,
    hasNext,
    isLoadingNext,
    refetch,
  } = usePaginationFragment<
    ThirdPartyMultiSelectRefetchQuery,
    ThirdPartyMultiSelect_organization$key
  >(
    multiSelectFragment,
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

  const fetched: ThirdPartyOption[] = (organization?.thirdParties?.edges ?? []).flatMap((edge) => {
    const node = edge?.node;
    if (node == null) {
      return [];
    }
    return [{ id: node.id, name: node.name, websiteUrl: node.websiteUrl }];
  });
  const fetchedIds = new Set(fetched.map(party => party.id));
  const parties = [
    ...known.filter(party => !fetchedIds.has(party.id)),
    ...fetched,
  ];
  let recordedParties = seenParties;
  if (parties.some(party => !sameParty(seenParties.get(party.id), party))) {
    const next = new Map(seenParties);
    for (const party of parties) {
      next.set(party.id, party);
    }
    recordedParties = next;
    setSeenParties(next);
  }
  const partyIds = new Set(parties.map(party => party.id));
  // The select drops selected values that are not mounted as items. Keep those
  // parties mounted, and hide them while a search has filtered them out.
  const retained = value.flatMap((id) => {
    if (partyIds.has(id)) {
      return [];
    }
    return [recordedParties.get(id) ?? { id, name: id }];
  });
  const partiesById = new Map([...retained, ...parties].map(party => [party.id, party]));
  const slots = thirdPartyMultiSelect({ size });

  const listed = readOnly ? parties.filter(party => value.includes(party.id)) : parties;
  const inline = selectionDisplay === "inline";

  const picker = (
    <Select<string, true>
      id={id}
      multiple
      value={value}
      disabled={disabled || (readOnly && value.length === 0)}
      onOpenChange={(open) => {
        if (!open) {
          setInput("");
        }
        onOpenChange?.(open);
      }}
      onValueChange={(ids) => {
        if (!readOnly) {
          onValueChange(ids);
        }
      }}
    >
      <SelectTrigger
        size={size}
        // Field's label points at the wrapper, which is not labelable.
        // The trigger button needs the name itself.
        aria-label={labeled || id == null ? label : undefined}
      >
        {() => {
          if (!inline || value.length === 0) {
            return (
              <span className={slots.placeholder()}>
                {readOnly ? t("thirdPartyMultiSelect.none") : t("thirdPartyMultiSelect.placeholder")}
              </span>
            );
          }
          return (
            <ThirdPartyInlineSelection
              parties={value.map(partyId => partiesById.get(partyId) ?? { id: partyId, name: partyId })}
            />
          );
        }}
      </SelectTrigger>
      <SelectPopup alignItemWithTrigger={false}>
        <div className={slots.popup()}>
          {!readOnly && (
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
                aria-label={t("thirdPartyMultiSelect.search")}
                placeholder={t("thirdPartyMultiSelect.search")}
              />
            </div>
          )}
          <div className={slots.list()}>
            <SelectList>
              {retained.map(party => (
                <SelectItem
                  key={party.id}
                  value={party.id}
                  label={party.name}
                  hidden={graphqlQuery != null}
                >
                  <ThirdPartySelectOption party={party} size={size} />
                </SelectItem>
              ))}
              {listed.map(party => (
                <SelectItem key={party.id} value={party.id} label={party.name}>
                  <ThirdPartySelectOption party={party} size={size} />
                </SelectItem>
              ))}
            </SelectList>
            {parties.length === 0 && (
              <Text size={2} color="faint" className={slots.empty()}>
                {t("thirdPartyMultiSelect.empty")}
              </Text>
            )}
          </div>
          {hasNext && !readOnly && (
            <Button
              variant="ghost"
              color="neutral"
              size={1}
              className={slots.more()}
              loading={isLoadingNext}
              onClick={() => {
                loadNext(pageSize);
              }}
            >
              {t("thirdPartyMultiSelect.loadMore")}
            </Button>
          )}
        </div>
      </SelectPopup>
    </Select>
  );

  const control = inline
    ? <div className={slots.root()}>{picker}</div>
    : (
        <div className={slots.root()}>
          {value.length > 0 && (
            <ul className={slots.selection()} aria-label={label}>
              {value.map((partyId) => {
                const party = partiesById.get(partyId) ?? { id: partyId, name: partyId };
                return (
                  <li key={partyId} className={slots.selected()}>
                    <ThirdPartyAvatar name={party.name} websiteUrl={party.websiteUrl} size={1} decorative />
                    {linked
                      ? (
                          <Link
                            size={size}
                            title={party.name}
                            className={slots.selectedName()}
                            to={thirdPartyHref(organizationId, partyId)}
                          >
                            {party.name}
                          </Link>
                        )
                      : (
                          <Text size={size} title={party.name} className={slots.selectedName()}>
                            {party.name}
                          </Text>
                        )}
                    {!readOnly && (
                      <IconButton
                        size={1}
                        variant="ghost"
                        color="neutral"
                        disabled={disabled}
                        className={slots.remove()}
                        aria-label={t("thirdPartyMultiSelect.remove", { name: party.name })}
                        onClick={() => {
                          onValueChange(value.filter(current => current !== partyId));
                        }}
                      >
                        <XIcon />
                      </IconButton>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
          {readOnly && value.length === 0 && (
            <Text size={size} color="faint">{t("thirdPartyMultiSelect.none")}</Text>
          )}
          {!readOnly && picker}
        </div>
      );

  if (!labeled) {
    return control;
  }

  return <Field label={label}>{control}</Field>;
}

function ThirdPartyInlineSelection({ parties }: { parties: readonly ThirdPartyOption[] }) {
  const { t } = useTranslation();
  const containerRef = useRef<HTMLSpanElement>(null);
  const partiesRef = useRef<HTMLSpanElement>(null);
  const [overflows, setOverflows] = useState(false);
  const multiple = parties.length > 1;
  // A single long name truncates: "1 selected" would say less than its start.
  const collapsed = multiple && overflows;
  const slots = thirdPartyMultiSelect({ multiple, collapsed });

  useLayoutEffect(() => {
    const container = containerRef.current;
    const content = partiesRef.current;
    if (container == null || content == null) {
      return;
    }

    const measure = () => {
      setOverflows(content.offsetWidth > container.clientWidth);
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(container);
    observer.observe(content);
    return () => {
      observer.disconnect();
    };
  }, []);

  return (
    <span ref={containerRef} className={slots.inlineSelection()}>
      {/* Stays mounted while collapsed so its width can be measured again. */}
      <span ref={partiesRef} className={slots.inlineParties()}>
        {parties.map(party => (
          <span key={party.id} className={slots.inlineParty()}>
            <ThirdPartyAvatar name={party.name} websiteUrl={party.websiteUrl} size={1} decorative />
            <span className={slots.partyName()}>{party.name}</span>
          </span>
        ))}
      </span>
      {collapsed && (
        <span className={slots.inlineCount()}>
          {t("thirdPartyMultiSelect.selectedCount", { count: parties.length })}
        </span>
      )}
    </span>
  );
}

function ThirdPartySelectOption({ party, size }: { party: ThirdPartyOption; size: 1 | 2 }) {
  const slots = thirdPartyMultiSelect({ size });

  return (
    <span className={slots.party()}>
      <ThirdPartyAvatar name={party.name} websiteUrl={party.websiteUrl} size={size} decorative />
      <span className={slots.partyName()}>{party.name}</span>
    </span>
  );
}

function sameParty(left: ThirdPartyOption | undefined, right: ThirdPartyOption): boolean {
  return left?.name === right.name && left.websiteUrl === right.websiteUrl;
}
