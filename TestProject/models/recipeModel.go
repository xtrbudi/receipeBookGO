package models

import "testproject/configs"

type Recipe struct {
	ID          int
	Title       string
	PrepTime    int
	CookTime    int
	Ingredients []Ingredient
	Steps       []Step
}

type Ingredient struct {
	ID       int
	RecipeID int
	Name     string
	Quantity string
}

type Step struct {
	ID          int
	RecipeID    int
	StepNumber  int
	Description string
}

func (r *Recipe) Save() error {
	// Insert recipe and get the ID
	var recipeID int
	err := configs.DB.QueryRow("INSERT INTO recipes(title, prep_time, cook_time) OUTPUT INSERTED.id VALUES (@p1, @p2, @p3)",
		r.Title, r.PrepTime, r.CookTime).Scan(&recipeID)
	if err != nil {
		return err
	}

	// Insert ingredients
	for _, ing := range r.Ingredients {
		_, err := configs.DB.Exec("INSERT INTO ingredients(recipe_id, name, quantity) VALUES (@p1, @p2, @p3)",
			recipeID, ing.Name, ing.Quantity)
		if err != nil {
			return err
		}
	}

	// Insert steps
	for i, step := range r.Steps {
		_, err := configs.DB.Exec("INSERT INTO steps(recipe_id, step_number, description) VALUES (@p1, @p2, @p3)",
			recipeID, i+1, step.Description)
		if err != nil {
			return err
		}
	}

	return nil
}

func GetAllRecipes() ([]Recipe, error) {
	rows, err := configs.DB.Query("SELECT id, title, prep_time, cook_time FROM recipes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipes []Recipe
	for rows.Next() {
		var rec Recipe
		if err := rows.Scan(&rec.ID, &rec.Title, &rec.PrepTime, &rec.CookTime); err != nil {
			return nil, err
		}

		// Get ingredients
		rec.Ingredients, _ = GetIngredientsByRecipeID(rec.ID)

		// Get steps
		rec.Steps, _ = GetStepsByRecipeID(rec.ID)

		recipes = append(recipes, rec)
	}
	return recipes, nil
}

func GetRecipeByID(id int) (*Recipe, error) {
	var rec Recipe
	err := configs.DB.QueryRow("SELECT id, title, prep_time, cook_time FROM recipes WHERE id = @p1", id).Scan(&rec.ID, &rec.Title, &rec.PrepTime, &rec.CookTime)
	if err != nil {
		return nil, err
	}

	// Get ingredients
	rec.Ingredients, _ = GetIngredientsByRecipeID(rec.ID)

	// Get steps
	rec.Steps, _ = GetStepsByRecipeID(rec.ID)

	return &rec, nil
}

func GetIngredientsByRecipeID(recipeID int) ([]Ingredient, error) {
	rows, err := configs.DB.Query("SELECT id, recipe_id, name, quantity FROM ingredients WHERE recipe_id = @p1", recipeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ingredients []Ingredient
	for rows.Next() {
		var ing Ingredient
		if err := rows.Scan(&ing.ID, &ing.RecipeID, &ing.Name, &ing.Quantity); err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ing)
	}
	return ingredients, nil
}

func GetStepsByRecipeID(recipeID int) ([]Step, error) {
	rows, err := configs.DB.Query("SELECT id, recipe_id, step_number, description FROM steps WHERE recipe_id = @p1 ORDER BY step_number", recipeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var steps []Step
	for rows.Next() {
		var step Step
		if err := rows.Scan(&step.ID, &step.RecipeID, &step.StepNumber, &step.Description); err != nil {
			return nil, err
		}
		steps = append(steps, step)
	}
	return steps, nil
}
