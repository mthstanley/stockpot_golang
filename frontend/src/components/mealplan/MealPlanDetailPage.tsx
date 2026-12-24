import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  apiClient,
  GetMealPlanResponse,
  GetRecipeResponse,
} from "../../utils/api";
import Modal from "../Modal";
import SearchableDropdown from "../SearchableDropdown";
import SearchBar from "../SearchBar";
import RecipeList, { FetchRecipes } from "../recipe/RecipeList";

const MealPlanDetailPage = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const search = searchParams.get("search") ?? "";
  const [mealPlan, setMealPlan] = useState<GetMealPlanResponse>();
  const [deleting, setDeleting] = useState(false);
  const [isOpen, setIsOpen] = useState(false);
  const [addStatus, setAddStatus] = useState<{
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

  const handleSearch = (query: string) => {
    setSearchParams((params) => {
      if (query) {
        params.set("search", query);
      } else {
        params.delete("search");
      }
      // A new search starts from the first page.
      params.delete("page");
      return params;
    });
  };

  const fetchRecipes = async (query: string): Promise<GetRecipeResponse[]> => {
    return apiClient.getRecipes({ search: query }).then((resp) => resp.data);
  };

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
              onSearch={handleSearch}
            />
          </div>
          <RecipeList
            fetchRecipes={fetchPlanRecipes}
            refreshKey={recipesVersion}
          />
        </section>
      </article>
    )
  );
};

export default MealPlanDetailPage;
