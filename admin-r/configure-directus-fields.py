#!/usr/bin/env python3
"""
VYTA - Configure Directus Product Fields
Run this script to set up friendly labels, help text, and defaults for product fields.

Usage: python3 configure-directus-fields.py
"""

import requests
import json
import sys

# Configuration
DIRECTUS_URL = input("Directus URL (default: http://localhost:8055): ").strip() or "http://localhost:8055"
ADMIN_EMAIL = input("Admin Email: ").strip()
ADMIN_PASSWORD = input("Admin Password: ").strip()

if not ADMIN_EMAIL or not ADMIN_PASSWORD:
    print("Error: Email and password are required")
    sys.exit(1)

# Step 1: Get Auth Token
print("\n1. Getting auth token...")
try:
    auth_res = requests.post(f"{DIRECTUS_URL}/auth/login", json={
        "email": ADMIN_EMAIL,
        "password": ADMIN_PASSWORD
    }, timeout=10)
    auth_res.raise_for_status()
    token = auth_res.json()["data"]["access_token"]
    headers = {"Authorization": f"Bearer {token}", "Content-Type": "application/json"}
    print("   ✓ Authenticated successfully")
except Exception as e:
    print(f"   ✗ Login failed: {e}")
    sys.exit(1)

# Step 2: Configure Fields
print("\n2. Configuring product fields...")

field_configs = [
    {
        "field": "name",
        "meta": {
            "field": "name",
            "type": "string",
            "schema": {"is_nullable": False},
            "meta": {
                "interface": "input",
                "label": "Product Name",
                "required": True,
                "note": "Enter the product name",
                "sort": 1
            }
        }
    },
    {
        "field": "category",
        "meta": {
            "field": "category",
            "type": "string",
            "meta": {
                "interface": "select-dropdown",
                "label": "Category",
                "required": True,
                "options": {
                    "choices": [
                        {"text": "Protein", "value": "protein"},
                        {"text": "Creatine", "value": "creatine"},
                        {"text": "Pre-Workout", "value": "pre_workout"},
                        {"text": "Vitamins", "value": "vitamin"},
                        {"text": "Minerals", "value": "mineral"},
                        {"text": "Amino Acids", "value": "amino_acids"},
                        {"text": "Adaptogens", "value": "adaptogen"},
                        {"text": "Nootropics", "value": "nootropic"},
                        {"text": "Electrolytes", "value": "electrolytes"},
                        {"text": "Sleep Support", "value": "sleep_support"},
                        {"text": "Probiotics", "value": "probiotic"},
                        {"text": "Collagen", "value": "collagen"},
                        {"text": "Greens", "value": "greens"},
                        {"text": "Fiber", "value": "fiber"},
                        {"text": "Omega-3", "value": "omega3"},
                        {"text": "Multivitamin", "value": "multivitamin"},
                    ]
                },
                "note": "Select product category",
                "sort": 2
            }
        }
    },
    {
        "field": "brand",
        "meta": {
            "field": "brand",
            "type": "string",
            "meta": {
                "interface": "input",
                "label": "Brand",
                "required": False,
                "note": "Brand or manufacturer name",
                "sort": 3
            }
        }
    },
    {
        "field": "price",
        "meta": {
            "field": "price",
            "type": "decimal",
            "meta": {
                "interface": "input",
                "label": "Price (USD)",
                "required": True,
                "options": {"prefix": "$", "min": 0, "step": 0.01},
                "note": "Product selling price",
                "sort": 4
            }
        }
    },
    {
        "field": "sku",
        "meta": {
            "field": "sku",
            "type": "string",
            "meta": {
                "interface": "input",
                "label": "SKU",
                "required": False,
                "note": "Unique product code (e.g., PROTEIN-001)",
                "sort": 10
            }
        }
    },
    {
        "field": "stock_quantity",
        "meta": {
            "field": "stock_quantity",
            "type": "integer",
            "schema": {"default_value": 0},
            "meta": {
                "interface": "input",
                "label": "Stock Quantity",
                "required": False,
                "options": {"min": 0},
                "note": "Current stock level",
                "sort": 11
            }
        }
    },
    {
        "field": "reorder_level",
        "meta": {
            "field": "reorder_level",
            "type": "integer",
            "schema": {"default_value": 5},
            "meta": {
                "interface": "input",
                "label": "Reorder Level",
                "required": False,
                "options": {"min": 0},
                "note": "Alert when stock falls below this level",
                "sort": 12
            }
        }
    },
    {
        "field": "cost_price",
        "meta": {
            "field": "cost_price",
            "type": "decimal",
            "meta": {
                "interface": "input",
                "label": "Cost Price (USD)",
                "required": False,
                "options": {"prefix": "$", "min": 0, "step": 0.01},
                "note": "Your cost per unit (for profit tracking)",
                "sort": 13
            }
        }
    },
    {
        "field": "supplier",
        "meta": {
            "field": "supplier",
            "type": "string",
            "meta": {
                "interface": "input",
                "label": "Supplier",
                "required": False,
                "note": "Supplier or vendor name",
                "sort": 14
            }
        }
    },
    {
        "field": "is_active",
        "meta": {
            "field": "is_active",
            "type": "boolean",
            "schema": {"default_value": True},
            "meta": {
                "interface": "boolean",
                "label": "Active",
                "required": False,
                "note": "Show this product in the catalog",
                "sort": 15
            }
        }
    },
    {
        "field": "description",
        "meta": {
            "field": "description",
            "type": "text",
            "meta": {
                "interface": "input-multiline",
                "label": "Description",
                "required": False,
                "note": "Product description",
                "sort": 5
            }
        }
    },
    {
        "field": "image_url",
        "meta": {
            "field": "image_url",
            "type": "string",
            "meta": {
                "interface": "input",
                "label": "Image URL",
                "required": False,
                "note": "Product image URL (https://...)",
                "sort": 6
            }
        }
    },
]

success_count = 0
error_count = 0

for config in field_configs:
    field_name = config["field"]
    try:
        # Try to update existing field
        res = requests.patch(
            f"{DIRECTUS_URL}/fields/products/{field_name}",
            headers=headers,
            json=config["meta"],
            timeout=10
        )
        if res.status_code == 200:
            print(f"   ✓ {field_name} configured")
            success_count += 1
        elif res.status_code == 404:
            # Field might not exist yet, try to create
            res2 = requests.post(
                f"{DIRECTUS_URL}/fields/products",
                headers=headers,
                json=config["meta"],
                timeout=10
            )
            if res2.status_code in [200, 201]:
                print(f"   ✓ {field_name} created and configured")
                success_count += 1
            else:
                print(f"   ✗ {field_name}: {res2.status_code} - {res2.text[:100]}")
                error_count += 1
        else:
            print(f"   ✗ {field_name}: {res.status_code} - {res.text[:100]}")
            error_count += 1
    except Exception as e:
        print(f"   ✗ {field_name}: {e}")
        error_count += 1

# Summary
print(f"\n{'='*50}")
print(f"Done! {success_count} fields configured, {error_count} errors")
print(f"\nOpen Directus admin: {DIRECTUS_URL}")
print("Go to Content → products to see the updated form")
