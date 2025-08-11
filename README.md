# Personal Expense Tracker API

A simple and efficient personal expense tracking REST API built with Go, Gin framework, and SQLite database. Features include expense management, CSV export, statistics dashboard, and interactive charts.

## Features

- ✅ **CRUD Operations** - Create, Read, Update, Delete expenses
- ✅ **Date Filtering** - Filter expenses by date range
- ✅ **CSV Export** - Export all expenses to CSV format
- ✅ **Statistics Dashboard** - Monthly expense analytics with charts
- ✅ **Swagger Documentation** - Interactive API documentation
- ✅ **SQLite Database** - Lightweight, file-based database (pure Go)
- ✅ **REST API** - JSON-based REST endpoints

## Tech Stack

- **Backend**: Go 1.21+
- **Framework**: Gin Web Framework
- **Database**: SQLite (modernc.org/sqlite - pure Go)
- **Documentation**: Swagger UI
- **Charts**: Chart.js
- **CSV**: Go standard library

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Git

### Installation

1. **Clone or create the project**
```bash
mkdir expense-tracker
cd expense-tracker
```

2. **Initialize Go module**
```bash
go mod init expense-tracker
```

3. **Install dependencies**
```bash
go get github.com/gin-gonic/gin
go get modernc.org/sqlite
go get github.com/swaggo/files
go get github.com/swaggo/gin-swagger
```

4. **Create main.go** (copy the provided code)

5. **Run the application**
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Expenses

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/expenses` | Get all expenses (optional date filter) |
| `POST` | `/expenses` | Create new expense |
| `PUT` | `/expenses/{id}` | Update expense by ID |
| `DELETE` | `/expenses/{id}` | Delete expense by ID |
| `GET` | `/expenses/export` | Export expenses to CSV |

### Analytics

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/stats` | Get expense statistics (total + monthly breakdown) |
| `GET` | `/dashboard` | Interactive dashboard with charts |

### Documentation

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/swagger/index.html` | Swagger UI documentation |
| `GET` | `/api/swagger.json` | Swagger JSON specification |

## Usage Examples

### 1. Create New Expense

```bash
curl -X POST http://localhost:8080/expenses \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Lunch",
    "amount": 50000,
    "description": "Nasi Padang with friends"
  }'
```

### 2. Get All Expenses

```bash
curl http://localhost:8080/expenses
```

### 3. Filter Expenses by Date

```bash
curl "http://localhost:8080/expenses?start=2025-08-01&end=2025-08-31"
```

### 4. Update Expense

```bash
curl -X PUT http://localhost:8080/expenses/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Dinner",
    "amount": 75000,
    "description": "Restaurant dinner"
  }'
```

### 5. Delete Expense

```bash
curl -X DELETE http://localhost:8080/expenses/1
```

### 6. Get Statistics

```bash
curl http://localhost:8080/stats
```

Response:
```json
{
  "total_expenses": 125000,
  "total_per_month": {
    "2025-08": 125000
  }
}
```

### 7. Export to CSV

```bash
curl http://localhost:8080/expenses/export
```

Downloads `expenses_export.csv` file.

## Data Model

### Expense Object

```json
{
  "id": 1,
  "title": "Lunch",
  "amount": 50000,
  "date": "2025-08-11T12:00:00Z",
  "description": "Nasi Padang with friends"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `id` | Integer | Auto-generated unique identifier |
| `title` | String | Expense title/name |
| `amount` | Float | Expense amount in currency |
| `date` | DateTime | Auto-generated timestamp (RFC3339) |
| `description` | String | Optional expense description |

## Web Interface

### Dashboard
Visit `http://localhost:8080/dashboard` for an interactive dashboard featuring:
- Monthly expense chart (Chart.js)
- Visual analytics
- Responsive design

### API Documentation
Visit `http://localhost:8080/swagger/index.html` for:
- Interactive API documentation
- Try-it-out functionality
- Request/response examples

## Database

- **Type**: SQLite (file-based)
- **Location**: `./expenses.db` (auto-created)
- **Schema**: Single table with auto-incrementing ID

```sql
CREATE TABLE expenses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT,
    amount REAL,
    date TEXT,
    description TEXT
);
```

## Development

### Project Structure

```
expense-tracker/
├── main.go          # Main application file
├── go.mod           # Go module file
├── go.sum           # Go dependencies
├── expenses.db      # SQLite database (auto-created)
└── expenses_export.csv # CSV export (generated)
```

### Adding New Features

1. **Add new routes** in the main function
2. **Update Swagger JSON** for documentation
3. **Test endpoints** using curl or Swagger UI

### Production Deployment

1. **Set Gin to release mode**:
```bash
export GIN_MODE=release
```

2. **Build binary**:
```bash
go build -o expense-tracker main.go
```

3. **Run binary**:
```bash
./expense-tracker
```

## Error Handling

The API returns appropriate HTTP status codes:

- `200` - Success
- `201` - Created
- `204` - No Content (for deletes)
- `400` - Bad Request (invalid JSON)
- `500` - Internal Server Error (database issues)

Example error response:
```json
{
  "error": "invalid JSON format"
}
```