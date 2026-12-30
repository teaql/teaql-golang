package sales_region

import (
	"github.com/teaql/teaql-golang/runtime"
)

type SalesRegionCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *SalesRegion, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopSalesRegionChecker struct{}

func (c *NoopSalesRegionChecker) CheckAndFix(context *runtime.UserContext, entity *SalesRegion, status any, location any, results any) {}
func (c *NoopSalesRegionChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopSalesRegionChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopSalesRegionChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopSalesRegionChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type SalesRegionChecker struct {
	logic SalesRegionCheckerLogic
}

func NewSalesRegionChecker(logic SalesRegionCheckerLogic) *SalesRegionChecker {
	return &SalesRegionChecker{
		logic: logic,
	}
}

func (c *SalesRegionChecker) CheckAndFixTyped(context *runtime.UserContext, entity *SalesRegion, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
