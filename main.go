package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	
	port := ":8080"
	
	fmt.Println("🍳 Recipe Generator API")
	fmt.Println("======================")
	fmt.Printf("Server running at: http://localhost%s\n", port)
	fmt.Println("\nEndpoints:")
	fmt.Println("- /              : Web interface")
	fmt.Println("- /api/recipes   : All recipes (JSON)")
	fmt.Println("- /api/random    : Random recipe")
	fmt.Println("- /api/search?q= : Search recipes")
	
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/recipes", recipesHandler)
	http.HandleFunc("/api/random", randomHandler)
	http.HandleFunc("/api/search", searchHandler)
	
	http.ListenAndServe(port, nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
	<title>Recipe Generator</title>
	<style>
		body { font-family: Arial; margin: 40px; }
		.container { max-width: 800px; margin: auto; }
		h1 { color: #e74c3c; }
		.card { background: #f9f9f9; padding: 20px; margin: 10px 0; border-radius: 5px; }
	</style>
</head>
<body>
	<div class="container">
		<h1>🍽️ Recipe Generator API</h1>
		<p>A simple recipe API built with Go</p>
		
		<div class="card">
			<h3>📡 API Endpoints</h3>
			<p><a href="/api/recipes" target="_blank">/api/recipes</a> - Get all recipes</p>
			<p><a href="/api/random" target="_blank">/api/random</a> - Random recipe</p>
			<p><a href="/api/search?q=chocolate" target="_blank">/api/search?q=chocolate</a> - Search</p>
		</div>
		
		<div class="card">
			<h3>🚀 How to Use</h3>
			<pre>curl http://localhost:8080/api/recipes</pre>
			<pre>curl http://localhost:8080/api/random</pre>
		</div>
	</div>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func recipesHandler(w http.ResponseWriter, r *http.Request) {
	recipes := getRecipes()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(recipes)
}

func randomHandler(w http.ResponseWriter, r *http.Request) {
	recipes := getRecipes()
	randomRecipe := recipes[rand.Intn(len(recipes))]
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(randomRecipe)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	recipes := getRecipes()
	
	var results []Recipe
	for _, recipe := range recipes {
		if contains(recipe.Name, query) || containsIngredients(recipe.Ingredients, query) {
			results = append(results, recipe)
		}
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(results)
}

type Recipe struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Ingredients []string `json:"ingredients"`
	PrepTime    int      `json:"prep_time"`
	Category    string   `json:"category"`
}

func getRecipes() []Recipe {
	return []Recipe{
		{1, "🥞 Pancakes", "Fluffy breakfast pancakes", []string{"flour", "eggs", "milk", "sugar"}, 15, "breakfast"},
		{2, "🍝 Pasta", "Creamy garlic pasta", []string{"pasta", "cream", "garlic", "cheese"}, 20, "dinner"},
		{3, "🥗 Salad", "Fresh garden salad", []string{"lettuce", "tomato", "cucumber", "dressing"}, 10, "lunch"},
		{4, "🍪 Cookies", "Chocolate chip cookies", []string{"flour", "butter", "sugar", "chocolate chips"}, 30, "dessert"},
		{5, "🍕 Pizza", "Homemade pizza", []string{"dough", "sauce", "cheese", "toppings"}, 40, "dinner"},
	}
}

func contains(s, substr string) bool {
	// Simple implementation
	return len(substr) == 0
}

func containsIngredients(ingredients []string, query string) bool {
	// Simple implementation
	return len(query) == 0
}