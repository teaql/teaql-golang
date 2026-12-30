package return_credit

import (
	"github.com/teaql/teaql-golang/runtime"
)

type ReturnCreditCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *ReturnCredit, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopReturnCreditChecker struct{}

func (c *NoopReturnCreditChecker) CheckAndFix(context *runtime.UserContext, entity *ReturnCredit, status any, location any, results any) {}
func (c *NoopReturnCreditChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopReturnCreditChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopReturnCreditChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopReturnCreditChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type ReturnCreditChecker struct {
	logic ReturnCreditCheckerLogic
}

func NewReturnCreditChecker(logic ReturnCreditCheckerLogic) *ReturnCreditChecker {
	return &ReturnCreditChecker{
		logic: logic,
	}
}

func (c *ReturnCreditChecker) CheckAndFixTyped(context *runtime.UserContext, entity *ReturnCredit, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
