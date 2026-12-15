package sql

import (
	"fmt"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"strings"
	"time"
)

type DatabaseKind int

const (
	DatabaseKindPostgreSQL DatabaseKind = iota
	DatabaseKindSQLite
	DatabaseKindMySQL
)

func (kind DatabaseKind) String() string {
	switch kind {
	case DatabaseKindPostgreSQL:
		return "postgresql"
	case DatabaseKindSQLite:
		return "sqlite"
	case DatabaseKindMySQL:
		return "mysql"
	default:
		return "unknown"
	}
}

type CompiledQuery struct {
	Sql                  string
	Params               []core.Value
	Comment              *string
	ParameterLogPolicies []string
	GeneratedSQL         bool
	// Decimal result aliases are compiler-owned type hints for SQLite aggregate
	// expressions, whose driver metadata does not retain the source column type.
	ExactDecimalResultAliases map[string]bool
	// SQLite stores model booleans as INTEGER. These compiler-owned hints
	// restore only typed results, never an arbitrary integer/count alias.
	BooleanResultAliases map[string]bool
	// Compilation-owned intent provenance, not execution params or wire data.
	intentOperands []intentOperand
}

type intentOperand struct {
	value  core.Value
	policy string
}

func (q *CompiledQuery) SqlWithComment() string {
	if q.Comment != nil && *q.Comment != "" {
		escaped := strings.ReplaceAll(*q.Comment, "*/", "* /")
		return fmt.Sprintf("/* %s */ %s", escaped, q.Sql)
	}
	return q.Sql
}

func (q *CompiledQuery) DebugSql(kind DatabaseKind) string {
	sql := q.SqlWithComment()
	switch kind {
	case DatabaseKindPostgreSQL:
		return replacePostgresPlaceholders(sql, q.Params)
	case DatabaseKindSQLite:
		return replacePositionalPlaceholders(sql, q.Params, kind)
	case DatabaseKindMySQL:
		return replacePositionalPlaceholders(sql, q.Params, kind)
	default:
		return sql
	}
}

func replacePostgresPlaceholders(sql string, params []core.Value, render ...func(int) string) string {
	var output strings.Builder
	output.Grow(len(sql))
	state := scanSQL
	chars := []rune(sql)
	for i := 0; i < len(chars); i++ {
		ch := chars[i]
		if state == scanSQL && ch == '\'' {
			output.WriteRune(ch)
			state = scanSingleQuote
			continue
		}
		if state == scanSQL && ch == '"' {
			output.WriteRune(ch)
			state = scanDoubleQuote
			continue
		}
		if state == scanSQL && ch == '`' {
			output.WriteRune(ch)
			state = scanBacktick
			continue
		}
		if state == scanBacktick {
			output.WriteRune(ch)
			if ch == '`' && i+1 < len(chars) && chars[i+1] == '`' {
				output.WriteRune('`')
				i++
				continue
			}
			if ch == '`' {
				state = scanSQL
			}
			continue
		}
		if state == scanSQL && ch == '-' && i+1 < len(chars) && chars[i+1] == '-' {
			output.WriteString("--")
			i++
			state = scanLineComment
			continue
		}
		if state == scanSQL && ch == '/' && i+1 < len(chars) && chars[i+1] == '*' {
			output.WriteString("/*")
			i++
			state = scanBlockComment
			continue
		}
		if state == scanSingleQuote {
			output.WriteRune(ch)
			if ch == '\'' && i+1 < len(chars) && chars[i+1] == '\'' {
				output.WriteRune('\'')
				i++
				continue
			}
			if ch == '\'' {
				state = scanSQL
			}
			continue
		}
		if state == scanDoubleQuote {
			output.WriteRune(ch)
			if ch == '"' && i+1 < len(chars) && chars[i+1] == '"' {
				output.WriteRune('"')
				i++
				continue
			}
			if ch == '"' {
				state = scanSQL
			}
			continue
		}
		if state == scanLineComment {
			output.WriteRune(ch)
			if ch == '\n' || ch == '\r' {
				state = scanSQL
			}
			continue
		}
		if state == scanBlockComment {
			output.WriteRune(ch)
			if ch == '*' && i+1 < len(chars) && chars[i+1] == '/' {
				output.WriteRune('/')
				i++
				state = scanSQL
			}
			continue
		}
		if ch == '$' && i+1 < len(chars) && chars[i+1] >= '0' && chars[i+1] <= '9' {
			idxStr := ""
			j := i + 1
			for j < len(chars) && chars[j] >= '0' && chars[j] <= '9' {
				idxStr += string(chars[j])
				j++
			}
			var index int
			fmt.Sscanf(idxStr, "%d", &index)
			if len(render) > 0 {
				output.WriteString(render[0](index - 1))
				i = j - 1
				continue
			}
			if index > 0 && index-1 < len(params) {
				output.WriteString(sqlLiteral(params[index-1], DatabaseKindPostgreSQL))
				i = j - 1
				continue
			}
			output.WriteRune('$')
			output.WriteString(idxStr)
			i = j - 1
			continue
		}
		output.WriteRune(ch)
	}
	if len(render) > 0 && state != scanSQL && state != scanLineComment {
		render[0](-1)
	}
	return output.String()
}

func replacePositionalPlaceholders(sql string, params []core.Value, kind DatabaseKind, render ...func(int) string) string {
	var output strings.Builder
	output.Grow(len(sql))

	state := scanSQL
	chars := []rune(sql)
	paramIdx := 0

	for i := 0; i < len(chars); i++ {
		ch := chars[i]

		if state == scanSQL && ch == '\'' {
			output.WriteRune(ch)
			state = scanSingleQuote
			continue
		}
		if state == scanSQL && ch == '"' {
			output.WriteRune(ch)
			state = scanDoubleQuote
			continue
		}
		if state == scanSQL && ch == '`' {
			output.WriteRune(ch)
			state = scanBacktick
			continue
		}
		if state == scanBacktick {
			output.WriteRune(ch)
			if ch == '`' && i+1 < len(chars) && chars[i+1] == '`' {
				output.WriteRune('`')
				i++
				continue
			}
			if ch == '`' {
				state = scanSQL
			}
			continue
		}
		if state == scanSQL && ch == '-' && i+1 < len(chars) && chars[i+1] == '-' {
			output.WriteString("--")
			i++
			state = scanLineComment
			continue
		}
		if state == scanSQL && ch == '/' && i+1 < len(chars) && chars[i+1] == '*' {
			output.WriteString("/*")
			i++
			state = scanBlockComment
			continue
		}
		if state == scanSingleQuote {
			output.WriteRune(ch)
			if ch == '\'' && i+1 < len(chars) && chars[i+1] == '\'' {
				output.WriteRune('\'')
				i++
				continue
			}
			if ch == '\'' {
				state = scanSQL
			}
			continue
		}
		if state == scanDoubleQuote {
			output.WriteRune(ch)
			if ch == '"' && i+1 < len(chars) && chars[i+1] == '"' {
				output.WriteRune('"')
				i++
				continue
			}
			if ch == '"' {
				state = scanSQL
			}
			continue
		}
		if state == scanLineComment {
			output.WriteRune(ch)
			if ch == '\n' || ch == '\r' {
				state = scanSQL
			}
			continue
		}
		if state == scanBlockComment {
			output.WriteRune(ch)
			if ch == '*' && i+1 < len(chars) && chars[i+1] == '/' {
				output.WriteRune('/')
				i++
				state = scanSQL
			}
			continue
		}
		if ch == '?' {
			if len(render) > 0 {
				output.WriteString(render[0](paramIdx))
				paramIdx++
				continue
			}
			if paramIdx >= len(params) {
				output.WriteRune(ch)
				continue
			}
			output.WriteString(sqlLiteral(params[paramIdx], kind))
			paramIdx++
			continue
		}
		output.WriteRune(ch)
	}
	if len(render) > 0 && state != scanSQL && state != scanLineComment {
		render[0](-1)
	}
	return output.String()
}

type sqlScanState uint8

const (
	scanSQL sqlScanState = iota
	scanSingleQuote
	scanDoubleQuote
	scanBacktick
	scanLineComment
	scanBlockComment
)

func sqlLiteral(value core.Value, kind DatabaseKind) string {
	if value.V == nil {
		return "NULL"
	}
	switch v := value.V.(type) {
	case core.DataType:
		return "NULL"
	case bool:
		if v {
			return "TRUE"
		}
		return "FALSE"
	case int64:
		return fmt.Sprintf("%d", v)
	case uint64:
		return fmt.Sprintf("%d", v)
	case float64:
		return fmt.Sprintf("%f", v)
	case decimal.Decimal:
		if kind == DatabaseKindSQLite {
			if v.Exponent() < 0 {
				return quotedSqlString(v.StringFixed(-v.Exponent()))
			}
			return quotedSqlString(v.String())
		}
		return v.String()
	case string:
		return quotedSqlString(v)
	case time.Time:
		date := quotedSqlString(v.UTC().Format("2006-01-02"))
		if kind == DatabaseKindPostgreSQL {
			return "DATE " + date
		}
		if kind == DatabaseKindMySQL {
			return "CAST(" + date + " AS DATE)"
		}
		return date
	case core.Timestamp:
		if kind == DatabaseKindSQLite {
			return fmt.Sprintf("%d", v)
		}
		instant := v.ToTime().UTC()
		if kind == DatabaseKindPostgreSQL {
			return "TIMESTAMPTZ " + quotedSqlString(instant.Format("2006-01-02 15:04:05.000Z"))
		}
		return "CAST(" + quotedSqlString(instant.Format("2006-01-02 15:04:05.000")) + " AS DATETIME(3))"
	case core.TimeOfDay:
		text := quotedSqlString(v.String())
		if kind == DatabaseKindPostgreSQL {
			return "TIME " + text
		}
		if kind == DatabaseKindMySQL {
			return "CAST(" + text + " AS TIME(6))"
		}
		return text
	case []core.Value:
		var strs []string
		for _, item := range v {
			strs = append(strs, sqlLiteral(item, kind))
		}
		joined := strings.Join(strs, ", ")
		if kind == DatabaseKindPostgreSQL {
			return fmt.Sprintf("ARRAY[%s]", joined)
		}
		return fmt.Sprintf("(%s)", joined)
	case core.Record:
		b := core.ValueToJson(value)
		return quotedSqlString(fmt.Sprintf("%v", b)) // Just string representation for now, or json encoding
	default:
		// Attempt Date/Timestamp/Json mapping based on how core implements them
		// This requires some introspection, but since value.V is 'any', we can try a json marshal fallback
		return quotedSqlString(fmt.Sprintf("%v", v))
	}
}

func quotedSqlString(value string) string {
	return fmt.Sprintf("'%s'", strings.ReplaceAll(value, "'", "''"))
}

type SqlCompileError struct {
	Message string
	Cause   error
}

func (e *SqlCompileError) Error() string {
	return e.Message
}

func (e *SqlCompileError) Unwrap() error { return e.Cause }

func ErrMutationVersion(err error) *SqlCompileError {
	return &SqlCompileError{Message: err.Error(), Cause: err}
}

func ErrUnknownEntity(entity string) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("unknown entity: %s", entity)}
}

func ErrUnknownField(field string) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("unknown field: %s", field)}
}

func ErrEmptyInList() *SqlCompileError {
	return &SqlCompileError{Message: "IN requires at least one value"}
}

func ErrMissingIdProperty(entity string) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("entity %s has no id property", entity)}
}

func ErrMissingVersionProperty(entity string) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("entity %s has no version property", entity)}
}

func ErrEmptyMutation(kind string) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("%s requires at least one writable field", kind)}
}

func ErrInvalidRecoverVersion(version int64) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("recover requires a negative version, got %d", version)}
}

func ErrUnsupportedSchemaType(dataType core.DataType) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("unsupported schema type: %v", dataType)}
}

func ErrInvalidFunctionArguments(message string) *SqlCompileError {
	return &SqlCompileError{Message: message}
}

func ErrInvalidSubQueryOperator(operator string) *SqlCompileError {
	return &SqlCompileError{Message: fmt.Sprintf("subquery does not support operator: %s", operator)}
}
