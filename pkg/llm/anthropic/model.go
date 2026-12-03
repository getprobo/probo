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

package anthropic

import (
	"slices"
	"strings"

	"go.probo.inc/probo/pkg/llm"
)

type (
	// modelProfile is what a Claude model takes in a request.
	modelProfile struct {
		// budget is thinking with budget_tokens.
		budget bool
		// adaptive is thinking where the model decides how much to think.
		adaptive bool
		// sampling is temperature and top_p.
		sampling bool
		// systemTurns is {"role":"system"} messages after a user turn.
		systemTurns bool
		efforts     []llm.Effort
	}
)

var (
	effortOrder = []llm.Effort{
		llm.EffortLow,
		llm.EffortMedium,
		llm.EffortHigh,
		llm.EffortXHigh,
		llm.EffortMax,
	}
)

// profileFor returns the profile of a model. Only models released before
// Claude 4.8, and Claude Sonnet 5 but not Sonnet 5.5, differ from the
// default, so the list
// does not grow: a Claude model it does not name is taken to be a current
// one, with adaptive thinking only, every effort level, system turns and
// no sampling parameters. A name
// without "claude-", such as a proxy alias, could be any model, so it
// keeps the old behaviour: a budget, sampling and effort as set.
func profileFor(model string) modelProfile {
	i := strings.Index(model, "claude-")
	if i < 0 {
		return modelProfile{budget: true, sampling: true, efforts: effortOrder}
	}

	// A prefix such as "anthropic/" or "us.anthropic." may come before it,
	// and gateways may write claude-sonnet-4.5 or claude-sonnet-4@20250514.
	model = strings.NewReplacer(".", "-", "@", "-").Replace(model[i:])

	hasPrefix := func(prefixes ...string) bool {
		return slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(model, p) })
	}

	switch {
	case hasPrefix("claude-opus-4-6", "claude-sonnet-4-6"):
		return modelProfile{
			budget:   true,
			adaptive: true,
			sampling: true,
			efforts:  []llm.Effort{llm.EffortLow, llm.EffortMedium, llm.EffortHigh, llm.EffortMax},
		}
	case hasPrefix("claude-opus-4-5"):
		return modelProfile{
			budget:   true,
			sampling: true,
			efforts:  []llm.Effort{llm.EffortLow, llm.EffortMedium, llm.EffortHigh},
		}
	case hasPrefix(
		"claude-3",
		"claude-opus-4-0", "claude-opus-4-1", "claude-opus-4-2025",
		"claude-sonnet-4-0", "claude-sonnet-4-2025", "claude-sonnet-4-5",
		"claude-haiku-4-5",
	), model == "claude-opus-4", model == "claude-sonnet-4":
		return modelProfile{budget: true, sampling: true}
	case hasPrefix("claude-opus-4-7", "claude-mythos-preview"),
		hasPrefix("claude-sonnet-5") && !hasPrefix("claude-sonnet-5-5"):
		return modelProfile{adaptive: true, efforts: effortOrder}
	default:
		return modelProfile{adaptive: true, systemTurns: true, efforts: effortOrder}
	}
}

// effort returns the highest level the model takes that is not above
// want, or "" when it takes none.
func (m modelProfile) effort(want llm.Effort) llm.Effort {
	for i := slices.Index(effortOrder, want); i >= 0; i-- {
		if slices.Contains(m.efforts, effortOrder[i]) {
			return effortOrder[i]
		}
	}

	return ""
}
