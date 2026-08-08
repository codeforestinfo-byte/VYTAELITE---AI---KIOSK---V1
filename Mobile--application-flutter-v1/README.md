# VYTA Mobile App

Flutter companion app for the VYTA AI-powered wellness platform.

## Prerequisites

- Flutter 3.22+ (Dart 3.5+)
- Backend API running (see `../backend/`)

## Architecture

The mobile app communicates **only with the backend API**. The backend handles all Supabase interactions. No Supabase credentials needed in the mobile app.

```
Mobile App  -->  Backend API  -->  Supabase
  (Flutter)       (FastAPI)      (Auth + DB)
```

## Setup

### 1. Install dependencies

```bash
cd mobile
flutter pub get
```

### 2. Configure environment

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

```
API_BASE_URL=http://localhost:8000/api/v1
```

### 3. Run database migration

Execute `backend/migrations/002_add_kiosk_tables.sql` against your Supabase database.

### 4. Run the app

```bash
flutter run
```

## File Structure

```
lib/
├── config/          # Environment, theme
├── models/          # Data models
├── providers/       # Riverpod state management
├── repositories/    # Data access layer
├── services/        # API service (Dio)
├── screens/         # UI screens
├── widgets/         # Reusable widgets
└── utils/           # Validators, constants
```

## Key Features

- **Backend-only auth** - All auth goes through the backend API
- **Wellness Onboarding** - 7-step assessment wizard
- **QR Code Display** - 60-second rotating QR for kiosk login
- **Kiosk PIN** - 4-6 digit PIN for phone-free kiosk access
- **Recommendation History** - View past kiosk sessions

## API Endpoints Used

| Endpoint | Method | Purpose |
|---|---|---|
| `/api/v1/auth/register` | POST | Register new user |
| `/api/v1/auth/login` | POST | Login with email/password |
| `/api/v1/auth/set-pin` | POST | Set kiosk PIN |
| `/api/v1/auth/login-pin` | POST | Login with email + PIN |
| `/api/v1/auth/generate-qr` | POST | Generate QR token |
| `/api/v1/auth/verify-qr` | POST | Verify QR at kiosk |
| `/api/v1/auth/me` | GET | Get current user info |
| `/api/v1/auth/forgot-password` | POST | Reset password email |
| `/api/v1/profile` | GET | Get wellness profile |
| `/api/v1/profile` | PUT | Save/update profile |
| `/api/v1/recommendations/generate` | POST | Generate recommendations |
| `/api/v1/recommendations/history` | GET | Get recommendation history |
| `/api/v1/recommendations/history/{id}` | GET | Get session details |
