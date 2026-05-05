package main

import "database/sql"

// sqlDB is an interface that wraps all database operations.
// This allows for easier testing and keeps the handlers decoupled.
type sqlDB struct {
	*sql.DB
}

func newSQLDB(dbPath string) (*sqlDB, error) {
	db, err := NewDB(dbPath)
	if err != nil {
		return nil, err
	}
	return &sqlDB{DB: db}, nil
}

// Delegate all methods to the underlying DB functions
func (d *sqlDB) CreateRecipe(name, instructions string, servings int, ingredients []Ingredient) (int64, error) {
	return CreateRecipe(d.DB, name, instructions, servings, ingredients)
}

func (d *sqlDB) UpdateRecipe(id int, name, instructions string, servings int, ingredients []Ingredient) error {
	return UpdateRecipe(d.DB, id, name, instructions, servings, ingredients)
}

func (d *sqlDB) GetRecipe(id int) (*Recipe, error) {
	return GetRecipe(d.DB, id)
}

func (d *sqlDB) GetAllRecipes() ([]Recipe, error) {
	return GetAllRecipes(d.DB)
}

func (d *sqlDB) DeleteRecipe(id int) error {
	return DeleteRecipe(d.DB, id)
}

func (d *sqlDB) AddMealPlanEntry(weekStart string, dayOfWeek int, mealType string, recipeID int, portions int) error {
	return AddMealPlanEntry(d.DB, weekStart, dayOfWeek, mealType, recipeID, portions)
}

func (d *sqlDB) UpdateMealPlanEntry(id int, recipeID int, portions int) error {
	return UpdateMealPlanEntry(d.DB, id, recipeID, portions)
}

func (d *sqlDB) DeleteMealPlanEntry(id int) error {
	return DeleteMealPlanEntry(d.DB, id)
}

func (d *sqlDB) GetMealPlan(weekStart string) ([]MealPlanEntry, error) {
	return GetMealPlan(d.DB, weekStart)
}

func (d *sqlDB) GetWeeks() ([]string, error) {
	return GetWeeks(d.DB)
}

func (d *sqlDB) GenerateGroceryList(weekStart string) ([]GroceryItem, error) {
	return GenerateGroceryList(d.DB, weekStart)
}

func (d *sqlDB) GetGroceryList(weekStart string) ([]GroceryItem, error) {
	return GetGroceryList(d.DB, weekStart)
}

func (d *sqlDB) ToggleGroceryItem(id int) error {
	return ToggleGroceryItem(d.DB, id)
}
