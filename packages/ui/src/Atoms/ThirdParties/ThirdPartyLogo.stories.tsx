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

import type { Meta, StoryObj } from "@storybook/react";

import { ThirdPartyLogo } from "./ThirdPartyLogo";

const meta = {
  title: "Atoms/ThirdParties/ThirdPartyLogo",
  component: ThirdPartyLogo,
  args: {
    height: 48,
    width: 48,
  },
} satisfies Meta<typeof ThirdPartyLogo>;

export default meta;
type Story = StoryObj<typeof meta>;

export const CalCom: Story = {
  args: {
    thirdParty: "CAL_COM",
  },
};

export const Calendly: Story = {
  args: {
    thirdParty: "CALENDLY",
  },
};

export const Attio: Story = {
  args: {
    thirdParty: "ATTIO",
  },
};

export const PlanetScale: Story = {
  args: {
    thirdParty: "PLANETSCALE",
  },
};

export const Front: Story = {
  args: {
    thirdParty: "FRONT",
  },
};

export const ElasticCloud: Story = {
  args: {
    thirdParty: "ELASTIC_CLOUD",
  },
};

export const Daytona: Story = {
  args: {
    thirdParty: "DAYTONA",
  },
};

export const UniFi: Story = {
  args: {
    thirdParty: "UNIFI",
  },
};

export const Bitwarden: Story = {
  args: {
    thirdParty: "BITWARDEN",
  },
};

export const Plain: Story = {
  args: {
    thirdParty: "PLAIN",
  },
};
