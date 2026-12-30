package core

import (
	"fmt"
	"strings"
)

// StatsFrom snapshots an independently filtered and grouped reverse query.
// An ungrouped scalar request must select exactly one measure.
func (q *SelectQuery) StatsFrom(relation, alias string, child *SelectQuery, scalar bool, operation *QueryOperation) error {
	if child == nil || strings.TrimSpace(alias) == "" || strings.HasPrefix(alias, "_") {
		return fmt.Errorf("statsFrom requires a child and a non-reserved alias")
	}
	for _, existing := range q.RelationAggregates {
		if existing.Alias == alias {
			return fmt.Errorf("duplicate statsFrom alias %q", alias)
		}
	}
	snapshot := child.Clone()
	for i, measure := range snapshot.Aggregates {
		if measure != nil {
			copy := *measure
			snapshot.Aggregates[i] = &copy
		}
	}
	if len(snapshot.Aggregates) == 0 {
		snapshot.CountField("id", alias)
	}
	aggregate := NewRelationAggregate(relation, alias, snapshot, scalar)
	aggregate.Operation = operation.Clone()
	aggregate.StatsFrom = true
	if _, err := aggregate.StatsGroups(); err != nil {
		return err
	}
	q.RelationAggregates = append(q.RelationAggregates, aggregate)
	return nil
}

// StatsGroups resolves column aliases before adding the internal owner key.
func (a *RelationAggregate) StatsGroups() (map[string]string, error) {
	q := a.Query
	if q == nil || len(q.Relations)+len(q.RelationAggregates)+len(q.ChildEnhancements) != 0 ||
		len(q.ObjectGroupBys)+len(q.RawProjections)+len(q.DynamicProperties) != 0 || q.RawSql != nil ||
		q.PartitionBy != nil || q.IDSetPagination != nil || q.StreamConfig != nil || q.ContinuousPageFetch != nil {
		return nil, fmt.Errorf("statsFrom requires a flat child aggregate query")
	}
	if a.SingleResult && (len(q.GroupBy) != 0 || len(q.Aggregates) != 1) {
		return nil, fmt.Errorf("scalar statsFrom requires one ungrouped measure")
	}
	names := make(map[string]string, len(q.GroupBy))
	for _, field := range q.GroupBy {
		if _, exists := names[field]; exists {
			return nil, fmt.Errorf("duplicate statsFrom group")
		}
		names[field] = field
	}
	projected := make(map[string]bool)
	for _, item := range q.ExprProjection {
		if item == nil || item.Expr == nil || item.Expr.Type != ExprTypeColumn || names[item.Expr.Column] == "" {
			return nil, fmt.Errorf("statsFrom accepts only group aliases and measures")
		}
		if projected[item.Expr.Column] {
			return nil, fmt.Errorf("duplicate statsFrom group alias")
		}
		projected[item.Expr.Column] = true
		names[item.Expr.Column] = item.Alias
	}
	seen := map[string]bool{}
	check := func(alias string) bool {
		if strings.TrimSpace(alias) == "" || strings.HasPrefix(alias, "__teaql_") || seen[alias] {
			return false
		}
		seen[alias] = true
		return true
	}
	for _, alias := range names {
		if !check(alias) {
			return nil, fmt.Errorf("invalid or duplicate statsFrom group alias")
		}
	}
	for _, measure := range q.Aggregates {
		if measure == nil || !check(measure.Alias) {
			return nil, fmt.Errorf("invalid or duplicate statsFrom measure alias")
		}
	}
	return names, nil
}
