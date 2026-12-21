import { useEffect, useState } from "react";
import { apiClient, ApiResponse, GetRecipeResponse } from "../../utils/api";
import RecipeCard from "./RecipeCard";
import { useSearchParams } from "react-router";
import CardGrid from "../card/CardGrid";
import { getQueryInt } from "../../utils/query";

const RecipeList = () => {
  const [searchParams] = useSearchParams();
  const page = getQueryInt(searchParams, "page", 1);
  const size = getQueryInt(searchParams, "size", 10);
  const search = searchParams.get("search");
  const [data, setData] = useState<ApiResponse<GetRecipeResponse[]> | null>(
    null,
  );

  useEffect(() => {
    const fetchData = async () => {
      const response = await apiClient.getRecipes({ page, size, search });
      setData(response);
    };
    fetchData();
  }, [page, size, search]);

  return (
    data &&
    data.meta && (
      <CardGrid
        items={data.data}
        renderItem={(recipe: GetRecipeResponse) => (
          <RecipeCard recipe={recipe} headingLevel="h2" />
        )}
        pagination={data.meta}
      />
    )
  );
};

export default RecipeList;
