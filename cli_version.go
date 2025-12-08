package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	
	fmt.Println("✨✨✨✨✨✨✨✨✨✨")
	fmt.Println("   🍳 CLI Recipe Generator")
	fmt.Println("✨✨✨✨✨✨✨✨✨✨")
	
	recipes := map[string]Recipe{
		"1": {"🥞 Pancakes", "breakfast", []string{"flour", "eggs", "milk"}, 15, "Easy"},
		"2": {"🍝 Pasta", "dinner", []string{"pasta", "sauce", "cheese"}, 20, "Easy"},
		"3": {"🥗 Salad", "lunch", []string{"lettuce", "tomato", "dressing"}, 10, "Very Easy"},
	}
	
	for {
		fmt.Println("\n📋 MENU:")
		fmt.Println("1. View all recipes")
		fmt.Println("2. Get random recipe")
		fmt.Println("3. Search by ingredient")
		fmt.Println("4. Exit")
		fmt.Print("Choose (1-4): ")
		
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)
		
		switch choice {
		case "1":
			showRecipes(recipes)
		case "2":
			suggestRecipe(recipes)
		case "3":
			searchRecipe(recipes, reader)
		case "4":
			fmt.Println("\n👋 Happy cooking!")
			return
		default:
			fmt.Println("❌ Invalid choice")
		}
	}
}

type Recipe struct {
	Name        string
	Category    string
	Ingredients []string
	Time        int
	Difficulty  string
}

func showRecipes(recipes map[string]Recipe) {
	fmt.Println("\n📚 ALL RECIPES:")
	for id, recipe := range recipes {
		fmt.Printf("\n%s. %s", id, recipe.Name)
		fmt.Printf("\n   Category: %s | Time: %d min | Difficulty: %s", 
			recipe.Category, recipe.Time, recipe.Difficulty)
		fmt.Printf("\n   Ingredients: %v", recipe.Ingredients)
	}
}

func suggestRecipe(recipes map[string]Recipe) {
	fmt.Println("\n⭐ RECOMMENDED:")
	for _, recipe := range recipes {
		fmt.Printf("\nTry: %s", recipe.Name)
		fmt.Printf("\nPrep time: %d minutes", recipe.Time)
		fmt.Printf("\nIngredients: %v", recipe.Ingredients)
		break
	}
}

func searchRecipe(recipes map[string]Recipe, reader *bufio.Reader) {
	fmt.Print("\n🔍 Search ingredient: ")
	query, _ := reader.ReadString('\n')
	query = strings.TrimSpace(query)
	
	fmt.Printf("\nRecipes with '%s':\n", query)
	for _, recipe := range recipes {
		for _, ing := range recipe.Ingredients {
			if strings.Contains(strings.ToLower(ing), strings.ToLower(query)) {
				fmt.Printf("- %s\n", recipe.Name)
				break
			}
		}
	}
}