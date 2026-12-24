import { Link } from "react-router";
import MealPlanList from "./MealPlanList";
import SearchBar from "../SearchBar";
import { useSearchQuery } from "../../utils/query";

const MealPlansPage = () => {
  const [search, setSearch] = useSearchQuery();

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
        <SearchBar
          label="Search meal plans"
          value={search}
          onSearch={setSearch}
        />
      </header>
      <MealPlanList />
    </>
  );
};

export default MealPlansPage;
