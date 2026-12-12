package main

import (
	"fmt"

	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/catalog"
	"github.com/zachbornheimer/evident-output/mcp/v2/internal/agent/rules"
)

func listGuides(args map[string]any) toolReply {
	useCase, _ := args["use_case"].(string)
	guides := catalog.Filter(useCase)
	maxTok := intFromArgs(args, "max_tokens")
	truncated := false
	if maxTok > 0 {
		guides, truncated = catalog.ApplyTokenBudget(guides, maxTok)
	}
	text := fmt.Sprintf("%d guides", len(guides))
	if truncated {
		text += " (truncated to token budget)"
	}
	return replyFact("evident_output.guides.v1", text, map[string]any{
		"guides":    guides,
		"truncated": truncated,
		"checksum":  catalog.Checksum(),
	})
}

func getGuidance(args map[string]any) toolReply {
	var ids []string
	if raw, ok := args["ids"].([]any); ok {
		for _, v := range raw {
			if s, ok := v.(string); ok {
				ids = append(ids, s)
			}
		}
	}
	found, missing := catalog.Get(ids)
	maxTok := intFromArgs(args, "max_tokens")
	truncated := false
	if maxTok > 0 {
		found, truncated = catalog.ApplyTokenBudget(found, maxTok)
	}
	text := fmt.Sprintf("found=%d missing=%d", len(found), len(missing))
	if truncated {
		text += " truncated"
	}
	return replyFact("evident_output.guidance.v1", text, map[string]any{
		"guides":    found,
		"missing":   missing,
		"truncated": truncated,
	})
}

func explainRule(args map[string]any) toolReply {
	ruleID, _ := args["rule_id"].(string)
	if r, ok := rules.Explain(ruleID); ok {
		return replyFact("evident_output.rule.v1", r.Invariant, map[string]any{"rule": r})
	}
	if r, ok := rules.RetiredRuleByID(ruleID); ok {
		return replyFact("evident_output.rule_retired.v1", retiredRuleText(r), map[string]any{"retired": r})
	}
	return replyError("unknown rule")
}

func retiredRuleText(r rules.RetiredRule) string {
	return fmt.Sprintf("%s was retired in %s: %s %s", r.ID, r.RetiredIn, r.Why, r.Instead)
}
