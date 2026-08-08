class Product {
  final String id;
  final String name;
  final String? description;
  final String category;
  final String? brand;
  final double price;
  final String? imageUrl;
  final Map<String, dynamic> attributes;

  const Product({
    required this.id,
    required this.name,
    this.description,
    required this.category,
    this.brand,
    required this.price,
    this.imageUrl,
    this.attributes = const {},
  });

  factory Product.fromJson(Map<String, dynamic> json) {
    return Product(
      id: json['id'] as String,
      name: json['name'] as String,
      description: json['description'] as String?,
      category: json['category'] as String,
      brand: json['brand'] as String?,
      price: (json['price'] as num).toDouble(),
      imageUrl: json['image_url'] as String?,
      attributes: Map<String, dynamic>.from(json['attributes'] ?? {}),
    );
  }

  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        'description': description,
        'category': category,
        'brand': brand,
        'price': price,
        'image_url': imageUrl,
        'attributes': attributes,
      };
}
