package parser

import (
	"errors"
	"fmt"
	"time"
)

// AgentQueryLimits are conservative structural limits, not a TSDB cost estimate.
type AgentQueryLimits struct {
	MaxBytes int
	MaxNodes int
	MaxRange time.Duration
}

// ValidateAgentQuery parses a generated query and rejects subqueries, dynamic
// range expressions and oversized selector ranges before remote execution.
func ValidateAgentQuery(input string, limits AgentQueryLimits) error {
	if limits.MaxBytes <= 0 || limits.MaxNodes <= 0 || limits.MaxRange <= 0 {
		return errors.New("agent query limits must be positive")
	}
	if len(input) > limits.MaxBytes {
		return errors.New("agent query exceeds byte limit")
	}
	expr, err := NewParser(Options{}).ParseExpr(input)
	if err != nil { return err }
	v := &agentQueryVisitor{limits: limits}
	return Walk(v, expr, nil)
}

type agentQueryVisitor struct {
	limits AgentQueryLimits
	nodes int
}

func (v *agentQueryVisitor) Visit(n Node, _ []Node) (Visitor, error) {
	if n == nil { return v, nil }
	v.nodes++
	if v.nodes > v.limits.MaxNodes { return nil, errors.New("agent query exceeds AST node limit") }
	switch e := n.(type) {
	case *SubqueryExpr:
		return nil, errors.New("agent query subqueries are not permitted")
	case *MatrixSelector:
		if e.RangeExpr != nil || e.Range <= 0 || e.Range > v.limits.MaxRange {
			return nil, fmt.Errorf("agent query selector range exceeds policy")
		}
	}
	return v, nil
}
