# VYTA Admin - Product Manager

A professional product management interface for the VYTA Kiosk AI system.

## Features

- **Dashboard**: Overview of product statistics and recent items
- **Product Management**: Full CRUD operations for supplements
- **Category Filtering**: Quick filter by product category
- **Search**: Real-time search across name, description, and brand
- **Grid/List Views**: Toggle between card and list layouts
- **Rich Product Data**: Manage dietary labels, allergens, benefits, and nutrition info
- **Image Preview**: Live preview of product images
- **Responsive Design**: Works on desktop and mobile

## Quick Start

### Prerequisites

- Node.js 18+ installed
- Directus running on port 8055

### Setup

1. Navigate to the admin app directory:
   ```bash
   cd admin-r/admin-app
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Start the development server:
   ```bash
   npm run dev
   ```

4. Open in browser:
   ```
   http://localhost:3001
   ```

### Login

Use your Directus admin credentials:
- Email: Your Directus admin email
- Password: Your Directus admin password

## Architecture

```
admin-r/
├── admin-app/           # Standalone Vue.js admin panel
│   ├── src/
│   │   ├── App.vue      # Main application component
│   │   └── main.js      # Entry point
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
└── extensions/          # Directus extensions (optional)
    └── modules/
        └── product-manager/
```

## API Integration

The admin app connects to Directus API at `http://localhost:8055`:

- `GET /items/products` - Fetch all products
- `POST /items/products` - Create new product
- `PATCH /items/products/:id` - Update product
- `DELETE /items/products/:id` - Delete product
- `POST /auth/login` - Authenticate user

## Product Schema

```javascript
{
  id: UUID,
  name: String,
  description: String,
  category: String,
  brand: String,
  price: Decimal,
  image_url: String,
  attributes: {
    dietary_labels: Array,
    allergens: Array,
    benefits: Array,
    protein_g: Number,
    caffeine_mg: Number,
    servings: Number,
    contains_whey: Boolean,
    contains_lactose: Boolean,
    contains_gluten: Boolean
  },
  created_at: Timestamp
}
```

## Available Categories

- Protein
- Creatine
- Pre-Workout
- Vitamins
- Minerals
- Amino Acids
- Adaptogens
- Nootropics
- Electrolytes
- Sleep Support
- Probiotics
- Collagen
- Greens
- Fiber
- Omega-3
- Multivitamins

## Building for Production

```bash
npm run build
```

The built files will be in the `dist/` directory.

## Troubleshooting

### API Connection Issues

1. Ensure Directus is running: `docker-compose up directus`
2. Check the API status indicator in the top-right corner
3. Verify the API URL in `src/App.vue` matches your Directus instance

### Authentication Errors

1. Make sure you're using valid Directus credentials
2. Check if the user has admin privileges
3. Clear localStorage and try again

### Image Not Loading

1. Verify the image URL is accessible
2. Check if the URL uses HTTPS (required for mixed content)
3. Ensure the image server allows CORS
