import { useEffect } from "react";
import { Link, useSearchParams } from "react-router";

export interface PaginationProps {
  page: number;
  size: number;
  pages: number;
  items: number;
}

const Pagination = ({ page, size, pages, items }: PaginationProps) => {
  const [searchParams, setSearchParams] = useSearchParams();

  const getUpdatedSearchString = (key: string, value: string) => {
    const currentParams = new URLSearchParams(searchParams);
    currentParams.set(key, value);
    return currentParams.toString();
  };

  useEffect(() => {
    // redirect to the last page if the requested page is past the end
    if (pages > 0 && page > pages) {
      setSearchParams(
        (params) => {
          params.set("page", `${pages}`);
          return params;
        },
        { replace: true },
      );
    }
  }, [page, pages, setSearchParams]);

  return (
    <div className="pagination">
      <span className="meta">
        <em>
          {items === 0 ? 0 : (page - 1) * size + 1} -{" "}
          {Math.min(page * size, items)}
        </em>{" "}
        of <em>{items}</em> results
      </span>
      <nav>
        <ul>
          <li>
            <Link
              className={page > 1 ? "enabled" : "disabled"}
              onClick={(e) => {
                if (page <= 1) {
                  e.preventDefault();
                }
              }}
              to={{
                search: getUpdatedSearchString("page", `${page - 1}`),
              }}
            >
              <span>&lt;</span>
            </Link>
          </li>
          {page > 1 && (
            <>
              <li>
                <Link
                  to={{
                    search: getUpdatedSearchString("page", "1"),
                  }}
                >
                  1
                </Link>
              </li>
              <li className="ellipsis">...</li>
            </>
          )}
          <li>
            <Link
              className="current-page"
              to={{
                search: getUpdatedSearchString("page", `${page}`),
              }}
            >
              {page}
            </Link>
          </li>
          {page < pages && (
            <>
              <li className="ellipsis">...</li>
              <li>
                <Link
                  to={{
                    search: getUpdatedSearchString("page", `${pages}`),
                  }}
                >
                  {pages}
                </Link>
              </li>
            </>
          )}
          <li>
            <Link
              className={page < pages ? "enabled" : "disabled"}
              onClick={(e) => {
                if (page >= pages) {
                  e.preventDefault();
                }
              }}
              to={{
                search: getUpdatedSearchString("page", `${page + 1}`),
              }}
            >
              <span>&gt;</span>
            </Link>
          </li>
        </ul>
      </nav>
    </div>
  );
};

export default Pagination;
