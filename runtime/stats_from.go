package runtime

import (
	"fmt"

	"github.com/teaql/teaql-golang/core"
)

func (s *RuntimeDataService) validateStatsFrom(query *core.SelectQuery, owner *core.EntityDescriptor) error {
	for _, item := range query.RelationAggregates {
		if !item.StatsFrom {
			continue
		}
		relation := owner.RelationByName(item.RelationName)
		if relation == nil || !relation.IsMany || item.Query == nil || relation.TargetEntity != item.Query.Entity {
			return fmt.Errorf("statsFrom requires a matching reverse collection")
		}
		if len(query.Aggregates)+len(query.GroupBy)+len(query.ObjectGroupBys) > 0 {
			return fmt.Errorf("statsFrom requires parent entities")
		}
		if owner.PropertyByName(item.Alias) != nil || owner.RelationByName(item.Alias) != nil {
			return fmt.Errorf("statsFrom alias conflicts with parent property %q", item.Alias)
		}
		for _, property := range owner.Properties {
			if property.ColName == item.Alias {
				return fmt.Errorf("statsFrom alias conflicts with a parent column")
			}
		}
		for _, projections := range [][]*core.RawSqlProjection{query.RawProjections, query.DynamicProperties} {
			for _, projected := range projections {
				if projected.PropertyName == item.Alias {
					return fmt.Errorf("statsFrom alias conflicts with parent projection")
				}
			}
		}
		for _, other := range query.RelationAggregates {
			if other != item && other.Alias == item.Alias {
				return fmt.Errorf("duplicate statsFrom alias")
			}
		}
		for _, projected := range query.ExprProjection {
			if projected.Alias == item.Alias {
				return fmt.Errorf("statsFrom alias conflicts with parent projection")
			}
		}
		child := s.metadata.Entity(relation.TargetEntity)
		if child == nil {
			return fmt.Errorf("unknown statsFrom entity %s", relation.TargetEntity)
		}
		fields, err := item.StatsGroups()
		if err != nil {
			return err
		}
		fields[relation.ForKey] = relation.ForKey
		for field := range fields {
			prop := child.PropertyByName(field)
			if prop == nil {
				return fmt.Errorf("unknown statsFrom field %q", field)
			}
			for _, measure := range item.Query.Aggregates {
				if measure.Alias == field || measure.Alias == prop.ColName {
					return fmt.Errorf("statsFrom measure alias conflicts with a grouped column")
				}
			}
		}
	}
	return nil
}

// The SQL provider already grouped and paged the rows. Only route each group to
// its parent and retain the requested names, without exposing assembly columns.
func attachStatsRows(parents, rows []core.Record, relation *core.RelationDescriptor, item *core.RelationAggregate, keys []core.Value, child *core.EntityDescriptor) error {
	fields, err := item.StatsGroups()
	if err != nil {
		return err
	}
	buckets := make(map[string][]core.Value, len(parents))
	for _, row := range rows {
		owner, ok := row[relation.ForKey]
		if !ok {
			return fmt.Errorf("missing statsFrom ownership key")
		}
		result := make(core.Record, len(fields)+len(item.Query.Aggregates))
		for field, alias := range fields {
			value, present := row[child.PropertyByName(field).ColName]
			if !present {
				return fmt.Errorf("missing statsFrom group column")
			}
			result[alias] = value
		}
		for _, measure := range item.Query.Aggregates {
			value, present := row[measure.Alias]
			if !present {
				return fmt.Errorf("missing statsFrom measure")
			}
			result[measure.Alias] = value
		}
		key := relationKey(owner)
		buckets[key] = append(buckets[key], core.ValObject(result))
	}
	for i, parent := range parents {
		groups := buckets[relationKey(keys[i])]
		if groups == nil {
			groups = []core.Value{}
		}
		parent[item.Alias] = core.ValList(groups)
	}
	return nil
}
