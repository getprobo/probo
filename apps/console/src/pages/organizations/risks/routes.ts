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

import { lazy } from "@probo/react-lazy";
import type { AppRoute } from "@probo/routes";
import { Fragment } from "react";
import { redirect } from "react-router";

import { RiskAnalysisDiagramsPageSkeleton } from "./risk-analyses/diagrams/RiskAnalysisDiagramsPageSkeleton";
import { RiskAnalysesPageSkeleton } from "./risk-analyses/RiskAnalysesPageSkeleton";
import { RiskAnalysisDetailLayoutSkeleton } from "./risk-analyses/RiskAnalysisDetailLayoutSkeleton";
import { RiskDetailLayoutSkeleton } from "./RiskDetailLayoutSkeleton";
import { RisksPageSkeleton } from "./RisksPageSkeleton";
import { RiskTabSkeleton } from "./RiskTabSkeleton";

export const riskRoutes = [
  {
    path: "risk-analyses",
    Fallback: RiskAnalysesPageSkeleton,
    Component: lazy(
      () =>
        import("./risk-analyses/RiskAnalysesPageLoader"),
    ),
  },
  {
    path: "risks",
    Fallback: RisksPageSkeleton,
    Component: lazy(() => import("./RisksPageLoader")),
  },
  {
    path: "risk-assessments",
    loader: () => {
      // eslint-disable-next-line
      throw redirect("../risk-analyses");
    },
    Component: Fragment,
  },
  {
    path: "risks/:riskId",
    Fallback: RiskDetailLayoutSkeleton,
    Component: lazy(() => import("./RiskDetailLayoutLoader")),
    children: [
      {
        path: "",
        loader: () => {
          // eslint-disable-next-line
          throw redirect("mitigations");
        },
        Component: Fragment,
      },
      {
        path: "mitigations",
        Fallback: RiskTabSkeleton,
        Component: lazy(
          () => import("./treatment-plans/RiskTreatmentPlansPageLoader"),
        ),
      },
      {
        path: "internal-controls",
        Fallback: RiskTabSkeleton,
        Component: lazy(() => import("./internal-controls/RiskInternalControlsPageLoader")),
      },
      {
        path: "documents",
        Fallback: RiskTabSkeleton,
        Component: lazy(() => import("./documents/RiskDocumentsPageLoader")),
      },
      {
        path: "controls",
        Fallback: RiskTabSkeleton,
        Component: lazy(() => import("./controls/RiskControlsPageLoader")),
      },
      {
        path: "obligations",
        Fallback: RiskTabSkeleton,
        Component: lazy(() => import("./obligations/RiskObligationsPageLoader")),
      },
      {
        path: "scenarios",
        Fallback: RiskTabSkeleton,
        Component: lazy(() => import("./scenarios/RiskScenariosPageLoader")),
      },
      {
        path: "overview",
        Fallback: RiskTabSkeleton,
        Component: lazy(() => import("./overview/RiskOverviewPageLoader")),
      },
    ],
  },
  {
    path: "risk-analyses/:riskAnalysisId",
    Fallback: RiskAnalysisDetailLayoutSkeleton,
    Component: lazy(
      () =>
        import("./risk-analyses/RiskAnalysisDetailLayoutLoader"),
    ),
    children: [
      {
        path: "",
        loader: () => {
          // eslint-disable-next-line
          throw redirect("mitigations");
        },
        Component: Fragment,
      },
      {
        path: "mitigations",
        Fallback: RiskTabSkeleton,
        Component: lazy(
          () =>
            import("./risk-analyses/treatment-plans/RiskAnalysisTreatmentPlansPageLoader"),
        ),
      },
      {
        path: "diagrams",
        Fallback: RiskAnalysisDiagramsPageSkeleton,
        Component: lazy(
          () =>
            import("./risk-analyses/diagrams/RiskAnalysisDiagramsPageLoader"),
        ),
      },
    ],
  },
  {
    path: "risk-assessments/:riskAssessmentId",
    loader: ({ params }) => {
      // eslint-disable-next-line
      throw redirect(`../risk-analyses/${params.riskAssessmentId}/mitigations`);
    },
    Component: Fragment,
  },
] satisfies AppRoute[];
