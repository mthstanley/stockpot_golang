import { useState } from "react";
import { ShoppingListAmount, ShoppingListItemResponse } from "../../utils/api";

const TO_TASTE = "to taste";

// Rounds away floating point noise from summed quantities, e.g. 0.1 + 0.2.
const formatQuantity = (quantity: number): string =>
  String(Number(quantity.toFixed(2)));

const formatAmount = ({ quantity, units }: ShoppingListAmount): string =>
  units === TO_TASTE ? TO_TASTE : `${formatQuantity(quantity)} ${units}`;

const formatAmounts = (item: ShoppingListItemResponse): string =>
  item.amounts.map(formatAmount).join(" + ");

// One line per ingredient. The contributing recipes are left out so the text
// pastes cleanly into a notes or shopping app.
const shoppingListText = (items: ShoppingListItemResponse[]): string =>
  items.map((item) => `${item.ingredient}: ${formatAmounts(item)}`).join("\n");

type CopyStatus = "copied" | "failed";

interface ShoppingListProps {
  items: ShoppingListItemResponse[];
}

const ShoppingList = ({ items }: ShoppingListProps) => {
  const [copyStatus, setCopyStatus] = useState<CopyStatus>();

  if (items.length === 0) {
    return <p className="empty">Add recipes to this plan to build a list.</p>;
  }

  const handleCopy = () => {
    navigator.clipboard
      .writeText(shoppingListText(items))
      .then(() => setCopyStatus("copied"))
      .catch((err) => {
        console.error(err);
        setCopyStatus("failed");
      });
  };

  return (
    <>
      <div className="shopping-actions">
        <button type="button" onClick={handleCopy}>
          Copy to clipboard
        </button>
        <p role="status" className={`copy-status ${copyStatus ?? ""}`}>
          {copyStatus === "copied" && "Copied!"}
          {copyStatus === "failed" && "Couldn't copy the list."}
        </p>
      </div>
      <ul className="shopping-list">
        {items.map((item) => (
          <li key={item.ingredient}>
            <span className="item">
              <span className="ingredient">{item.ingredient}</span>:{" "}
              {formatAmounts(item)}
            </span>
            <small className="from">{item.recipes.join(", ")}</small>
          </li>
        ))}
      </ul>
    </>
  );
};

export default ShoppingList;
