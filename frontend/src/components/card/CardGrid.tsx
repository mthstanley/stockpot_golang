import React from "react";
import Pagination, { PaginationProps } from "../navigation/Pagination";

export interface CardGridProps<T> {
  items: T[];
  renderItem: (item: T) => React.ReactNode;
  pagination: PaginationProps;
}

const CardGrid = <T,>({ items, renderItem, pagination }: CardGridProps<T>) => {
  return (
    <>
      <ul className="card-grid">
        {items.map((item: T, i: number) => (
          <li key={i}>{renderItem(item)}</li>
        ))}
      </ul>
      <Pagination {...pagination} />
    </>
  );
};

export default CardGrid;
