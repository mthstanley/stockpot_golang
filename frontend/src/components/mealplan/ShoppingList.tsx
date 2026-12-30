import { ShoppingListAmount, ShoppingListItemResponse } from "../../utils/api";

const TO_TASTE = "to taste";

// Rounds away floating point noise from summed quantities, e.g. 0.1 + 0.2.
const formatQuantity = (quantity: number): string =>
  String(Number(quantity.toFixed(2)));

const formatAmount = ({ quantity, units }: ShoppingListAmount): string =>
  units === TO_TASTE ? TO_TASTE : `${formatQuantity(quantity)} ${units}`;

interface ShoppingListProps {
  items: ShoppingListItemResponse[];
}

const ShoppingList = ({ items }: ShoppingListProps) => {
  if (items.length === 0) {
    return <p className="empty">Add recipes to this plan to build a list.</p>;
  }

  return (
    <ul className="shopping-list">
      {items.map((item) => (
        <li key={item.ingredient}>
          <span className="item">
            <span className="ingredient">{item.ingredient}</span>:{" "}
            {item.amounts.map(formatAmount).join(" + ")}
          </span>
          <small className="from">{item.recipes.join(", ")}</small>
        </li>
      ))}
    </ul>
  );
};

export default ShoppingList;
