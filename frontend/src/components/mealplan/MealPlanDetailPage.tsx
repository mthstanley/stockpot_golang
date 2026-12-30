import { Link, useNavigate, useParams } from "react-router";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  apiClient,
  GetMealPlanResponse,
  GetRecipeResponse,
  ShoppingListItemResponse,
} from "../../utils/api";
import Modal from "../Modal";
import SearchableDropdown from "../SearchableDropdown";
import SearchBar from "../SearchBar";
import RecipeList, { FetchRecipes } from "../recipe/RecipeList";
import ShoppingList from "./ShoppingList";
import { useSearchQuery } from "../../utils/query";

// Defined outside the component so its identity is stable: SearchableDropdown
// refetches when fetchOptions changes, and a new function on each render
// reopened the results right after a recipe was added.
const fetchRecipes = async (query: string): Promise<GetRecipeResponse[]> => {
  return apiClient.getRecipes({ search: query }).then((resp) => resp.data);
};

const MealPlanDetailPage = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [search, setSearch] = useSearchQuery();
  const [mealPlan, setMealPlan] = useState<GetMealPlanResponse>();
  const [deleting, setDeleting] = useState(false);
  const [isOpen, setIsOpen] = useState(false);
  const [addStatus, setAddStatus] = useState<{
    kind: "success" | "error";
    message: string;
  } | null>(null);
  const [removing, setRemoving] = useState<ReadonlySet<number>>(new Set());
  const [removeStatus, setRemoveStatus] = useState<{
    kind: "success" | "error";
    message: string;
  } | null>(null);

  useEffect(() => {
    const fetchMealPlan = async () => {
      setMealPlan(await apiClient.getMealPlan(Number(id)));
    };
    fetchMealPlan();
  }, [id]);

  const handleDelete = async () => {
    if (!mealPlan || !window.confirm(`Delete "${mealPlan.name}"?`)) {
      return;
    }
    setDeleting(true);
    try {
      await apiClient.deleteMealPlan(mealPlan.id);
      navigate("/mealplans");
    } finally {
      setDeleting(false);
    }
  };

  // Bumped after the plan's recipes change so the list fetches again.
  const [recipesVersion, setRecipesVersion] = useState(0);
  const fetchPlanRecipes = useCallback<FetchRecipes>(
    (params) => apiClient.getMealPlanRecipes(Number(id), params),
    [id],
  );

  // The shopping list covers every recipe in the plan, so it only refetches
  // when recipes are added or removed, not when the recipe list is paged or
  // searched.
  const [shoppingList, setShoppingList] =
    useState<ShoppingListItemResponse[]>();
  const [shoppingListError, setShoppingListError] = useState(false);
  useEffect(() => {
    let ignore = false;
    apiClient
      .getShoppingList(Number(id))
      .then((items) => {
        if (!ignore) {
          setShoppingList(items);
          setShoppingListError(false);
        }
      })
      .catch((err) => {
        console.error(err);
        if (!ignore) {
          setShoppingListError(true);
        }
      });
    return () => {
      ignore = true;
    };
  }, [id, recipesVersion]);

  const addRecipe = async (recipe: GetRecipeResponse): Promise<void> => {
    if (!mealPlan) {
      return;
    }
    try {
      await apiClient.addRecipeToMealPlan(mealPlan.id, recipe.id);
      setAddStatus({ kind: "success", message: `Added "${recipe.title}"` });
      setRecipesVersion((v) => v + 1);
    } catch (err) {
      console.error(err);
      setAddStatus({
        kind: "error",
        message: `Couldn't add "${recipe.title}". Please try again.`,
      });
    }
  };

  const removeRecipe = async (recipe: GetRecipeResponse): Promise<void> => {
    if (!mealPlan) {
      return;
    }
    setRemoving((ids) => new Set(ids).add(recipe.id));
    try {
      await apiClient.removeRecipeFromMealPlan(mealPlan.id, recipe.id);
      setRemoveStatus({
        kind: "success",
        message: `Removed "${recipe.title}"`,
      });
      setRecipesVersion((v) => v + 1);
    } catch (err) {
      console.error(err);
      setRemoveStatus({
        kind: "error",
        message: `Couldn't remove "${recipe.title}". Please try again.`,
      });
    } finally {
      setRemoving((ids) => {
        const next = new Set(ids);
        next.delete(recipe.id);
        return next;
      });
    }
  };

  const closeAddModal = () => {
    setIsOpen(false);
    setAddStatus(null);
  };

  const inputRef = useRef<HTMLInputElement>(null);

  return (
    mealPlan && (
      <article className="meal-plan">
        <header className="summary">
          <h1>{mealPlan.name}</h1>
          {mealPlan.notes && <p className="notes">{mealPlan.notes}</p>}
          <div className="actions">
            <Link to="edit">Edit</Link>
            <button type="button" onClick={handleDelete} disabled={deleting}>
              Delete
            </button>
            <button type="button" onClick={() => setIsOpen(true)}>
              Add recipes
            </button>
          </div>
          <Modal isOpen={isOpen} onClose={closeAddModal} title="Add recipes">
            <SearchableDropdown
              ref={inputRef}
              fetchOptions={fetchRecipes}
              displayValue={(recipe) => recipe.title}
              getKey={(recipe) => recipe.id}
              renderOption={(recipe) => (
                <>
                  <span className="option-title">{recipe.title}</span>
                  <span className="option-meta">by {recipe.author.name}</span>
                </>
              )}
              placeholder="Search recipes..."
              minQueryLength={2}
              onSelect={addRecipe}
            />
            {/* Always rendered so screen readers announce each new message */}
            <p role="status" className={`add-status ${addStatus?.kind ?? ""}`}>
              {addStatus?.message}
            </p>
          </Modal>
        </header>
        <section className="recipes" aria-labelledby="meal-plan-recipes">
          <div className="recipes-header">
            <h2 id="meal-plan-recipes">Recipes</h2>
            <SearchBar
              label="Search this plan's recipes"
              placeholder="Search recipes in this plan"
              value={search}
              onSearch={setSearch}
            />
          </div>
          {/* Always rendered so screen readers announce each new message */}
          <p
            role="status"
            className={`remove-status ${removeStatus?.kind ?? ""}`}
          >
            {removeStatus?.message}
          </p>
          <RecipeList
            fetchRecipes={fetchPlanRecipes}
            refreshKey={recipesVersion}
            renderActions={(recipe) => (
              <button
                type="button"
                onClick={() => removeRecipe(recipe)}
                disabled={removing.has(recipe.id)}
                aria-label={`Remove "${recipe.title}" from this plan`}
              >
                {removing.has(recipe.id) ? "Removing…" : "Remove"}
              </button>
            )}
          />
        </section>
        <section className="shopping" aria-labelledby="meal-plan-shopping-list">
          <h2 id="meal-plan-shopping-list">Shopping list</h2>
          {shoppingListError ? (
            <p className="error">Couldn't load the shopping list.</p>
          ) : (
            shoppingList && <ShoppingList items={shoppingList} />
          )}
        </section>
      </article>
    )
  );
};

export default MealPlanDetailPage;
