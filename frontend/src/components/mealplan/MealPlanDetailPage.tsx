import { Link, useNavigate, useParams } from "react-router";
import { useEffect, useState } from "react";
import { apiClient, GetMealPlanResponse } from "../../utils/api";

const MealPlanDetailPage = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [mealPlan, setMealPlan] = useState<GetMealPlanResponse>();
  const [deleting, setDeleting] = useState(false);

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
          </div>
        </header>
      </article>
    )
  );
};

export default MealPlanDetailPage;
