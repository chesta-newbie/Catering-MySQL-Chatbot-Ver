package repository

import (
	"database/sql"
	"golang-web/internal/model"
	"time"

	"github.com/sirupsen/logrus"
)

type MovementFilter struct {
	IngredientID, Type, From, To string
}

type StockRepository struct {
	Log *logrus.Logger
}

func NewStockRepository(logger *logrus.Logger) *StockRepository {
	return &StockRepository{
		Log: logger,
	}
}

func (r *StockRepository) ListStocks(tx *sql.Tx, q string) ([]model.StockRecord, error) {
	rows, e := tx.Query(`SELECT i.id,i.name,i.base_unit,i.purchase_unit,COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(i.base_qty_per_purchase_unit AS CHAR))), ''), '0'),COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(COALESCE(SUM(m.quantity),0) AS CHAR))), ''), '0'),MAX(m.movement_date) FROM ingredients i LEFT JOIN stock_movements m ON m.ingredient_id=i.id WHERE (?='' OR INSTR(LOWER(i.name),LOWER(?))>0) GROUP BY i.id ORDER BY i.name`, q, q)
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []model.StockRecord{}
	for rows.Next() {
		var v model.StockRecord
		var d sql.NullTime
		if e = rows.Scan(&v.IngredientID, &v.Name, &v.BaseUnit, &v.PurchaseUnit, &v.BaseQtyPerPurchaseUnit, &v.StockQty, &d); e != nil {
			return nil, e
		}
		if d.Valid {
			v.LastMovement = &d.Time
		}
		out = append(out, v)
	}

	return out, rows.Err()
}

func (r *StockRepository) ListIngredientOptions(tx *sql.Tx) ([]model.IngredientOption, error) {
	rows, e := tx.Query(`SELECT i.id,i.name,i.base_unit,i.purchase_unit,COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(i.base_qty_per_purchase_unit AS CHAR))), ''), '0'),COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(COALESCE(SUM(m.quantity),0) AS CHAR))), ''), '0') FROM ingredients i LEFT JOIN stock_movements m ON m.ingredient_id=i.id GROUP BY i.id ORDER BY i.name`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []model.IngredientOption{}
	for rows.Next() {
		var v model.IngredientOption
		if e = rows.Scan(&v.ID, &v.Name, &v.BaseUnit, &v.PurchaseUnit, &v.BaseQtyPerPurchaseUnit, &v.StockQty); e != nil {
			return nil, e
		}
		out = append(out, v)
	}

	return out, rows.Err()
}

func (r *StockRepository) LockIngredient(tx *sql.Tx, id int64) (*model.IngredientOption, error) {
	v := new(model.IngredientOption)
	e := tx.QueryRow(`SELECT id,name,base_unit,purchase_unit,COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(base_qty_per_purchase_unit AS CHAR))), ''), '0') FROM ingredients WHERE id=? FOR UPDATE`, id).Scan(&v.ID, &v.Name, &v.BaseUnit, &v.PurchaseUnit, &v.BaseQtyPerPurchaseUnit)

	return v, e
}

func (r *StockRepository) ProjectedStock(tx *sql.Tx, id int64, delta string) (string, bool, error) {
	var s string
	var n bool
	e := tx.QueryRow(`SELECT COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST((COALESCE(SUM(quantity),0)+CAST(? AS DECIMAL(18, 4))) AS CHAR))), ''), '0'),(COALESCE(SUM(quantity),0)+CAST(? AS DECIMAL(18, 4)))<0 FROM stock_movements WHERE ingredient_id=?`, delta, delta, id).Scan(&s, &n)
	return s, n, e
}

func (r *StockRepository) InsertPurchase(tx *sql.Tx, id int64, d time.Time, q, c, n string) error {
	_, e := tx.Exec(`INSERT INTO stock_movements (ingredient_id,movement_date,type,quantity,total_cost,note) SELECT i.id,DATE(?),'PURCHASE',CAST(? AS DECIMAL(18, 4))*i.base_qty_per_purchase_unit,CAST(? AS DECIMAL(18, 2)),NULLIF(?,'') FROM ingredients i WHERE i.id=?`, d.Format("2006-01-02"), q, c, n, id)
	return e
}

func (r *StockRepository) InsertUsage(tx *sql.Tx, id int64, d time.Time, q string, p time.Time, n string) error {
	_, e := tx.Exec(`INSERT INTO stock_movements (ingredient_id,movement_date,type,quantity,production_date,note) VALUES (?,DATE(?),'USAGE',CAST(? AS DECIMAL(18, 4)),DATE(?),NULLIF(?,''))`, id, d.Format("2006-01-02"), q, p.Format("2006-01-02"), n)
	return e
}

func (r *StockRepository) InsertAdjustment(tx *sql.Tx, id int64, d time.Time, q, n string) error {
	_, e := tx.Exec(`INSERT INTO stock_movements (ingredient_id,movement_date,type,quantity,note) VALUES (?,DATE(?),'ADJUSTMENT',CAST(? AS DECIMAL(18, 4)),NULLIF(?,''))`, id, d.Format("2006-01-02"), q, n)
	return e
}

func (r *StockRepository) PriceExistsOnOrAfter(tx *sql.Tx, id int64, d time.Time) (bool, error) {
	var x bool
	e := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM ingredient_prices WHERE ingredient_id=? AND effective_from >= DATE(?))`, id, d.Format("2006-01-02")).Scan(&x)
	return x, e
}

func (r *StockRepository) InsertPrice(tx *sql.Tx, id int64, c, q string, d time.Time) error {
	_, e := tx.Exec(`INSERT INTO ingredient_prices (ingredient_id,price_per_purchase_unit,effective_from) VALUES (?,ROUND(CAST(? AS DECIMAL(18, 2))/CAST(? AS DECIMAL(18, 4)),2),DATE(?))`, id, c, q, d.Format("2006-01-02"))
	return e
}

func movementWhere(f MovementFilter) string {
	return ` WHERE (?='' OR m.ingredient_id=CAST(? AS SIGNED)) AND (?='' OR m.type=?) AND (?='' OR m.movement_date >= DATE(?)) AND (?='' OR m.movement_date <= DATE(?))`
}

func (r *StockRepository) ListMovements(tx *sql.Tx, f MovementFilter, l, o int) ([]model.MovementRecord, error) {
	q := `SELECT m.movement_date,i.name,m.type,COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(m.quantity AS CHAR))), ''), '0'),i.base_unit,i.purchase_unit,COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(i.base_qty_per_purchase_unit AS CHAR))), ''), '0'),m.production_date,COALESCE(NULLIF(TRIM(TRAILING '.' FROM TRIM(TRAILING '0' FROM CAST(m.total_cost AS CHAR))), ''), '0'),COALESCE(m.note,'') FROM stock_movements m JOIN ingredients i ON i.id=m.ingredient_id` + movementWhere(f) + ` ORDER BY m.movement_date DESC,m.id DESC LIMIT ? OFFSET ?`
	rows, e := tx.Query(q, f.IngredientID, f.IngredientID, f.Type, f.Type, f.From, f.From, f.To, f.To, l, o)
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []model.MovementRecord{}
	for rows.Next() {
		var v model.MovementRecord
		var pd sql.NullTime
		var cost sql.NullString
		if e = rows.Scan(&v.Date, &v.IngredientName, &v.Type, &v.Quantity, &v.BaseUnit, &v.PurchaseUnit, &v.BaseQtyPerPurchaseUnit, &pd, &cost, &v.Note); e != nil {
			return nil, e
		}
		if pd.Valid {
			v.ProductionDate = &pd.Time
		}
		if cost.Valid {
			x := cost.String
			v.TotalCost = &x
		}
		out = append(out, v)
	}

	return out, rows.Err()
}

func (r *StockRepository) CountMovements(tx *sql.Tx, f MovementFilter) (int, error) {
	var n int
	e := tx.QueryRow(`SELECT COUNT(*) FROM stock_movements m`+movementWhere(f), f.IngredientID, f.IngredientID, f.Type, f.Type, f.From, f.From, f.To, f.To).Scan(&n)
	return n, e
}
