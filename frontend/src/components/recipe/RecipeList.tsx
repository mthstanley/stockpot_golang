import { useEffect, useState } from "react";
import { apiClient, ApiResponse, GetRecipeResponse } from "../../utils/api";
import RecipeCard from "./RecipeCard";
import { useSearchParams } from "react-router";
import Pagination from "../navigation/Pagination";

const RecipeList = () => {
  const getQueryInt = (key: string, def: number) => {
    const rawValue = searchParams.get(key);
    const value = rawValue ? parseInt(rawValue, 10) : def;
    return isNaN(value) ? def : value;
  };

  const [searchParams, setSearchParams] = useSearchParams();
  const page = getQueryInt("page", 1);
  const size = getQueryInt("size", 10);
  const search = searchParams.get("search");
  const [data, setData] = useState<ApiResponse<GetRecipeResponse[]> | null>(
    null,
  );

  useEffect(() => {
    const fetchData = async () => {
      const response = await apiClient.getRecipes({ page, size, search });
      // redirect to the last page if the requested page is past the end
      if (
        response.meta &&
        response.meta.pages > 0 &&
        page > response.meta.pages
      ) {
        setSearchParams(
          (params) => {
            params.set("page", `${response.meta?.pages}`);
            return params;
          },
          { replace: true },
        );
        return;
      }
      setData(response);
    };
    fetchData();
  }, [page, size, search, setSearchParams]);

  return (
    <>
      <ul className="recipe-list">
        {(data?.data ?? []).map((recipe: GetRecipeResponse, i: number) => (
          <li key={i}>
            <RecipeCard recipe={recipe} headingLevel="h2" />
          </li>
        ))}
      </ul>
      {data?.meta && <Pagination {...data.meta} />}
    </>
  );
};

export default RecipeList;
