import { Link } from "react-router-dom";
import { Recommendation } from "../lib/types";

export default function RecommendationCard({ rec }: { rec: Recommendation }) {
  return (
    <Link
      to={`/products/${rec.product_id}`}
      className="block bg-white border border-gray-200 rounded-xl p-5 shadow-sm hover:shadow-md transition-shadow"
    >
      <div className="flex justify-between items-start mb-2">
        <div>
          <h3 className="font-semibold text-gray-900">{rec.name}</h3>
          <p className="text-sm text-gray-500">{rec.brand}</p>
        </div>
        <span className="bg-blue-100 text-blue-700 text-xs font-medium px-2.5 py-1 rounded-full">
          Score: {rec.score}
        </span>
      </div>
      <div className="flex justify-between items-center mt-3">
        <span className="text-lg font-bold text-green-600">${rec.price.toFixed(2)}</span>
        <span className="text-xs text-gray-500 bg-gray-100 px-2 py-1 rounded">
          {rec.category.replace(/_/g, " ")}
        </span>
      </div>
      <p className="text-sm text-gray-600 mt-2">{rec.reason}</p>
    </Link>
  );
}
