import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router";
import {
  apiClient,
  GetMealPlanResponse,
  MutateMealPlanRequest,
} from "../../utils/api";
import { setEmptyOrStr, stripEmpty } from "../../utils/form";

const MealPlanForm = ({ mealPlan }: { mealPlan?: GetMealPlanResponse }) => {
  const navigate = useNavigate();
  const {
    register,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<MutateMealPlanRequest>({
    defaultValues: mealPlan && {
      name: mealPlan.name,
      notes: mealPlan.notes ?? "",
    },
  });

  const onSubmit = handleSubmit((request: MutateMealPlanRequest) => {
    const body = stripEmpty(request);
    const response = mealPlan
      ? apiClient.updateMealPlan(mealPlan.id, body)
      : apiClient.createMealPlan(body);
    return response.then((saved) => navigate(`/mealplans/${saved.id}`));
  });

  return (
    <form onSubmit={onSubmit} className="meal-plan-form">
      <h1>{mealPlan ? "Edit meal plan" : "New meal plan"}</h1>

      <div className="field">
        <label htmlFor="name">Name</label>
        <input id="name" required {...register("name", { required: true })} />
      </div>

      <div className="field">
        <label htmlFor="notes">
          Notes <span className="hint">(optional)</span>
        </label>
        <textarea
          id="notes"
          rows={4}
          {...register("notes", { setValueAs: setEmptyOrStr })}
        />
      </div>

      <div className="actions">
        <Link to={mealPlan ? `/mealplans/${mealPlan.id}` : "/mealplans"}>
          Cancel
        </Link>
        <button type="submit" className="primary" disabled={isSubmitting}>
          {mealPlan ? "Save changes" : "Create meal plan"}
        </button>
      </div>
    </form>
  );
};

export default MealPlanForm;
