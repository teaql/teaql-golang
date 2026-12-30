package retail_group

import (
	"github.com/teaql/teaql-golang/runtime"
)

type RetailGroupCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *RetailGroup, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopRetailGroupChecker struct{}

func (c *NoopRetailGroupChecker) CheckAndFix(context *runtime.UserContext, entity *RetailGroup, status any, location any, results any) {}
func (c *NoopRetailGroupChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopRetailGroupChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopRetailGroupChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopRetailGroupChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type RetailGroupChecker struct {
	logic RetailGroupCheckerLogic
}

func NewRetailGroupChecker(logic RetailGroupCheckerLogic) *RetailGroupChecker {
	return &RetailGroupChecker{
		logic: logic,
	}
}

func (c *RetailGroupChecker) CheckAndFixTyped(context *runtime.UserContext, entity *RetailGroup, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
