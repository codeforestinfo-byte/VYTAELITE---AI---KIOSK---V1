#!/usr/bin/env python3
"""
VYTA - Configure Directus Advertisement Fields
Run this script to set up friendly labels, help text, and proper interfaces
for the advertisements collection in Directus.

This ensures:
- media_type has a dropdown with "image" and "video" options
- video_id uses the file interface for easy video selection
- duration_seconds has helpful guidance text
- All fields have clear labels and descriptions

Usage: python3 configure-advertisements-fields.py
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

# Step 2: Check if advertisements collection exists
print("\n2. Checking advertisements collection...")
try:
    res = requests.get(f"{DIRECTUS_URL}/collections/advertisements", headers=headers, timeout=10)
    if res.status_code == 404:
        print("   ✗ Advertisements collection not found!")
        print("   Please create the 'advertisements' collection in Directus first.")
        sys.exit(1)
    elif res.status_code == 200:
        print("   ✓ Advertisements collection found")
    else:
        print(f"   ✗ Unexpected status: {res.status_code}")
        sys.exit(1)
except Exception as e:
    print(f"   ✗ Error checking collection: {e}")
    sys.exit(1)

# Step 3: Configure Fields
print("\n3. Configuring advertisement fields...")

field_configs = [
    {
        "field": "title",
        "meta": {
            "field": "title",
            "type": "string",
            "schema": {"is_nullable": False},
            "meta": {
                "interface": "input",
                "label": "Title",
                "required": True,
                "note": "Internal name for this advertisement",
                "sort": 1
            }
        }
    },
    {
        "field": "media_type",
        "meta": {
            "field": "media_type",
            "type": "string",
            "schema": {"default_value": "image", "is_nullable": False},
            "meta": {
                "interface": "select-dropdown",
                "label": "Media Type",
                "required": True,
                "options": {
                    "choices": [
                        {"text": "Image", "value": "image"},
                        {"text": "Video", "value": "video"}
                    ]
                },
                "note": "IMPORTANT: Select 'Video' if you are uploading a video file",
                "sort": 2
            }
        }
    },
    {
        "field": "image_id",
        "meta": {
            "field": "image_id",
            "type": "string",
            "meta": {
                "interface": "input",
                "label": "Image File ID",
                "required": False,
                "note": "Directus file UUID for image ads. Upload image to Directus Files first, then paste the UUID here.",
                "sort": 3
            }
        }
    },
    {
        "field": "video_id",
        "meta": {
            "field": "video_id",
            "type": "string",
            "meta": {
                "interface": "input",
                "label": "Video File ID",
                "required": False,
                "note": "CRITICAL: Upload video to Directus Files first, then copy-paste the file UUID here. The video will NOT play without this!",
                "sort": 4
            }
        }
    },
    {
        "field": "duration_seconds",
        "meta": {
            "field": "duration_seconds",
            "type": "integer",
            "schema": {"default_value": 10},
            "meta": {
                "interface": "input",
                "label": "Duration (seconds)",
                "required": False,
                "options": {"min": 1, "max": 300},
                "note": "How long to display this ad. For videos, set this to the video length or longer. The ad advances automatically after this time.",
                "sort": 5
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
                "note": "Only active ads will be shown on the kiosk screen",
                "sort": 6
            }
        }
    },
    {
        "field": "show_immediately",
        "meta": {
            "field": "show_immediately",
            "type": "boolean",
            "schema": {"default_value": True, "is_nullable": True},
            "meta": {
                "interface": "boolean",
                "label": "Show Immediately",
                "required": False,
                "note": "TURN ON to show ad right now (ignores start/end dates). TURN OFF to use scheduled dates below.",
                "sort": 7
            }
        }
    },
    {
        "field": "start_date",
        "meta": {
            "field": "start_date",
            "type": "timestamp",
            "schema": {"default_value": None, "is_nullable": True},
            "meta": {
                "interface": "datetime",
                "label": "Start Date (only used when Show Immediately is OFF)",
                "required": False,
                "note": "Set when the ad should start. Ignored if 'Show Immediately' is ON.",
                "sort": 8
            }
        }
    },
    {
        "field": "end_date",
        "meta": {
            "field": "end_date",
            "type": "timestamp",
            "schema": {"default_value": None, "is_nullable": True},
            "meta": {
                "interface": "datetime",
                "label": "End Date (only used when Show Immediately is OFF)",
                "required": False,
                "note": "Set when the ad should stop. Ignored if 'Show Immediately' is ON.",
                "sort": 9
            }
        }
    },
    {
        "field": "priority",
        "meta": {
            "field": "priority",
            "type": "integer",
            "schema": {"default_value": 0},
            "meta": {
                "interface": "input",
                "label": "Priority",
                "required": False,
                "options": {"min": 0, "max": 100},
                "note": "Higher priority ads are shown first. Default is 0.",
                "sort": 9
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
            f"{DIRECTUS_URL}/fields/advertisements/{field_name}",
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
                f"{DIRECTUS_URL}/fields/advertisements",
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
print(f"\n{'='*60}")
print(f"Done! {success_count} fields configured, {error_count} errors")
print(f"\nOpen Directus admin: {DIRECTUS_URL}")
print("Go to Content → Advertisements to see the updated form")
print("\n⚠️  IMPORTANT STEPS FOR VIDEO ADS:")
print("1. Upload your video file to Directus → File Library")
print("2. Copy the file UUID (it's in the URL when you view the file)")
print("3. Create/edit an advertisement record")
print("4. Set 'Media Type' to 'Video'")
print("5. Paste the file UUID into the 'Video File ID' field")
print("6. Set 'Duration' to match your video length (or longer)")
print("7. Turn ON 'Show Immediately' to display ad right away")
print("   OR turn it OFF and set Start/End dates for scheduled ads")
print("8. Make sure 'Active' is checked")
