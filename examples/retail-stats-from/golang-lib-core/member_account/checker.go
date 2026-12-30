package member_account

import (
	"github.com/teaql/teaql-golang/runtime"
)

type MemberAccountCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *MemberAccount, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopMemberAccountChecker struct{}

func (c *NoopMemberAccountChecker) CheckAndFix(context *runtime.UserContext, entity *MemberAccount, status any, location any, results any) {}
func (c *NoopMemberAccountChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopMemberAccountChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopMemberAccountChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopMemberAccountChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type MemberAccountChecker struct {
	logic MemberAccountCheckerLogic
}

func NewMemberAccountChecker(logic MemberAccountCheckerLogic) *MemberAccountChecker {
	return &MemberAccountChecker{
		logic: logic,
	}
}

func (c *MemberAccountChecker) CheckAndFixTyped(context *runtime.UserContext, entity *MemberAccount, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
