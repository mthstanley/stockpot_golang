import { useParams } from "react-router";
import { useEffect, useState } from "react";
import MealPlanForm from "./MealPlanForm";
import { apiClient, GetMealPlanResponse } from "../../utils/api";

const EditMealPlanPage = () => {
  const { id } = useParams();
  const [mealPlan, setMealPlan] = useState<GetMealPlanResponse>();

  useEffect(() => {
    const fetchMealPlan = async () => {
      setMealPlan(await apiClient.getMealPlan(Number(id)));
    };
    fetchMealPlan();
  }, [id]);

  // Keyed by id so the form's default values reset if the route changes.
  return mealPlan && <MealPlanForm key={mealPlan.id} mealPlan={mealPlan} />;
};

export default EditMealPlanPage;
