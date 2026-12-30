package stock_item

import (
	"github.com/teaql/teaql-golang/runtime"
)

type StockItemCheckerLogic interface {
	CheckAndFix(context *runtime.UserContext, entity *StockItem, status any, location any, results any)
	Required(value bool, field string, location any, results any)
	RequiredText(value string, field string, location any, results any)
	MinStringLength(value string, field string, minLen int, location any, results any)
	MaxStringLength(value string, field string, maxLen int, location any, results any)
}

type NoopStockItemChecker struct{}

func (c *NoopStockItemChecker) CheckAndFix(context *runtime.UserContext, entity *StockItem, status any, location any, results any) {}
func (c *NoopStockItemChecker) Required(value bool, field string, location any, results any) {}
func (c *NoopStockItemChecker) RequiredText(value string, field string, location any, results any) {}
func (c *NoopStockItemChecker) MinStringLength(value string, field string, minLen int, location any, results any) {}
func (c *NoopStockItemChecker) MaxStringLength(value string, field string, maxLen int, location any, results any) {}

type StockItemChecker struct {
	logic StockItemCheckerLogic
}

func NewStockItemChecker(logic StockItemCheckerLogic) *StockItemChecker {
	return &StockItemChecker{
		logic: logic,
	}
}

func (c *StockItemChecker) CheckAndFixTyped(context *runtime.UserContext, entity *StockItem, status any, location any, results any) {
	if c.logic != nil {
		c.logic.CheckAndFix(context, entity, status, location, results)
	}
}
