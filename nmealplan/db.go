package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Ingredient struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
	Unit   string  `json:"unit"`
}

type Recipe struct {
	ID           int          `json:"id"`
	Name         string       `json:"name"`
	Instructions string       `json:"instructions"`
	Servings     int          `json:"servings"`
	Ingredients  []Ingredient `json:"ingredients"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	// rawIngredients is used for DB scanning
	rawIngredients string
}

type MealPlanEntry struct {
	ID         int    `json:"id"`
	WeekStart  string `json:"week_start"`
	DayOfWeek  int    `json:"day_of_week"`
	MealType   string `json:"meal_type"`
	RecipeID   int    `json:"recipe_id"`
	Portions   int    `json:"portions"`
	RecipeName string `json:"recipe_name"`
}

type MealSlot struct {
	MealType string
	Entry    *MealPlanEntry
}

type GroceryItem struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Amount  float64 `json:"amount"`
	Unit    string  `json:"unit"`
	Checked bool    `json:"checked"`
}

func NewDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS recipes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		instructions TEXT DEFAULT '',
		servings INTEGER DEFAULT 1,
		ingredients TEXT DEFAULT '[]',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS meal_plan_entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		week_start TEXT NOT NULL,
		day_of_week INTEGER NOT NULL,
		meal_type TEXT NOT NULL DEFAULT 'dinner',
		recipe_id INTEGER NOT NULL,
		portions INTEGER DEFAULT 1,
		FOREIGN KEY (recipe_id) REFERENCES recipes(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS grocery_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		week_start TEXT NOT NULL,
		name TEXT NOT NULL,
		amount REAL DEFAULT 0,
		unit TEXT DEFAULT '',
		checked INTEGER DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_meal_plan_week ON meal_plan_entries(week_start);
	CREATE INDEX IF NOT EXISTS idx_grocery_week ON grocery_items(week_start);
	`

	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func CreateRecipe(db *sql.DB, name, instructions string, servings int, ingredients []Ingredient) (int64, error) {
	ingJSON, err := json.Marshal(ingredients)
	if err != nil {
		return 0, err
	}

	res, err := db.Exec(
		"INSERT INTO recipes (name, instructions, servings, ingredients) VALUES (?, ?, ?, ?)",
		name, instructions, servings, string(ingJSON),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func UpdateRecipe(db *sql.DB, id int, name, instructions string, servings int, ingredients []Ingredient) error {
	ingJSON, err := json.Marshal(ingredients)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		"UPDATE recipes SET name=?, instructions=?, servings=?, ingredients=?, updated_at=CURRENT_TIMESTAMP WHERE id=?",
		name, instructions, servings, string(ingJSON), id,
	)
	return err
}

func GetRecipe(db *sql.DB, id int) (*Recipe, error) {
	r := &Recipe{}
	err := db.QueryRow("SELECT id, name, instructions, servings, ingredients, created_at, updated_at FROM recipes WHERE id=?", id).
		Scan(&r.ID, &r.Name, &r.Instructions, &r.Servings, &r.rawIngredients, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	var ings []Ingredient
	if err := json.Unmarshal([]byte(r.rawIngredients), &ings); err != nil {
		return nil, err
	}
	r.Ingredients = ings
	return r, nil
}

func GetAllRecipes(db *sql.DB) ([]Recipe, error) {
	rows, err := db.Query("SELECT id, name, instructions, servings, ingredients, created_at, updated_at FROM recipes ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipes []Recipe
	for rows.Next() {
		var r Recipe
		var ingJSON string
		err := rows.Scan(&r.ID, &r.Name, &r.Instructions, &r.Servings, &ingJSON, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, err
		}
		var ings []Ingredient
		if err := json.Unmarshal([]byte(ingJSON), &ings); err != nil {
			return nil, err
		}
		r.Ingredients = ings
		recipes = append(recipes, r)
	}
	return recipes, nil
}

func DeleteRecipe(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM recipes WHERE id=?", id)
	return err
}

func AddMealPlanEntry(db *sql.DB, weekStart string, dayOfWeek int, mealType string, recipeID int, portions int) error {
	_, err := db.Exec(
		"INSERT INTO meal_plan_entries (week_start, day_of_week, meal_type, recipe_id, portions) VALUES (?, ?, ?, ?, ?)",
		weekStart, dayOfWeek, mealType, recipeID, portions,
	)
	return err
}

func UpdateMealPlanEntry(db *sql.DB, id int, recipeID int, portions int) error {
	_, err := db.Exec(
		"UPDATE meal_plan_entries SET recipe_id=?, portions=? WHERE id=?",
		recipeID, portions, id,
	)
	return err
}

func DeleteMealPlanEntry(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM meal_plan_entries WHERE id=?", id)
	return err
}

func GetMealPlan(db *sql.DB, weekStart string) ([]MealPlanEntry, error) {
	rows, err := db.Query(
		`SELECT mpe.id, mpe.week_start, mpe.day_of_week, mpe.meal_type, mpe.recipe_id, mpe.portions, r.name
		 FROM meal_plan_entries mpe
		 JOIN recipes r ON mpe.recipe_id = r.id
		 WHERE mpe.week_start = ?
		 ORDER BY mpe.day_of_week, mpe.meal_type`,
		weekStart,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []MealPlanEntry
	for rows.Next() {
		var e MealPlanEntry
		err := rows.Scan(&e.ID, &e.WeekStart, &e.DayOfWeek, &e.MealType, &e.RecipeID, &e.Portions, &e.RecipeName)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func GetWeeks(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT DISTINCT week_start FROM meal_plan_entries ORDER BY week_start DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var weeks []string
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			return nil, err
		}
		weeks = append(weeks, w)
	}
	return weeks, nil
}

func GenerateGroceryList(db *sql.DB, weekStart string) ([]GroceryItem, error) {
	// Delete existing grocery items for this week
	_, err := db.Exec("DELETE FROM grocery_items WHERE week_start=?", weekStart)
	if err != nil {
		return nil, err
	}

	// Get all meal plan entries for the week
	entries, err := GetMealPlan(db, weekStart)
	if err != nil {
		return nil, err
	}

	// Aggregate ingredients
	type ingredientKey struct {
		name string
		unit string
	}
	aggregated := make(map[ingredientKey]float64)

	for _, entry := range entries {
		recipe, err := GetRecipe(db, entry.RecipeID)
		if err != nil {
			log.Printf("warning: could not load recipe %d: %v", entry.RecipeID, err)
			continue
		}

		multiplier := float64(entry.Portions)
		for _, ing := range recipe.Ingredients {
			key := ingredientKey{
				name: normalizeName(ing.Name),
				unit: ing.Unit,
			}
			aggregated[key] += ing.Amount * multiplier
		}
	}

	// Insert aggregated items
	for key, amount := range aggregated {
		_, err := db.Exec(
			"INSERT INTO grocery_items (week_start, name, amount, unit, checked) VALUES (?, ?, ?, ?, 0)",
			weekStart, key.name, roundAmount(amount), key.unit,
		)
		if err != nil {
			return nil, err
		}
	}

	return GetGroceryList(db, weekStart)
}

func GetGroceryList(db *sql.DB, weekStart string) ([]GroceryItem, error) {
	rows, err := db.Query(
		"SELECT id, name, amount, unit, checked FROM grocery_items WHERE week_start=? ORDER BY name",
		weekStart,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []GroceryItem
	for rows.Next() {
		var g GroceryItem
		var checked int
		err := rows.Scan(&g.ID, &g.Name, &g.Amount, &g.Unit, &checked)
		if err != nil {
			return nil, err
		}
		g.Checked = checked == 1
		items = append(items, g)
	}
	return items, nil
}

func ToggleGroceryItem(db *sql.DB, id int) error {
	_, err := db.Exec("UPDATE grocery_items SET checked = NOT checked WHERE id=?", id)
	return err
}

func normalizeName(name string) string {
	// Simple normalization: lowercase and trim
	for len(name) > 0 && (name[0] == ' ' || name[0] == '\t') {
		name = name[1:]
	}
	for len(name) > 0 && (name[len(name)-1] == ' ' || name[len(name)-1] == '\t') {
		name = name[:len(name)-1]
	}
	// lowercase
	result := make([]byte, len(name))
	for i, c := range name {
		if c >= 'A' && c <= 'Z' {
			result[i] = byte(c + 32)
		} else {
			result[i] = byte(c)
		}
	}
	return string(result)
}

func roundAmount(amount float64) float64 {
	return float64(int(amount*100+0.5)) / 100
}
