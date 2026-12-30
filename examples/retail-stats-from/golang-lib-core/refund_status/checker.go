package refund_status

import (
	"github.com/teaql/teaql-golang/runtime"
)

type RefundStatusCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *RefundStatus, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopRefundStatusChecker struct{}

func (c *NoopRefundStatusChecker) CheckAndFix(context *runtime.UserContext, entity *RefundStatus, status any, location any, results any) {}
func (c *NoopRefundStatusChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopRefundStatusChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopRefundStatusChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopRefundStatusChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type RefundStatusChecker struct {
	logic RefundStatusCheckerLogic
}

func NewRefundStatusChecker(logic RefundStatusCheckerLogic) *RefundStatusChecker {
	return &RefundStatusChecker{
		logic: logic,
	}
}

func (c *RefundStatusChecker) CheckAndFixTyped(context *runtime.UserContext, entity *RefundStatus, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
