package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type App struct {
	db *sqlDB
	tmpl *template.Template
}

func NewApp(db *sqlDB) *App {
	funcMap := template.FuncMap{
		"formatDate": func(s string) string {
			t, err := time.Parse("2006-01-02", s)
			if err != nil {
				return s
			}
			return t.Format("Jan 2, 2006")
		},
		"dayName": func(d int) string {
			days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
			if d < 0 || d > 6 {
				return "Unknown"
			}
			return days[d]
		},
		"formatAmount": func(a float64) string {
			if a == float64(int(a)) {
				return fmt.Sprintf("%d", int(a))
			}
			return fmt.Sprintf("%.2f", a)
		},
		"json": func(v interface{}) string {
			b, _ := json.Marshal(v)
			return string(b)
		},
		"add": func(a, b int) int {
			return a + b
		},
		"eq": func(a, b string) bool {
			return a == b
		},
		"selected": func(a, b string) string {
			if a == b {
				return "selected"
			}
			return ""
		},
		"checked": func(b bool) string {
			if b {
				return "checked"
			}
			return ""
		},
	}

	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
	return &App{db: db, tmpl: tmpl}
}

func (a *App) handleRecipes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		recipes, err := a.db.GetAllRecipes()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Title":   "Recipes",
			"Page":    "recipes",
			"Recipes": recipes,
		})
	case "POST":
		name := r.FormValue("name")
		instructions := r.FormValue("instructions")
		servings, _ := strconv.Atoi(r.FormValue("servings"))
		if servings <= 0 {
			servings = 1
		}

		// Parse ingredients from JSON form field
		var ingredients []Ingredient
		if ingJSON := r.FormValue("ingredients_json"); ingJSON != "" {
			json.Unmarshal([]byte(ingJSON), &ingredients)
		}

		_, err := a.db.CreateRecipe(name, instructions, servings, ingredients)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/recipes", http.StatusSeeOther)
	}
}

func (a *App) handleRecipeView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/recipes/view/"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	recipe, err := a.db.GetRecipe(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a.tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":  recipe.Name,
		"Page":   "recipe_view",
		"Recipe": recipe,
	})
}

func (a *App) handleRecipeEdit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/recipes/edit/"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case "GET":
		recipe, err := a.db.GetRecipe(id)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		a.tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Title":   "Edit Recipe",
			"Page":    "recipe_edit",
			"Recipe":  recipe,
		})
	case "POST":
		name := r.FormValue("name")
		instructions := r.FormValue("instructions")
		servings, _ := strconv.Atoi(r.FormValue("servings"))
		if servings <= 0 {
			servings = 1
		}

		var ingredients []Ingredient
		if ingJSON := r.FormValue("ingredients_json"); ingJSON != "" {
			json.Unmarshal([]byte(ingJSON), &ingredients)
		}

		err = a.db.UpdateRecipe(id, name, instructions, servings, ingredients)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/recipes", http.StatusSeeOther)
	}
}

func (a *App) handleRecipeDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/recipes/delete/"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = a.db.DeleteRecipe(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/recipes", http.StatusSeeOther)
}

func (a *App) handleMealPlan(w http.ResponseWriter, r *http.Request) {
	weekStart := r.URL.Query().Get("week")
	if weekStart == "" {
		// Default to current week (Monday)
		now := time.Now()
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		weekStart = now.AddDate(0, 0, -(weekday - 1)).Format("2006-01-02")
	}

	// Validate the date format
	if _, err := time.Parse("2006-01-02", weekStart); err != nil {
		http.Error(w, "Invalid week date", http.StatusBadRequest)
		return
	}

	entries, err := a.db.GetMealPlan(weekStart)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	allRecipes, err := a.db.GetAllRecipes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	weeks, err := a.db.GetWeeks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Build day slots — always include all 3 meal types in order
	mealTypes := []string{"breakfast", "lunch", "dinner"}
	entryMap := make(map[string]*MealPlanEntry)
	for i := range entries {
		e := &entries[i]
		key := fmt.Sprintf("%d-%s", e.DayOfWeek, e.MealType)
		entryMap[key] = e
	}
	days := make([][]MealSlot, 7)
	for i := range days {
		days[i] = make([]MealSlot, len(mealTypes))
		for j, mt := range mealTypes {
			key := fmt.Sprintf("%d-%s", i, mt)
			days[i][j] = MealSlot{MealType: mt, Entry: entryMap[key]}
		}
	}

	a.tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":     "Meal Plan",
		"Page":      "mealplan",
		"WeekStart": weekStart,
		"Weeks":     weeks,
		"Days":      days,
		"Recipes":   allRecipes,
		"Entries":   entries,
	})
}

func (a *App) handleMealPlanUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}

	weekStart := r.FormValue("week_start")
	dayOfWeek, _ := strconv.Atoi(r.FormValue("day_of_week"))
	mealType := r.FormValue("meal_type")
	recipeID, _ := strconv.Atoi(r.FormValue("recipe_id"))
	portions, _ := strconv.Atoi(r.FormValue("portions"))
	if portions <= 0 {
		portions = 1
	}
	entryID, _ := strconv.Atoi(r.FormValue("entry_id"))

	if recipeID == 0 {
		// Delete entry
		if entryID > 0 {
			a.db.DeleteMealPlanEntry(entryID)
		}
	} else if entryID > 0 {
		a.db.UpdateMealPlanEntry(entryID, recipeID, portions)
	} else {
		a.db.AddMealPlanEntry(weekStart, dayOfWeek, mealType, recipeID, portions)
	}

	redirect := r.FormValue("redirect")
	if redirect == "" {
		redirect = fmt.Sprintf("/mealplan?week=%s", weekStart)
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

func (a *App) handleGroceryList(w http.ResponseWriter, r *http.Request) {
	weekStart := r.URL.Query().Get("week")
	if weekStart == "" {
		now := time.Now()
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		weekStart = now.AddDate(0, 0, -(weekday - 1)).Format("2006-01-02")
	}

	if _, err := time.Parse("2006-01-02", weekStart); err != nil {
		http.Error(w, "Invalid week date", http.StatusBadRequest)
		return
	}

	weeks, err := a.db.GetWeeks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	items, err := a.db.GetGroceryList(weekStart)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Count totals
	totalItems := len(items)
	checkedItems := 0
	for _, item := range items {
		if item.Checked {
			checkedItems++
		}
	}

	a.tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
		"Title":        "Grocery List",
		"Page":         "grocery",
		"WeekStart":    weekStart,
		"Weeks":        weeks,
		"Items":        items,
		"TotalItems":   totalItems,
		"CheckedItems": checkedItems,
	})
}

func (a *App) handleGenerateGrocery(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	weekStart := r.FormValue("week_start")
	if weekStart == "" {
		weekStart = r.URL.Query().Get("week")
	}
	if weekStart == "" {
		now := time.Now()
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		weekStart = now.AddDate(0, 0, -(weekday - 1)).Format("2006-01-02")
	}

	_, err := time.Parse("2006-01-02", weekStart)
	if err != nil {
		http.Error(w, "Invalid week date", http.StatusBadRequest)
		return
	}

	_, err = a.db.GenerateGroceryList(weekStart)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/grocery?week=%s", weekStart), http.StatusSeeOther)
}

func (a *App) handleToggleGrocery(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/grocery/toggle/"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = a.db.ToggleGroceryItem(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Redirect back to grocery list
	weekStart := r.FormValue("redirect")
	if weekStart == "" {
		weekStart = time.Now().Format("2006-01-02")
	}
	http.Redirect(w, r, fmt.Sprintf("/grocery?week=%s", weekStart), http.StatusSeeOther)
}

func (a *App) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/recipes", http.StatusSeeOther)
}

func (a *App) ServeMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", a.handleHome)
	mux.HandleFunc("/recipes", a.handleRecipes)
	mux.HandleFunc("/recipes/view/", a.handleRecipeView)
	mux.HandleFunc("/recipes/edit/", a.handleRecipeEdit)
	mux.HandleFunc("/recipes/delete/", a.handleRecipeDelete)
	mux.HandleFunc("/mealplan", a.handleMealPlan)
	mux.HandleFunc("/mealplan/update", a.handleMealPlanUpdate)
	mux.HandleFunc("/grocery", a.handleGroceryList)
	mux.HandleFunc("/grocery/generate", a.handleGenerateGrocery)
	mux.HandleFunc("/grocery/toggle/", a.handleToggleGrocery)

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	return mux
}
