# Gatekeeper Application

A digital gatekeeper application designed to manage and streamline entry access for closed and private communities. The system enables landlords to generate entry requests with QR codes and allows invited guests to request entry through email-based authentication.

## Features

### For Landlords
- Create and manage entry requests
- Generate secure QR codes for authorized visitors
- Approve or deny guest entry requests
- View entry history and analytics
- Revoke active QR codes
- Support for single-entry, date-range, and recurring passes

### For Security Personnel
- Scan and validate QR codes in real-time
- View validated entry details
- Access entry logs

### For Guests
- Request entry via email
- Receive QR codes upon approval
- View entry request status

## Technology Stack

### Backend
- **Language:** Go 1.21+
- **Framework:** Gin
- **Database:** PostgreSQL
- **Authentication:** JWT
- **QR Code:** go-qrcode with HMAC signatures
- **Email:** SMTP via gomail

### Frontend
- **Framework:** React 18 with TypeScript
- **Build Tool:** Vite
- **Styling:** Tailwind CSS
- **Routing:** React Router v6
- **HTTP Client:** Axios
- **QR Scanner:** html5-qrcode

## Project Structure

```
gatekeeper-application/
├── backend/
│   ├── config/          # Configuration management
│   ├── controllers/     # API controllers
│   ├── database/        # Database connection and migrations
│   ├── middleware/      # Authentication middleware
│   ├── models/          # Data models
│   ├── routes/          # API routes
│   ├── services/        # Business logic services
│   ├── utils/           # Utility functions (JWT, QR code)
│   ├── .env.example     # Environment variables template
│   ├── go.mod           # Go module dependencies
│   └── main.go          # Application entry point
├── frontend/
│   ├── src/
│   │   ├── components/  # Reusable React components
│   │   ├── contexts/    # React contexts (Auth)
│   │   ├── pages/       # Page components
│   │   ├── services/    # API service layer
│   │   ├── App.tsx      # Main app component
│   │   └── main.tsx     # Application entry point
│   ├── index.html       # HTML template
│   ├── package.json     # npm dependencies
│   └── vite.config.ts   # Vite configuration
└── README.md            # This file
```

## Prerequisites

- Go 1.21 or higher
- Node.js 18.x or higher
- PostgreSQL 13 or higher
- SMTP server for email notifications (e.g., Gmail)

## Installation

### 1. Clone the Repository

```bash
git clone <repository-url>
cd gatekeeper-application
```

### 2. Backend Setup

```bash
cd backend

# Copy environment variables template
copy .env.example .env

# Edit .env file with your configuration
# Set database credentials, JWT secret, SMTP settings, etc.

# Install Go dependencies
go mod download

# Run database migrations (ensure PostgreSQL is running)
# Create database first:
# psql -U postgres
# CREATE DATABASE gatekeeper;
# \q

# Run the application
go run main.go
```

The backend server will start on `http://localhost:8080`

### 3. Frontend Setup

```bash
cd frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

The frontend development server will start on `http://localhost:3000`

## Environment Variables

### Backend (.env)

```env
# Server Configuration
PORT=8080
GIN_MODE=debug

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=gatekeeper
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
JWT_EXPIRATION_HOURS=24

# Email Configuration
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=your-email@gmail.com

# Application Configuration
APP_URL=http://localhost:8080
FRONTEND_URL=http://localhost:3000

# QR Code Configuration
QR_CODE_SIGNING_KEY=your-qr-code-signing-key-change-this
```

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - User login
- `GET /api/auth/verify-email` - Verify email address
- `POST /api/auth/forgot-password` - Request password reset
- `POST /api/auth/reset-password` - Reset password
- `GET /api/profile` - Get user profile (protected)

### Landlord Operations
- `POST /api/landlord/entry-requests` - Create entry request
- `GET /api/landlord/entry-requests` - Get all entry requests
- `GET /api/landlord/entry-requests/:id` - Get specific entry request
- `POST /api/landlord/entry-requests/:id/approve` - Approve request
- `POST /api/landlord/entry-requests/:id/deny` - Deny request
- `POST /api/landlord/entry-requests/:id/revoke` - Revoke QR code
- `GET /api/landlord/analytics` - Get analytics data
- `GET /api/landlord/entry-logs` - Get entry logs

### Security Operations
- `POST /api/security/validate-qr` - Validate QR code
- `GET /api/security/entry-logs` - Get entry logs

### Guest Operations
- `POST /api/guest-request` - Submit entry request (public)

## Usage Guide

### For Landlords

1. **Register** as a landlord at `/register`
2. **Login** to access the dashboard
3. **Create Entry Request:**
   - Click "Create Entry Request"
   - Fill in guest details and validity period
   - QR code is generated automatically
   - Guest receives QR code via email
4. **Manage Requests:**
   - View pending requests
   - Approve/deny guest requests
   - Revoke active QR codes if needed
5. **View Analytics:**
   - Monitor entry statistics
   - Review entry logs

### For Security Personnel

1. **Register** as security personnel
2. **Login** to access the scanner
3. **Scan QR Codes:**
   - Click "Start Scanning"
   - Point camera at QR code
   - View validation result instantly
   - Entry details displayed if valid

### For Guests

1. Visit `/guest-request`
2. Fill in the form with:
   - Landlord's email
   - Your details
   - Purpose of visit
   - Requested date/time
3. Wait for landlord approval
4. Receive QR code via email
5. Present QR code at gate

## Security Features

- JWT-based authentication
- Password hashing with bcrypt
- HMAC-SHA256 signatures for QR codes
- HTTPS/TLS encryption for all communications
- Session timeout (30 minutes)
- Email verification for new accounts
- Rate limiting on API endpoints
- SQL injection prevention via ORM
- XSS protection

## Development

### Backend Development

```bash
cd backend
go run main.go
```

### Frontend Development

```bash
cd frontend
npm run dev
```

### Building for Production

#### Backend
```bash
cd backend
go build -o gatekeeper.exe
```

#### Frontend
```bash
cd frontend
npm run build
```

## Database Schema

### Users Table
- id, email, password, name, phone, role, email_verified, properties

### Entry Requests Table
- id, landlord_id, guest_name, guest_email, guest_phone, purpose, status, entry_type, valid_from, valid_until

### QR Codes Table
- id, entry_request_id, code, signature, image_data, is_active, used_count, last_used_at

### Entry Logs Table
- id, entry_request_id, security_user_id, validation_time, result, guest_name, landlord_name, notes

## Troubleshooting

### Backend Issues

**Database Connection Error:**
- Ensure PostgreSQL is running
- Check database credentials in `.env`
- Verify database exists

**Email Not Sending:**
- Check SMTP credentials
- For Gmail, use App Password instead of regular password
- Enable "Less secure app access" if needed

### Frontend Issues

**API Connection Error:**
- Ensure backend is running on port 8080
- Check CORS configuration
- Verify API endpoint URLs

**Camera Not Working:**
- Grant camera permissions in browser
- Use HTTPS in production
- Check browser compatibility

## License

This project is proprietary software. All rights reserved.

## Support

For issues and questions, please contact the development team.
