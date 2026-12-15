import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router";
import { apiClient, MutateMealPlanRequest } from "../../utils/api";
import { setEmptyOrStr, stripEmpty } from "../../utils/form";

const MealPlanForm = () => {
  const navigate = useNavigate();
  const {
    register,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<MutateMealPlanRequest>();

  const onSubmit = handleSubmit((mealPlan: MutateMealPlanRequest) =>
    apiClient
      .createMealPlan(stripEmpty(mealPlan))
      .then((created) => navigate(`/mealplans/${created.id}`)),
  );

  return (
    <form onSubmit={onSubmit} className="meal-plan-form">
      <h1>New meal plan</h1>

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
        <Link to="/mealplans">Cancel</Link>
        <button type="submit" className="primary" disabled={isSubmitting}>
          Create meal plan
        </button>
      </div>
    </form>
  );
};

export default MealPlanForm;
