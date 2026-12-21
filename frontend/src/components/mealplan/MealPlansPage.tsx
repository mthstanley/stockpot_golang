import { ChangeEvent, FormEvent, useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router";
import MealPlanList from "./MealPlanList";

const MealPlansPage = () => {
  const [searchParams, setSearchParams] = useSearchParams();
  const search = searchParams.get("search") ?? "";
  const [query, setQuery] = useState(search);

  // Keep the box in sync when the URL changes, e.g. on back/forward.
  useEffect(() => {
    setQuery(search);
  }, [search]);

  const handleSearch = (e: FormEvent) => {
    e.preventDefault();
    setSearchParams((params) => {
      const trimmed = query.trim();
      if (trimmed) {
        params.set("search", trimmed);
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
        <form className="search" role="search" onSubmit={handleSearch}>
          <input
            className="search"
            type="search"
            name="search"
            aria-label="Search meal plans"
            placeholder="Search meal plans"
            value={query}
            onChange={(e: ChangeEvent<HTMLInputElement>) =>
              setQuery(e.target.value)
            }
          />
        </form>
      </header>
      <MealPlanList />
    </>
  );
};

export default MealPlansPage;
