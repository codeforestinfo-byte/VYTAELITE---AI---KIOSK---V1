class Recommendation {
  final String productId;
  final String name;
  final String brand;
  final String category;
  final double price;
  final String? imageUrl;
  final double score;
  final String reason;

  const Recommendation({
    required this.productId,
    required this.name,
    required this.brand,
    required this.category,
    required this.price,
    this.imageUrl,
    required this.score,
    required this.reason,
  });

  factory Recommendation.fromJson(Map<String, dynamic> json) {
    return Recommendation(
      productId: json['product_id'] as String,
      name: json['name'] as String,
      brand: json['brand'] as String,
      category: json['category'] as String,
      price: (json['price'] as num).toDouble(),
      imageUrl: json['image_url'] as String?,
      score: (json['score'] as num).toDouble(),
      reason: json['reason'] as String,
    );
  }

  Map<String, dynamic> toJson() => {
        'product_id': productId,
        'name': name,
        'brand': brand,
        'category': category,
        'price': price,
        'image_url': imageUrl,
        'score': score,
        'reason': reason,
      };
}
