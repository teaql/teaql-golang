package product_category

import (
	"github.com/teaql/teaql-golang/runtime"
)

type ProductCategoryCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *ProductCategory, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopProductCategoryChecker struct{}

func (c *NoopProductCategoryChecker) CheckAndFix(context *runtime.UserContext, entity *ProductCategory, status any, location any, results any) {}
func (c *NoopProductCategoryChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopProductCategoryChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopProductCategoryChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopProductCategoryChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type ProductCategoryChecker struct {
	logic ProductCategoryCheckerLogic
}

func NewProductCategoryChecker(logic ProductCategoryCheckerLogic) *ProductCategoryChecker {
	return &ProductCategoryChecker{
		logic: logic,
	}
}

func (c *ProductCategoryChecker) CheckAndFixTyped(context *runtime.UserContext, entity *ProductCategory, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
