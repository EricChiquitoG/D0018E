from flask import Flask, render_template, request, jsonify, redirect, url_for

app = Flask(__name__)

# In-memory storage for shopping list items
shopping_list = []

@app.route('/')
def index():
    """Render the main page with the shopping list"""
    return render_template('index.html', items=shopping_list)

@app.route('/add', methods=['POST'])
def add_item():
    """Add a new item to the shopping list"""
    item_name = request.form.get('item_name')
    quantity = request.form.get('quantity', '1')
    
    if item_name:
        item = {
            'id': len(shopping_list) + 1,
            'name': item_name,
            'quantity': quantity,
            'completed': False
        }
        shopping_list.append(item)
    
    return redirect(url_for('index'))

@app.route('/delete/<int:item_id>', methods=['POST'])
def delete_item(item_id):
    """Delete an item from the shopping list"""
    global shopping_list
    shopping_list = [item for item in shopping_list if item['id'] != item_id]
    return redirect(url_for('index'))

@app.route('/toggle/<int:item_id>', methods=['POST'])
def toggle_item(item_id):
    """Toggle the completed status of an item"""
    for item in shopping_list:
        if item['id'] == item_id:
            item['completed'] = not item['completed']
            break
    return redirect(url_for('index'))

@app.route('/api/items', methods=['GET'])
def get_items():
    """API endpoint to get all items as JSON"""
    return jsonify(shopping_list)

@app.route('/clear', methods=['POST'])
def clear_list():
    """Clear all items from the shopping list"""
    global shopping_list
    shopping_list = []
    return redirect(url_for('index'))

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5001)