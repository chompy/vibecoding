document.addEventListener("DOMContentLoaded", function () {
    // Bind form submission for recipe forms with ingredients
    bindRecipeForms();
    bindAutoSaveMealPlan();
});

function bindRecipeForms() {
    document.querySelectorAll("#recipe-form").forEach(function (form) {
        form.addEventListener("submit", function () {
            var ingredients = [];
            var names = form.querySelectorAll("input[name='ing_name[]']");
            var amounts = form.querySelectorAll("input[name='ing_amount[]']");
            var units = form.querySelectorAll("input[name='ing_unit[]']");

            for (var i = 0; i < names.length; i++) {
                if (names[i].value.trim()) {
                    ingredients.push({
                        name: names[i].value.trim(),
                        amount: parseFloat(amounts[i].value) || 0,
                        unit: units[i].value.trim()
                    });
                }
            }
            document.getElementById("ingredients_json").value = JSON.stringify(ingredients);
        });
    });
}

function toggleAddForm() {
    var form = document.getElementById("add-form");
    form.classList.toggle("hidden");
    if (!form.classList.contains("hidden")) {
        form.querySelector("input").focus();
    }
}

function addIngredientRow() {
    var container = document.getElementById("ingredients-container");
    var row = document.createElement("div");
    row.className = "ingredient-row";
    row.innerHTML =
        '<input type="text" name="ing_name[]" placeholder="Ingredient name" class="ing-name" required>' +
        '<input type="number" name="ing_amount[]" placeholder="Amount" class="ing-amount" step="any" min="0">' +
        '<input type="text" name="ing_unit[]" placeholder="Unit" class="ing-unit">' +
        '<button type="button" class="btn btn-small btn-danger" onclick="removeIngredientRow(this)">x</button>';
    container.appendChild(row);
}

function removeIngredientRow(btn) {
    var container = document.getElementById("ingredients-container");
    if (container.children.length > 1) {
        btn.closest(".ingredient-row").remove();
    }
}

function copyGroceryList() {
    var items = document.querySelectorAll(".grocery-item");
    if (!items.length) return;

    var lines = [];
    items.forEach(function (item) {
        var name = item.querySelector(".item-name");
        var qty = item.querySelector(".item-qty");
        var checked = item.classList.contains("checked");
        if (!name) return;
        var text = "";
        if (checked) text = "[x] "; else text = "[ ] ";
        if (qty) text += qty.textContent.trim() + " ";
        text += name.textContent.trim();
        lines.push(text);
    });

    var text = lines.join("\n");
    var textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.appendChild(textarea);
    textarea.select();
    try {
        document.execCommand("copy");
        var btn = document.getElementById("copy-grocery-btn");
        var original = btn.textContent;
        btn.textContent = "Copied!";
        btn.classList.add("btn-primary");
        setTimeout(function () {
            btn.textContent = original;
            btn.classList.remove("btn-primary");
        }, 1500);
    } finally {
        document.body.removeChild(textarea);
    }
}

function bindAutoSaveMealPlan() {
    var form = document.getElementById("mealplan-form");
    if (!form) return;

    var weekStart = form.querySelector('input[name="week_start"]').value;

    form.addEventListener("change", function (e) {
        if (e.target.classList.contains("recipe-select") || e.target.classList.contains("portions-input")) {
            var slot = e.target.closest(".meal-slot");
            if (!slot) return;

            var inputs = slot.querySelectorAll("input, select");
            var recipeId = "";
            var entryId = "";
            var portions = "1";
            var dayOfWeek = "";
            var mealType = "";

            for (var i = 0; i < inputs.length; i++) {
                if (inputs[i].name === "recipe_id") recipeId = inputs[i].value;
                if (inputs[i].name === "entry_id") entryId = inputs[i].value;
                if (inputs[i].name === "portions") portions = inputs[i].value;
                if (inputs[i].name === "day_of_week") dayOfWeek = inputs[i].value;
                if (inputs[i].name === "meal_type") mealType = inputs[i].value;
            }

            var data = new URLSearchParams();
            data.append("week_start", weekStart);
            data.append("recipe_id", recipeId);
            data.append("entry_id", entryId);
            data.append("portions", portions);
            data.append("day_of_week", dayOfWeek);
            data.append("meal_type", mealType);

            fetch("/mealplan/update?redirect=" + encodeURIComponent("/mealplan?week=" + weekStart), {
                method: "POST",
                headers: { "Content-Type": "application/x-www-form-urlencoded" },
                body: data
            }).then(function (response) {
                if (response.redirected) {
                    window.location.href = response.url;
                }
            });
        }
    });
}
