import { Link } from "react-router";
import { GetMealPlanResponse } from "../../utils/api";

type HeadingLevel = "h1" | "h2" | "h3" | "h4" | "h5" | "h6";

const MealPlanCard = ({
  mealPlan,
  headingLevel,
}: {
  mealPlan: GetMealPlanResponse;
  headingLevel: HeadingLevel;
}) => {
  const Heading = headingLevel;
  return (
    <section className="card mealplan-card">
      <Heading className="title">
        <Link to={`/mealplans/${mealPlan.id}`}>{mealPlan.name}</Link>
      </Heading>
      <p>{mealPlan.notes}</p>
    </section>
  );
};

export default MealPlanCard;
