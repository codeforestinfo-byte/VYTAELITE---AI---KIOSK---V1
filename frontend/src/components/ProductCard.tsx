import { Link } from "react-router-dom";
import { Product } from "../lib/types";

export default function ProductCard({ product }: { product: Product }) {
  return (
    <Link
      to={`/products/${product.id}`}
      className="block bg-white border border-gray-200 rounded-xl p-4 shadow-sm hover:shadow-md transition-shadow"
    >
      <h3 className="font-semibold text-gray-900 mb-1">{product.name}</h3>
      <p className="text-sm text-gray-500 mb-2">{product.brand}</p>
      <div className="flex justify-between items-center">
        <span className="text-lg font-bold text-green-600">${product.price.toFixed(2)}</span>
        <span className="text-xs text-gray-500 bg-gray-100 px-2 py-1 rounded">
          {product.category.replace(/_/g, " ")}
        </span>
      </div>
    </Link>
  );
}
