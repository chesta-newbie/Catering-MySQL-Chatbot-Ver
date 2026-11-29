package repository

import (
	"database/sql"
	"golang-web/internal/entity"

	"github.com/sirupsen/logrus"
)

type IngredientRepository struct {
	Log *logrus.Logger
}

func NewIngredientRepository(logger *logrus.Logger) *IngredientRepository {
	return &IngredientRepository{
		Log: logger,
	}
}

func (p *IngredientRepository) FindAll(tx *sql.Tx) ([]entity.Ingredient, error) {
	query := `SELECT id, name, base_unit, purchase_unit, CAST(base_qty_per_purchase_unit AS SIGNED) FROM ingredients`

	var ingredients []entity.Ingredient

	rows, err := tx.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		ingredient := entity.Ingredient{}
		if err := rows.Scan(
			&ingredient.ID,
			&ingredient.Name,
			&ingredient.BaseUnit,
			&ingredient.PurchaseUnit,
			&ingredient.BaseQtyPerPurchaseUnit,
		); err != nil {
			return nil, err
		}

		ingredients = append(ingredients, ingredient)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ingredients, nil
}

func (p *IngredientRepository) Create(tx *sql.Tx, ingredient *entity.Ingredient) error {
	query := `
        INSERT INTO ingredients (name, base_unit, purchase_unit, base_qty_per_purchase_unit)
        VALUES (?, ?, ?, ?)
    `

	res, err := tx.Exec(
		query,
		ingredient.Name,
		ingredient.BaseUnit,
		ingredient.PurchaseUnit,
		ingredient.BaseQtyPerPurchaseUnit,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	ingredient.ID = id
	return nil
}

func (p *IngredientRepository) FindOneByID(tx *sql.Tx, ingredient *entity.Ingredient) error {
	query := `SELECT id, name, base_unit, purchase_unit, CAST(base_qty_per_purchase_unit AS SIGNED) FROM ingredients WHERE id=? LIMIT 1`

	return tx.QueryRow(
		query,
		ingredient.ID,
	).Scan(
		&ingredient.ID,
		&ingredient.Name,
		&ingredient.BaseUnit,
		&ingredient.PurchaseUnit,
		&ingredient.BaseQtyPerPurchaseUnit)
}

func (p *IngredientRepository) ExistsByName(tx *sql.Tx, name string) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM ingredients WHERE name=?)`

	var exists bool
	if err := tx.QueryRow(query, name).Scan(&exists); err != nil {
		return false, nil
	}

	return exists, nil
}

func (p *IngredientRepository) Update(tx *sql.Tx, ingredient *entity.Ingredient) error {
	query := `UPDATE ingredients SET name=?, base_unit=?, purchase_unit=?, base_qty_per_purchase_unit=? WHERE id=?`

	_, err := tx.Exec(
		query,
		ingredient.Name,
		ingredient.BaseUnit,
		ingredient.PurchaseUnit,
		ingredient.BaseQtyPerPurchaseUnit,
		ingredient.ID,
	)
	if err != nil {
		return err
	}
	return tx.QueryRow(
		`SELECT id, name, base_unit, purchase_unit, CAST(base_qty_per_purchase_unit AS SIGNED) FROM ingredients WHERE id=?`,
		ingredient.ID,
	).Scan(
		&ingredient.ID,
		&ingredient.Name,
		&ingredient.BaseUnit,
		&ingredient.PurchaseUnit,
		&ingredient.BaseQtyPerPurchaseUnit)
}

func (p *IngredientRepository) Delete(tx *sql.Tx, ingredient *entity.Ingredient) error {
	query := `DELETE FROM ingredients WHERE id=?`

	_, err := tx.Exec(query, ingredient.ID)
	if err != nil {
		return err
	}

	return nil
}
