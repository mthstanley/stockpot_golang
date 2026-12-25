import React, {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

const useDebounce = (value: string, delay: number) => {
  const [debouncedValue, setDebouncedValue] = useState(value);

  useEffect(() => {
    const handler = setTimeout(() => setDebouncedValue(value), delay);
    return () => clearTimeout(handler);
  }, [value, delay]);

  return debouncedValue;
};

interface SearchableDropdownProps<T> {
  fetchOptions: (query: string) => Promise<T[]>;
  displayValue: (item: T) => string;
  getKey: (item: T) => React.Key;
  renderOption?: (item: T) => React.ReactNode;
  placeholder?: string;
  minQueryLength?: number;
  onSelect: (item: T) => void;
}

const SearchableDropdown = React.forwardRef(
  <T,>(
    props: SearchableDropdownProps<T>,
    ref: React.ForwardedRef<HTMLInputElement>,
  ) => {
    const [query, setQuery] = useState("");
    const [options, setOptions] = useState<T[]>([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [showDropdown, setShowDropdown] = useState(false);
    const [focusedIndex, setFocusedIndex] = useState(-1);

    const dropdownRef = useRef<HTMLDivElement>(null);
    const listRef = useRef<HTMLUListElement>(null);

    const debouncedQuery = useDebounce(query, 300);

    const {
      fetchOptions,
      displayValue,
      getKey,
      renderOption,
      placeholder = "Search...",
      minQueryLength = 2,
      onSelect,
    } = props;
    useEffect(() => {
      if (debouncedQuery.trim().length < minQueryLength) {
        setOptions([]);
        setShowDropdown(false);
        setFocusedIndex(-1);
        return;
      }

      const fetchData = async () => {
        setLoading(true);
        setError(null);
        try {
          const results = await fetchOptions(debouncedQuery.trim());
          setOptions(results || []);
          setShowDropdown(true);
        } catch (err) {
          console.error(err);
          setError(
            err instanceof Error ? err.message : "Failed to load options",
          );
          setOptions([]);
        } finally {
          setLoading(false);
          setFocusedIndex(-1);
        }
      };

      fetchData();
    }, [debouncedQuery, fetchOptions, minQueryLength]);

    useEffect(() => {
      const handleClickOutside = (e: MouseEvent) => {
        if (
          dropdownRef.current &&
          !dropdownRef.current.contains(e.target as Node)
        ) {
          setShowDropdown(false);
        }
      };
      document.addEventListener("mousedown", handleClickOutside);
      return () =>
        document.removeEventListener("mousedown", handleClickOutside);
    }, []);

    // Keep the highlighted option visible as it moves past the list's edges
    useEffect(() => {
      if (focusedIndex < 0) return;
      const option =
        listRef.current?.querySelectorAll('[role="option"]')[focusedIndex];
      option?.scrollIntoView({ block: "nearest" });
    }, [focusedIndex]);

    const handleSelect = useCallback(
      (item: T) => {
        setQuery("");
        setShowDropdown(false);
        setOptions([]);
        setFocusedIndex(-1);
        onSelect(item);
      },
      [onSelect],
    );

    const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
      if (!showDropdown || options.length === 0) return;

      switch (e.key) {
        case "ArrowDown":
          e.preventDefault();
          setFocusedIndex((prev) => (prev + 1) % options.length);
          break;
        case "ArrowUp":
          e.preventDefault();
          setFocusedIndex(
            (prev) => (prev - 1 + options.length) % options.length,
          );
          break;
        case "Enter":
          e.preventDefault();
          if (focusedIndex >= 0) handleSelect(options[focusedIndex]);
          break;
        case "Escape":
          setShowDropdown(false);
          break;
      }
    };

    const renderedOptions = useMemo(() => {
      if (loading) return <li className="status">Loading...</li>;
      if (error) return <li className="status error">{error}</li>;
      if (!loading && options.length === 0 && query.length >= minQueryLength)
        return <li className="status">No results found</li>;

      return options.map((option, index) => {
        const isSelected = index === focusedIndex;
        return (
          <li
            key={getKey(option)}
            role="option"
            aria-selected={isSelected}
            onClick={() => handleSelect(option)}
            // mousemove, not mouseenter: scrolling the list under a still
            // pointer fires mouseenter and would steal the keyboard highlight
            onMouseMove={() => setFocusedIndex(index)}
            className={isSelected ? "selected" : undefined}
          >
            {renderOption ? renderOption(option) : displayValue(option)}
          </li>
        );
      });
    }, [
      loading,
      error,
      options,
      focusedIndex,
      query,
      renderOption,
      displayValue,
      getKey,
      handleSelect,
      minQueryLength,
    ]);

    return (
      <div ref={dropdownRef} className="searchable-dropdown">
        <input
          ref={ref}
          type="text"
          className="search"
          placeholder={placeholder}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onFocus={() => {
            if (query.length >= minQueryLength && options.length > 0)
              setShowDropdown(true);
          }}
          onKeyDown={handleKeyDown}
          aria-autocomplete="list"
          aria-expanded={showDropdown}
          aria-controls="dropdown-listbox"
        />

        {showDropdown && (
          <ul
            ref={listRef}
            id="dropdown-listbox"
            className="options"
            role="listbox"
            aria-label="Search results"
          >
            {renderedOptions}
          </ul>
        )}
      </div>
    );
  },
) as <T>(
  props: SearchableDropdownProps<T> & React.RefAttributes<HTMLInputElement>,
) => JSX.Element;

export default SearchableDropdown;
