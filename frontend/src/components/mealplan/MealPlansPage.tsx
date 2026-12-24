import { Link, useSearchParams } from "react-router";
import MealPlanList from "./MealPlanList";
import SearchBar from "../SearchBar";

const MealPlansPage = () => {
  const [searchParams, setSearchParams] = useSearchParams();
  const search = searchParams.get("search") ?? "";

  const handleSearch = (query: string) => {
    setSearchParams((params) => {
      if (query) {
        params.set("search", query);
      } else {
        params.delete("search");
      }
      // A new search starts from the first page.
      params.delete("page");
      return params;
    });
  };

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
          onSearch={handleSearch}
        />
      </header>
      <MealPlanList />
    </>
  );
};

export default MealPlansPage;
