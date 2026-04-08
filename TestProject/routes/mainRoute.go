package routes

import (
	"net/http"
	"testproject/controllers"
)

func RegisterRoutes() {
	// Static files
	fs := http.FileServer(http.Dir("views/styles"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", controllers.ListRecipes)
	http.HandleFunc("/add", controllers.AddRecipePage)
	http.HandleFunc("/add-recipe", controllers.AddRecipe)
	http.HandleFunc("/recipe/", controllers.DetailRecipe)
}
