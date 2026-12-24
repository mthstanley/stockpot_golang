import { useEffect, useState } from "react";
import { apiClient, ApiResponse, GetMealPlanResponse } from "../../utils/api";
import MealPlanCard from "./MealPlanCard";
import { useSearchParams } from "react-router";
import CardGrid from "../card/CardGrid";
import { getQueryInt } from "../../utils/query";

const MealPlanList = () => {
  const [searchParams] = useSearchParams();
  const page = getQueryInt(searchParams, "page", 1);
  const size = getQueryInt(searchParams, "size", 10);
  const search = searchParams.get("search");
  const [data, setData] = useState<ApiResponse<GetMealPlanResponse[]> | null>(
    null,
  );

  useEffect(() => {
    const fetchData = async () => {
      const response = await apiClient.getMealPlans({ page, size, search });
      setData(response);
    };
    fetchData();
  }, [page, size, search]);

  return (
    data &&
    data.meta && (
      <CardGrid
        items={data.data}
        getKey={(mealPlan) => mealPlan.id}
        renderItem={(mealPlan: GetMealPlanResponse) => (
          <MealPlanCard mealPlan={mealPlan} headingLevel="h2" />
        )}
        pagination={data.meta}
      />
    )
  );
};

export default MealPlanList;
