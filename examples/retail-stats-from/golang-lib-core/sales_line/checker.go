package sales_line

import (
	"github.com/teaql/teaql-golang/runtime"
)

type SalesLineCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *SalesLine, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopSalesLineChecker struct{}

func (c *NoopSalesLineChecker) CheckAndFix(context *runtime.UserContext, entity *SalesLine, status any, location any, results any) {}
func (c *NoopSalesLineChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopSalesLineChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopSalesLineChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopSalesLineChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type SalesLineChecker struct {
	logic SalesLineCheckerLogic
}

func NewSalesLineChecker(logic SalesLineCheckerLogic) *SalesLineChecker {
	return &SalesLineChecker{
		logic: logic,
	}
}

func (c *SalesLineChecker) CheckAndFixTyped(context *runtime.UserContext, entity *SalesLine, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
