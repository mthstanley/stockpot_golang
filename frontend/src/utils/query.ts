import { useCallback } from "react";
import { useSearchParams } from "react-router";

export const getQueryInt = (
  searchParams: URLSearchParams,
  key: string,
  def: number,
) => {
  const rawValue = searchParams.get(key);
  const value = rawValue ? parseInt(rawValue, 10) : def;
  return isNaN(value) ? def : value;
};

/**
 * Reads and writes the `search` query param. Setting an empty search removes
 * the param, and any new search goes back to the first page.
 */
export const useSearchQuery = () => {
  const [searchParams, setSearchParams] = useSearchParams();
  const search = searchParams.get("search") ?? "";

  const setSearch = useCallback(
    (query: string) => {
      setSearchParams((params) => {
        if (query) {
          params.set("search", query);
        } else {
          params.delete("search");
        }
        params.delete("page");
        return params;
      });
    },
    [setSearchParams],
  );

  return [search, setSearch] as const;
};
