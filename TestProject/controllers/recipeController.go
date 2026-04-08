package controllers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"testproject/models"
)

func AddRecipePage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("views/add.html"))
	tmpl.Execute(w, nil)
}

func AddRecipe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/add", http.StatusSeeOther)
		return
	}

	title := r.FormValue("title")
	prepTime, _ := strconv.Atoi(r.FormValue("prep_time"))
	cookTime, _ := strconv.Atoi(r.FormValue("cook_time"))

	// Parse ingredients (format: "name|quantity" per line)
	ingredientsText := r.FormValue("ingredients")
	var ingredients []models.Ingredient
	for _, line := range strings.Split(ingredientsText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) == 2 {
			ingredients = append(ingredients, models.Ingredient{
				Name:     strings.TrimSpace(parts[0]),
				Quantity: strings.TrimSpace(parts[1]),
			})
		}
	}

	// Parse steps (each line is a step)
	stepsText := r.FormValue("steps")
	var steps []models.Step
	for _, line := range strings.Split(stepsText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		steps = append(steps, models.Step{
			Description: line,
		})
	}

	recipe := models.Recipe{
		Title:       title,
		PrepTime:    prepTime,
		CookTime:    cookTime,
		Ingredients: ingredients,
		Steps:       steps,
	}

	recipe.Save()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func ListRecipes(w http.ResponseWriter, r *http.Request) {
	recipes, _ := models.GetAllRecipes()
	tmpl := template.Must(template.ParseFiles("views/list.html"))
	tmpl.Execute(w, recipes)
}

// ...existing code...

func DetailRecipe(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	idStr := r.URL.Path[len("/recipe/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	recipe, err := models.GetRecipeByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Custom template functions
	funcMap := template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}

	tmpl := template.Must(template.New("detail.html").Funcs(funcMap).ParseFiles("views/detail.html"))
	tmpl.Execute(w, recipe)
}
