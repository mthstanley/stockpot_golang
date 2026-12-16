import { Link } from "react-router";
import MealPlanList from "./MealPlanList";

const MealPlansPage = () => {
  return (
    <>
      <header className="page-title">
        <h1>
          Meal Plans (
          <i>
            <Link to="create">New</Link>
          </i>
          )
        </h1>
      </header>
      <MealPlanList />
    </>
  );
};

export default MealPlansPage;
