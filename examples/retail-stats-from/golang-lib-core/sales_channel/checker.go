package sales_channel

import (
	"github.com/teaql/teaql-golang/runtime"
)

type SalesChannelCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *SalesChannel, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopSalesChannelChecker struct{}

func (c *NoopSalesChannelChecker) CheckAndFix(context *runtime.UserContext, entity *SalesChannel, status any, location any, results any) {}
func (c *NoopSalesChannelChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopSalesChannelChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopSalesChannelChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopSalesChannelChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type SalesChannelChecker struct {
	logic SalesChannelCheckerLogic
}

func NewSalesChannelChecker(logic SalesChannelCheckerLogic) *SalesChannelChecker {
	return &SalesChannelChecker{
		logic: logic,
	}
}

func (c *SalesChannelChecker) CheckAndFixTyped(context *runtime.UserContext, entity *SalesChannel, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
