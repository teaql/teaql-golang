package sales_order

import (
	"github.com/teaql/teaql-golang/runtime"
)

type SalesOrderCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *SalesOrder, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopSalesOrderChecker struct{}

func (c *NoopSalesOrderChecker) CheckAndFix(context *runtime.UserContext, entity *SalesOrder, status any, location any, results any) {}
func (c *NoopSalesOrderChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopSalesOrderChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopSalesOrderChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopSalesOrderChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type SalesOrderChecker struct {
	logic SalesOrderCheckerLogic
}

func NewSalesOrderChecker(logic SalesOrderCheckerLogic) *SalesOrderChecker {
	return &SalesOrderChecker{
		logic: logic,
	}
}

func (c *SalesOrderChecker) CheckAndFixTyped(context *runtime.UserContext, entity *SalesOrder, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
