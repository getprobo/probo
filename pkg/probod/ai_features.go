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

package probod

import (
	"go.probo.inc/probo/pkg/cookiebanner"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/llm"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/thirdparty"
)

// aiFeatureCatalog reports which AI features this server provides and the
// model each one uses, for the organization AI settings.
func (impl *Implm) aiFeatureCatalog(
	vetter thirdparty.Vetter,
	evidenceDescriber LLMAgentConfig,
	evidenceDescriberClient *llm.Client,
	trackerMapping cookiebanner.TrackerMappingAgentConfig,
) probo.AiFeatureCatalog {
	catalog := probo.AiFeatureCatalog{}

	if _, disabled := vetter.(thirdparty.DisabledVetter); !disabled {
		catalog[coredata.AiFeatureThirdPartyVetting] = probo.AiFeatureAvailability{
			Available: true,
			Model:     impl.cfg.Agents.ResolveAgent(impl.cfg.Agents.ThirdPartyVetter).ModelName,
		}
	}

	if evidenceDescriberClient != nil {
		catalog[coredata.AiFeatureEvidenceDescription] = probo.AiFeatureAvailability{
			Available: true,
			Model:     evidenceDescriber.ModelName,
		}
	}

	if impl.cfg.Slackbot.Enabled {
		catalog[coredata.AiFeatureSlackAssistant] = probo.AiFeatureAvailability{
			Available: true,
			Model:     impl.cfg.Agents.ResolveAgent(impl.cfg.Agents.Slackbot).ModelName,
		}
	}

	if trackerMapping.LLMClient != nil {
		catalog[coredata.AiFeatureCookieTrackerMapping] = probo.AiFeatureAvailability{
			Available: true,
			Model:     trackerMapping.Model,
		}
	}

	return catalog
}
