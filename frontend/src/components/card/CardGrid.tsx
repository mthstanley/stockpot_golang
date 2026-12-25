import React from "react";
import Pagination, { PaginationProps } from "../navigation/Pagination";

export interface CardGridProps<T> {
  items: T[];
  renderItem: (item: T) => React.ReactNode;
  /** Stable key for each item, so cards keep their state when items move. */
  getKey: (item: T) => React.Key;
  pagination: PaginationProps;
}

const CardGrid = <T,>({
  items,
  renderItem,
  getKey,
  pagination,
}: CardGridProps<T>) => {
  return (
    <>
      <ul className="card-grid">
        {items.map((item: T) => (
          <li key={getKey(item)}>{renderItem(item)}</li>
        ))}
      </ul>
      <Pagination {...pagination} />
    </>
  );
};

export default CardGrid;
