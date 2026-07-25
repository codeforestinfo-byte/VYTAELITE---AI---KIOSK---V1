import { useState, useEffect } from "react";
import { api } from "../lib/api";
import { Recommendation } from "../lib/types";
import RecommendationCard from "../components/RecommendationCard";

export default function RecommendationsPage() {
  const [recommendations, setRecommendations] = useState<Recommendation[]>([]);
  const [profileSummary, setProfileSummary] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const fetchRecommendations = async () => {
      setLoading(true);
      setError("");
      try {
        const res = await api.recommendations.generate();
        setRecommendations(res.recommendations);
        setProfileSummary(res.profile_summary || "");
      } catch (err: any) {
        setError(err.message || "Failed to load recommendations");
      } finally {
        setLoading(false);
      }
    };
    fetchRecommendations();
  }, []);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <div className="text-center">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto mb-4"></div>
          <p className="text-gray-500">Generating your personalized recommendations...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="max-w-2xl mx-auto py-12 px-4">
        <div className="bg-red-50 text-red-600 p-4 rounded-lg text-center">
          <p>{error}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="max-w-4xl mx-auto py-8 px-4">
      <h2 className="text-2xl font-bold text-gray-900 mb-2">Your Recommendations</h2>
      {profileSummary && (
        <p className="text-sm text-gray-500 mb-6">{profileSummary}</p>
      )}
      {recommendations.length === 0 ? (
        <div className="text-center py-12">
          <p className="text-gray-500">No recommendations available. Complete your profile first.</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {recommendations.map((rec) => (
            <RecommendationCard key={rec.product_id} rec={rec} />
          ))}
        </div>
      )}
    </div>
  );
}
