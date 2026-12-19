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

import { ComplianceFrameworksSectionSkeleton } from "#/components/ComplianceFrameworks/ComplianceFrameworksSectionSkeleton";
import { ControlsSectionSkeleton } from "#/components/Controls/ControlsSectionSkeleton";
import { HeroSkeleton } from "#/components/Hero/HeroSkeleton";
import { RecentUpdatesSectionSkeleton } from "#/components/RecentUpdates/RecentUpdatesSectionSkeleton";
import { SecurityCommitmentsSectionSkeleton } from "#/components/SecurityCommitments/SecurityCommitmentsSectionSkeleton";
import { TrustedBySectionSkeleton } from "#/components/TrustedBy/TrustedBySectionSkeleton";

export function HomePageSkeleton() {
  return (
    <>
      <HeroSkeleton />
      <div className="flex w-full flex-col items-center px-8 max-md:px-4">
        <div className="flex w-full max-w-5xl flex-col">
          <div className="grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)] items-start gap-8 max-lg:grid-cols-1 max-lg:gap-0">
            <ComplianceFrameworksSectionSkeleton />
            <ControlsSectionSkeleton />
          </div>
          <SecurityCommitmentsSectionSkeleton />
          <TrustedBySectionSkeleton />
          <RecentUpdatesSectionSkeleton />
        </div>
      </div>
    </>
  );
}
