package retail_store

import (
	"github.com/teaql/teaql-golang/runtime"
)

type RetailStoreCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *RetailStore, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopRetailStoreChecker struct{}

func (c *NoopRetailStoreChecker) CheckAndFix(context *runtime.UserContext, entity *RetailStore, status any, location any, results any) {}
func (c *NoopRetailStoreChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopRetailStoreChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopRetailStoreChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopRetailStoreChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type RetailStoreChecker struct {
	logic RetailStoreCheckerLogic
}

func NewRetailStoreChecker(logic RetailStoreCheckerLogic) *RetailStoreChecker {
	return &RetailStoreChecker{
		logic: logic,
	}
}

func (c *RetailStoreChecker) CheckAndFixTyped(context *runtime.UserContext, entity *RetailStore, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
