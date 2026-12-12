package main

import (
	"fmt"

	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/catalog"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/rules"
)

func listGuides(args map[string]any) toolReply {
	useCase, _ := args["use_case"].(string)
	guides := catalog.Filter(useCase)
	truncated := false
	if maxTok := intFromArgs(args, "max_tokens"); maxTok > 0 {
		guides, truncated = catalog.ApplyTokenBudget(guides, maxTok)
	}
	summary := fmt.Sprintf("%d guides", len(guides))
	if truncated {
		summary += " (truncated to token budget)"
	}
	return replyFact("evident_output.guides.v1", summary, map[string]any{
		"guides":    guides,
		"truncated": truncated,
		"checksum":  catalog.Checksum(),
	})
}

func getGuidance(args map[string]any) toolReply {
	guides, missing := catalog.Get(guideIDs(args))
	truncated := false
	if maxTok := intFromArgs(args, "max_tokens"); maxTok > 0 {
		guides, truncated = catalog.ApplyTokenBudget(guides, maxTok)
	}
	summary := fmt.Sprintf("found=%d missing=%d", len(guides), len(missing))
	if truncated {
		summary += " truncated"
	}
	return replyFact("evident_output.guidance.v1", summary, map[string]any{
		"guides":    guides,
		"missing":   missing,
		"truncated": truncated,
	})
}

func explainRule(args map[string]any) toolReply {
	ruleID, _ := args["rule_id"].(string)
	if rule, ok := rules.Explain(ruleID); ok {
		return replyFact("evident_output.rule.v1", rule.Invariant, map[string]any{
			"rule": rule,
		})
	}
	if retired, ok := rules.RetiredRuleByID(ruleID); ok {
		return replyFact("evident_output.rule_retired.v1", retiredSummary(retired), map[string]any{
			"retired": retired,
		})
	}
	return replyError("unknown rule")
}

func retiredSummary(rule rules.RetiredRule) string {
	return fmt.Sprintf("%s was retired in %s: %s %s", rule.ID, rule.RetiredIn, rule.Why, rule.Instead)
}

func guideIDs(args map[string]any) []string {
	raw, _ := args["ids"].([]any)
	ids := make([]string, 0, len(raw))
	for _, item := range raw {
		id, ok := item.(string)
		if !ok {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}
