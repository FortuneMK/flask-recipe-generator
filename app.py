from flask import Flask
import random

app = Flask(__name__)

# Recipe database
recipes = [
    {
        "name": "Easy Pancakes",
        "ingredients": ["1 cup flour", "1 cup milk", "1 egg", "2 tbsp sugar", "1 tsp baking powder"],
        "instructions": ["Mix dry ingredients", "Add milk and egg", "Mix until smooth", "Heat pan", "Pour batter", "Flip when bubbly"],
        "meal_type": "breakfast"
    },
    {
        "name": "Fresh Salad",
        "ingredients": ["Lettuce", "Tomato", "Cucumber", "Olive oil", "Lemon juice"],
        "instructions": ["Wash vegetables", "Chop everything", "Mix in bowl", "Add dressing", "Toss and serve"],
        "meal_type": "lunch"
    },
    {
        "name": "Pasta with Sauce",
        "ingredients": ["Pasta", "Tomato sauce", "Garlic", "Cheese", "Basil"],
        "instructions": ["Boil pasta", "Heat sauce", "Add garlic", "Mix together", "Add cheese"],
        "meal_type": "dinner"
    }
]

@app.route('/')
def home():
    # Get random recipe
    recipe = random.choice(recipes)
    
    # Create HTML with proper formatting
    html = f'''
    <!DOCTYPE html>
    <html>
    <head>
        <title>Recipe Generator</title>
        <style>
            body {{
                font-family: Arial, sans-serif;
                padding: 40px;
                background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                min-height: 100vh;
            }}
            .container {{
                max-width: 800px;
                margin: 0 auto;
                background: white;
                padding: 30px;
                border-radius: 15px;
                box-shadow: 0 10px 30px rgba(0,0,0,0.2);
            }}
            h1 {{
                color: #333;
                text-align: center;
                font-size: 2.5em;
                margin-bottom: 30px;
            }}
            h1::before {{
                content: "🍳 ";
            }}
            .recipe-card {{
                background: #f8f9fa;
                padding: 25px;
                border-radius: 10px;
                margin: 20px 0;
            }}
            h2 {{
                color: #ff6b6b;
                margin-bottom: 15px;
            }}
            h3 {{
                color: #333;
                margin-top: 20px;
            }}
            ul, ol {{
                padding-left: 25px;
                line-height: 1.8;
            }}
            li {{
                margin-bottom: 8px;
            }}
            button {{
                background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                color: white;
                border: none;
                padding: 12px 30px;
                font-size: 1.1em;
                border-radius: 50px;
                cursor: pointer;
                margin-top: 20px;
                font-weight: bold;
                display: block;
                margin: 30px auto;
            }}
            button:hover {{
                transform: translateY(-3px);
                box-shadow: 0 5px 15px rgba(0,0,0,0.3);
            }}
            .meal-badge {{
                background: #4ecdc4;
                color: white;
                padding: 5px 15px;
                border-radius: 20px;
                display: inline-block;
                margin-bottom: 15px;
            }}
        </style>
    </head>
    <body>
        <div class="container">
            <h1>Recipe Generator</h1>
            
            <div class="recipe-card">
                <span class="meal-badge">{recipe['meal_type'].upper()}</span>
                <h2>{recipe['name']}</h2>
                
                <h3>📝 Ingredients:</h3>
                <ul>
                    {''.join(f'<li>{ingredient}</li>' for ingredient in recipe['ingredients'])}
                </ul>
                
                <h3>👩‍🍳 Instructions:</h3>
                <ol>
                    {''.join(f'<li>{step}</li>' for step in recipe['instructions'])}
                </ol>
            </div>
            
            <button onclick="location.reload()">🎲 Generate New Recipe</button>
            
            <p style="text-align: center; color: #666; margin-top: 30px;">
                Built with Python Flask | Refresh page for new recipe
            </p>
        </div>
        
        <script>
            // Simple JavaScript for better UX
            console.log('Recipe Generator Loaded!');
        </script>
    </body>
    </html>
    '''
    
    return html

if __name__ == '__main__':
    print("=" * 60)
    print("🍳 RECIPE GENERATOR STARTED!")
    print("🌐 Open your browser and go to: http://localhost:5000")
    print("🔄 Refresh page for new recipes")
    print("🛑 Press Ctrl+C to stop the server")
    print("=" * 60)
    app.run(debug=True, host='0.0.0.0', port=5000)