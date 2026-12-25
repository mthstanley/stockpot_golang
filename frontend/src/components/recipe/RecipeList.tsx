import { ReactNode, useEffect, useState } from "react";
import { apiClient, ApiResponse, GetRecipeResponse } from "../../utils/api";
import RecipeCard from "./RecipeCard";
import { useSearchParams } from "react-router";
import CardGrid from "../card/CardGrid";
import { getQueryInt } from "../../utils/query";

export type FetchRecipes = (params: {
  page: number;
  size: number;
  search: string | null;
}) => Promise<ApiResponse<GetRecipeResponse[]>>;

const fetchAllRecipes: FetchRecipes = (params) => apiClient.getRecipes(params);

interface RecipeListProps {
  /**
   * Loads one page of recipes. Defaults to all recipes. The list fetches
   * again whenever this changes, so keep it stable with useCallback.
   */
  fetchRecipes?: FetchRecipes;
  /** Change this to fetch the current page again, e.g. after an edit. */
  refreshKey?: unknown;
  /** Extra controls for each recipe card, e.g. a Remove button. */
  renderActions?: (recipe: GetRecipeResponse) => ReactNode;
}

const RecipeList = ({
  fetchRecipes = fetchAllRecipes,
  refreshKey,
  renderActions,
}: RecipeListProps) => {
  const [searchParams] = useSearchParams();
  const page = getQueryInt(searchParams, "page", 1);
  const size = getQueryInt(searchParams, "size", 10);
  const search = searchParams.get("search");
  const [data, setData] = useState<ApiResponse<GetRecipeResponse[]> | null>(
    null,
  );

  useEffect(() => {
    const fetchData = async () => {
      const response = await fetchRecipes({ page, size, search });
      setData(response);
    };
    fetchData();
  }, [fetchRecipes, refreshKey, page, size, search]);

  return (
    data &&
    data.meta && (
      <CardGrid
        items={data.data}
        getKey={(recipe) => recipe.id}
        renderItem={(recipe: GetRecipeResponse) => (
          <RecipeCard
            recipe={recipe}
            headingLevel="h2"
            actions={renderActions?.(recipe)}
          />
        )}
        pagination={data.meta}
      />
    )
  );
};

export default RecipeList;
