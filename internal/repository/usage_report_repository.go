package repository

import (
	"database/sql"
	"golang-web/internal/model"
	"time"

	"github.com/sirupsen/logrus"
)

type UsageReportRepository struct {
	Log *logrus.Logger
}

func NewUsageReportRepository(logger *logrus.Logger) *UsageReportRepository {
	return &UsageReportRepository{
		Log: logger,
	}
}

func (r *UsageReportRepository) ListUsageDates(tx *sql.Tx, today time.Time) ([]model.UsageDateSummary, error) {
	rows, err := tx.Query(`WITH d AS (SELECT production_date d FROM orders WHERE production_date <= DATE(?) UNION SELECT production_date FROM stock_movements WHERE type='USAGE' AND production_date <= DATE(?)) SELECT d.d,(SELECT COUNT(*) FROM orders o WHERE o.production_date=d.d),(SELECT COALESCE(SUM(oi.portions),0) FROM orders o JOIN order_items oi ON oi.order_id=o.id WHERE o.production_date=d.d),EXISTS(SELECT 1 FROM stock_movements m WHERE m.type='USAGE' AND m.production_date=d.d) FROM d ORDER BY d.d DESC LIMIT 30`, today.Format("2006-01-02"), today.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.UsageDateSummary
	for rows.Next() {
		var x model.UsageDateSummary
		if err := rows.Scan(&x.Date, &x.OrderCount, &x.TotalPortions, &x.UsageRecorded); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *UsageReportRepository) ListPlanVsActual(tx *sql.Tx, date, today time.Time) ([]model.UsageInputRow, error) {
	rows, err := tx.Query(`WITH RECURSIVE menu_totals AS (SELECT oi.menu_id recipe_id,CAST(SUM(oi.portions) AS DECIMAL(18, 4)) qty FROM orders o JOIN order_items oi ON oi.order_id=o.id WHERE o.production_date=DATE(?) GROUP BY oi.menu_id), exploded AS (SELECT recipe_id,qty,0 depth FROM menu_totals UNION ALL SELECT ri.sub_recipe_id,e.qty*ri.quantity/r.yield_qty,e.depth+1 FROM exploded e JOIN recipes r ON r.id=e.recipe_id JOIN recipe_items ri ON ri.recipe_id=r.id AND ri.sub_recipe_id IS NOT NULL WHERE e.depth<20), planned AS (SELECT ri.ingredient_id,ROUND(SUM(e.qty*ri.quantity/r.yield_qty),4) planned_qty FROM exploded e JOIN recipes r ON r.id=e.recipe_id JOIN recipe_items ri ON ri.recipe_id=r.id AND ri.ingredient_id IS NOT NULL GROUP BY ri.ingredient_id), actual AS (SELECT ingredient_id,-SUM(quantity) actual_qty FROM stock_movements WHERE type='USAGE' AND production_date=DATE(?) GROUP BY ingredient_id), all_ids AS (SELECT ingredient_id FROM planned UNION SELECT ingredient_id FROM actual), latest_price AS (SELECT ip.ingredient_id,ip.price_per_purchase_unit FROM ingredient_prices ip INNER JOIN (SELECT ingredient_id, MAX(effective_from) AS max_eff FROM ingredient_prices WHERE effective_from <= DATE(?) GROUP BY ingredient_id) lp ON lp.ingredient_id = ip.ingredient_id AND lp.max_eff = ip.effective_from) SELECT i.id,i.name,i.base_unit,COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(i.base_qty_per_purchase_unit AS CHAR))), ''), '0'),COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(COALESCE(p.planned_qty,0) AS CHAR))), ''), '0'),COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(COALESCE(a.actual_qty,0) AS CHAR))), ''), '0'),(a.ingredient_id IS NOT NULL),COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(lp.price_per_purchase_unit AS CHAR))), ''), '0') FROM all_ids ai JOIN ingredients i ON i.id=ai.ingredient_id LEFT JOIN planned p ON p.ingredient_id=ai.ingredient_id LEFT JOIN actual a ON a.ingredient_id=ai.ingredient_id LEFT JOIN latest_price lp ON lp.ingredient_id=ai.ingredient_id ORDER BY i.name`, date.Format("2006-01-02"), date.Format("2006-01-02"), today.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.UsageInputRow
	for rows.Next() {
		var x model.UsageInputRow
		var p sql.NullString
		if err := rows.Scan(&x.IngredientID, &x.IngredientName, &x.BaseUnit, &x.BaseQtyPerPurchaseUnit, &x.PlannedQty, &x.ActualQty, &x.HasActual, &p); err != nil {
			return nil, err
		}
		if p.Valid {
			v := p.String
			x.PricePerPurchaseUnit = &v
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
