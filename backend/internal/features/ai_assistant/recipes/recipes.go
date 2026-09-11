// Package recipes provides curated, compiler-validated workflow templates for the most common
// automation requests.
//
// A recipe is used in two ways:
//   - as a structural hint injected in the prompt, so the model only has to fill real parameters;
//   - as a deterministic fallback when the model fails to produce a usable plan.
//
// Because the skeleton is written by hand against the registry, the topology of a matched recipe
// never contains an invented node type or an invalid connection.
package recipes

import (
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/plan"
	json "github.com/goccy/go-json"
)

// Recipe is a validated workflow template.
type Recipe struct {
	ID          string
	Title       string
	Summary     string
	Keywords    []string
	Requires    []string
	SubWorkflow []domain.SubWorkflowSpec
	Steps       []plan.Step
	Connections []plan.Connection
}

// Skeleton is the JSON representation injected in the prompt.
type Skeleton struct {
	Steps        []plan.Step              `json:"steps"`
	Connections  []plan.Connection        `json:"connections"`
	SubWorkflows []domain.SubWorkflowSpec `json:"subWorkflows,omitempty"`
}

// All returns every curated recipe in a deterministic order.
func All() []Recipe {
	return []Recipe{
		leadCaptureRecipe(),
		httpMonitorRecipe(),
		aiAgentRecipe(),
		multiAgentRecipe(),
		scheduledSyncRecipe(),
	}
}

// Match returns the best recipe for a prompt, or nil when no recipe is a confident fit.
//
// The match is deliberately conservative: it requires a minimum keyword score and every capability
// of the recipe to exist in the workspace, so a recipe can never degrade a request it does not fit.
func Match(prompt string, workspaceID string) *Recipe {
	normalized := normalizeText(prompt)
	if normalized == "" {
		return nil
	}

	bestScore := 0
	var best *Recipe

	all := All()
	for i := range all {
		recipe := &all[i]

		score := 0
		for _, keyword := range recipe.Keywords {
			normalizedKeyword := normalizeText(keyword)
			if normalizedKeyword == "" || !strings.Contains(normalized, normalizedKeyword) {
				continue
			}
			// Longer keywords are stronger signals than generic short ones.
			weight := len([]rune(normalizedKeyword))
			if weight > 12 {
				weight = 12
			}
			score += weight
		}

		if score < minMatchScore || score <= bestScore {
			continue
		}
		if !capabilitiesAvailable(recipe, workspaceID) {
			continue
		}

		bestScore = score
		best = recipe
	}

	return best
}

// minMatchScore is the accumulated keyword weight required to trust a recipe.
const minMatchScore = 14

func capabilitiesAvailable(recipe *Recipe, workspaceID string) bool {
	for _, requirement := range recipe.Requires {
		if _, ok := plan.ResolveCapability(requirement, workspaceID); !ok {
			return false
		}
	}
	return true
}

// JSON renders the recipe skeleton for prompt injection.
func (r Recipe) JSON() string {
	skeleton := Skeleton{
		Steps:        r.Steps,
		Connections:  r.Connections,
		SubWorkflows: r.SubWorkflow,
	}
	encoded, err := json.MarshalIndent(skeleton, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

// Draft converts the recipe into a plan draft, used as the deterministic fallback.
func (r Recipe) Draft() *plan.Draft {
	return &plan.Draft{
		Thinking:     "Estrutura baseada numa receita validada do Autoyetu.",
		Explanation:  r.Summary,
		SubWorkflows: r.SubWorkflow,
		Steps:        r.Steps,
		Connections:  r.Connections,
	}
}

func normalizeText(value string) string {
	value = strings.ToLower(value)

	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "ã", "a", "â", "a", "ä", "a",
		"é", "e", "è", "e", "ê", "e",
		"í", "i", "ì", "i", "î", "i",
		"ó", "o", "ò", "o", "õ", "o", "ô", "o",
		"ú", "u", "ù", "u", "û", "u",
		"ç", "c", "ñ", "n",
	)
	value = replacer.Replace(value)

	return strings.Join(strings.Fields(value), " ")
}

// Describe renders a one-line summary for logs and diagnostics.
func (r Recipe) Describe() string {
	return r.ID + ": " + r.Summary
}

// CapabilityAvailable is exposed for recipe authors to validate their own requirements.
func CapabilityAvailable(capability string, workspaceID string) bool {
	_, ok := plan.ResolveCapability(capability, workspaceID)
	return ok
}
