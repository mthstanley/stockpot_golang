import { FormEvent, useEffect, useState } from "react";

interface SearchBarProps {
  /** The current search, e.g. from the URL. The box resets to it when it changes. */
  value?: string;
  /** Called with the trimmed query when the form is submitted. */
  onSearch: (query: string) => void;
  /** Accessible name for the search box. */
  label: string;
  placeholder?: string;
}

const SearchBar = ({
  value = "",
  onSearch,
  label,
  placeholder,
}: SearchBarProps) => {
  const [query, setQuery] = useState(value);

  // Keep the box in sync when the value changes, e.g. on back/forward.
  useEffect(() => {
    setQuery(value);
  }, [value]);

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    onSearch(query.trim());
  };

  return (
    <form className="search" role="search" onSubmit={handleSubmit}>
      <input
        className="search"
        type="search"
        name="search"
        aria-label={label}
        placeholder={placeholder ?? label}
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
    </form>
  );
};

export default SearchBar;
