import { useState, useEffect } from "react";
import { useParams, Link } from "react-router-dom";
import { api } from "../lib/api";
import { Product } from "../lib/types";

export default function ProductDetailPage() {
  const { id } = useParams<{ id: string }>();
  const [product, setProduct] = useState<Product | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!id) return;
    const fetchProduct = async () => {
      setLoading(true);
      try {
        const res = await api.products.get(id);
        setProduct(res);
      } catch (err: any) {
        setError(err.message || "Failed to load product");
      } finally {
        setLoading(false);
      }
    };
    fetchProduct();
  }, [id]);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  if (error || !product) {
    return (
      <div className="max-w-2xl mx-auto py-12 px-4">
        <div className="bg-red-50 text-red-600 p-4 rounded-lg text-center">
          {error || "Product not found"}
        </div>
      </div>
    );
  }

  const attributes = product.attributes || {};

  return (
    <div className="max-w-3xl mx-auto py-8 px-4">
      <Link to="/recommendations" className="text-blue-600 hover:underline text-sm mb-4 inline-block">
        &larr; Back to Recommendations
      </Link>
      <div className="bg-white border border-gray-200 rounded-xl p-6 shadow-sm">
        <div className="flex justify-between items-start mb-4">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">{product.name}</h1>
            <p className="text-gray-500">{product.brand}</p>
          </div>
          <span className="text-2xl font-bold text-green-600">${product.price.toFixed(2)}</span>
        </div>

        <span className="inline-block bg-blue-100 text-blue-700 text-xs font-medium px-2.5 py-1 rounded-full mb-4">
          {product.category.replace(/_/g, " ")}
        </span>

        {product.description && (
          <p className="text-gray-700 mb-6">{product.description}</p>
        )}

        <h3 className="font-semibold text-gray-900 mb-3">Product Details</h3>
        <div className="grid grid-cols-2 gap-3">
          {Object.entries(attributes).map(([key, value]) => {
            if (typeof value === "boolean") {
              return (
                <div key={key} className="flex items-center gap-2">
                  <span className={`w-2 h-2 rounded-full ${value ? "bg-green-500" : "bg-gray-300"}`}></span>
                  <span className="text-sm text-gray-600">{key.replace(/_/g, " ")}</span>
                </div>
              );
            }
            if (Array.isArray(value)) {
              return (
                <div key={key} className="col-span-2">
                  <span className="text-sm font-medium text-gray-700">{key.replace(/_/g, " ")}: </span>
                  <span className="text-sm text-gray-600">{value.join(", ")}</span>
                </div>
              );
            }
            return (
              <div key={key}>
                <span className="text-sm font-medium text-gray-700">{key.replace(/_/g, " ")}: </span>
                <span className="text-sm text-gray-600">{String(value)}</span>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
