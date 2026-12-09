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
  Button,
  Dialog,
  DialogPopup,
  DialogTitle,
  Field,
  Label,
  Toggle,
} from "@probo/ui";
import { Select } from "@probo/ui/src/v2/Select/Select";
import { SelectPopup } from "@probo/ui/src/v2/Select/SelectPopup";
import { SelectItem as SelectOption } from "@probo/ui/src/v2/Select/SelectItem";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { graphql } from "relay-runtime";

import type { CreateSigningConfigDialog_createMutation } from "#/__generated__/core/CreateSigningConfigDialog_createMutation.graphql";
import { useMutation } from "#/lib/relay/useMutation";

const createSigningConfigMutation = graphql`
  mutation CreateSigningConfigDialog_createMutation(
    $input: CreateDocumentSigningConfigInput!
  ) {
    createDocumentSigningConfig(input: $input) {
      documentSigningConfig {
        id
        publishableKey
        state
        mode
        kind
        reacceptancePolicy
      }
    }
  }
`;

type Kind = "TERMS_OF_SERVICE" | "ACCEPTABLE_USE_POLICY" | "OTHER";
type ReacceptancePolicy = "ON_MAJOR" | "ON_ANY" | "NEVER";

export function CreateSigningConfigDialog(props: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  documentId: string;
  onSuccess: () => void;
}) {
  const { open, onOpenChange, documentId, onSuccess } = props;
  const { t } = useTranslation();

  const [kind, setKind] = useState<Kind>("TERMS_OF_SERVICE");
  const [reacceptancePolicy, setReacceptancePolicy] =
    useState<ReacceptancePolicy>("ON_MAJOR");
  const [testMode, setTestMode] = useState(false);

  const [createDocumentSigningConfig, isCreating] =
    useMutation<CreateSigningConfigDialog_createMutation>(
      createSigningConfigMutation,
    );

  const handleSubmit = () => {
    createDocumentSigningConfig({
      variables: {
        input: {
          documentId,
          kind,
          reacceptancePolicy,
          mode: testMode ? "TEST" : "LIVE",
        },
      },
      successMessage: t("signingConfigs.messages.created"),
      onCompleted() {
        onOpenChange(false);
        onSuccess();
      },
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPopup>
        <DialogTitle>{t("signingConfigs.createDialog.title")}</DialogTitle>

        <div className="mt-4 space-y-4">
          <Field>
            <Label>{t("signingConfigs.fields.kind")}</Label>
            <Select
              value={kind}
              onValueChange={(v) => setKind(v as Kind)}
            >
              <SelectPopup>
                <SelectOption value="TERMS_OF_SERVICE">
                  {t("signingConfigs.kind.termsOfService")}
                </SelectOption>
                <SelectOption value="ACCEPTABLE_USE_POLICY">
                  {t("signingConfigs.kind.acceptableUsePolicy")}
                </SelectOption>
                <SelectOption value="OTHER">
                  {t("signingConfigs.kind.other")}
                </SelectOption>
              </SelectPopup>
            </Select>
          </Field>

          <Field>
            <Label>{t("signingConfigs.fields.reacceptancePolicy")}</Label>
            <Select
              value={reacceptancePolicy}
              onValueChange={(v) => setReacceptancePolicy(v as ReacceptancePolicy)}
            >
              <SelectPopup>
                <SelectOption value="ON_MAJOR">
                  {t("signingConfigs.reacceptancePolicy.onMajor")}
                </SelectOption>
                <SelectOption value="ON_ANY">
                  {t("signingConfigs.reacceptancePolicy.onAny")}
                </SelectOption>
                <SelectOption value="NEVER">
                  {t("signingConfigs.reacceptancePolicy.never")}
                </SelectOption>
              </SelectPopup>
            </Select>
          </Field>

          <div className="flex items-center gap-3">
            <Toggle
              checked={testMode}
              onChange={setTestMode}
            />
            <span className="text-sm text-txt-primary">
              {t("signingConfigs.fields.testMode")}
            </span>
          </div>
        </div>

        <div className="mt-6 flex justify-end gap-3">
          <Button
            variant="secondary"
            onClick={() => onOpenChange(false)}
          >
            {t("common.cancel")}
          </Button>
          <Button onClick={handleSubmit} disabled={isCreating}>
            {t("signingConfigs.createDialog.submit")}
          </Button>
        </div>
      </DialogPopup>
    </Dialog>
  );
}
