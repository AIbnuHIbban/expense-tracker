package main

import (
	"database/sql"
	"encoding/csv"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "modernc.org/sqlite"
)

// Swagger JSON embedded
var swaggerJSON = `{
  "swagger": "2.0",
  "info": {
    "description": "Personal Expense Tracker dengan SQLite (pure Go) + CSV Export + Stats Dashboard",
    "title": "Personal Expense Tracker API",
    "version": "1.4"
  },
  "host": "localhost:8080",
  "basePath": "/",
  "paths": {
    "/expenses": {
      "get": {
        "summary": "List all expenses (optional date filter)",
        "parameters": [
          { "name": "start", "in": "query", "type": "string", "format": "date" },
          { "name": "end", "in": "query", "type": "string", "format": "date" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "type": "array", "items": { "$ref": "#/definitions/Expense" } } }
        }
      },
      "post": {
        "summary": "Add new expense",
        "parameters": [
          { "in": "body", "name": "expense", "schema": { "$ref": "#/definitions/Expense" } }
        ],
        "responses": {
          "201": { "description": "Created", "schema": { "$ref": "#/definitions/Expense" } }
        }
      }
    },
    "/expenses/{id}": {
      "put": {
        "summary": "Update expense",
        "parameters": [
          { "name": "id", "in": "path", "type": "integer", "required": true },
          { "in": "body", "name": "expense", "schema": { "$ref": "#/definitions/Expense" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/Expense" } }
        }
      },
      "delete": {
        "summary": "Delete expense",
        "parameters": [
          { "name": "id", "in": "path", "type": "integer", "required": true }
        ],
        "responses": {
          "204": { "description": "No Content" }
        }
      }
    },
    "/expenses/export": {
      "get": {
        "summary": "Export all expenses to CSV",
        "produces": ["text/csv"],
        "responses": {
          "200": { "description": "CSV file" }
        }
      }
    },
    "/stats": {
      "get": {
        "summary": "Get statistics of expenses (total + per month)",
        "responses": {
          "200": { "description": "Stats data" }
        }
      }
    }
  },
  "definitions": {
    "Expense": {
      "type": "object",
      "properties": {
        "id": { "type": "integer", "example": 1 },
        "title": { "type": "string", "example": "Makan Siang" },
        "amount": { "type": "number", "example": 50000 },
        "date": { "type": "string", "example": "2025-08-11T12:00:00Z" },
        "description": { "type": "string", "example": "Nasi padang ayam rendang" }
      }
    }
  }
}`

type Expense struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Amount      float64   `json:"amount"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
}

func main() {
	// Init SQLite (pure Go)
	db, err := sql.Open("sqlite", "./expenses.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Create table
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS expenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT,
		amount REAL,
		date TEXT,
		description TEXT
	)`)
	if err != nil {
		panic(err)
	}

	r := gin.Default()

	// Get expenses (optional filter)
	r.GET("/expenses", func(c *gin.Context) {
		start := c.Query("start")
		end := c.Query("end")

		query := "SELECT id, title, amount, date, description FROM expenses"
		args := []interface{}{}

		if start != "" && end != "" {
			query += " WHERE date BETWEEN ? AND ?"
			args = append(args, start, end)
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var list []Expense
		for rows.Next() {
			var e Expense
			var dateStr string
			rows.Scan(&e.ID, &e.Title, &e.Amount, &dateStr, &e.Description)
			e.Date, _ = time.Parse(time.RFC3339, dateStr)
			list = append(list, e)
		}
		c.JSON(http.StatusOK, list)
	})

	// Add expense
	r.POST("/expenses", func(c *gin.Context) {
		var e Expense
		if err := c.ShouldBindJSON(&e); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		e.Date = time.Now()
		_, err := db.Exec("INSERT INTO expenses (title, amount, date, description) VALUES (?, ?, ?, ?)",
			e.Title, e.Amount, e.Date.Format(time.RFC3339), e.Description)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, e)
	})

	// Update expense
	r.PUT("/expenses/:id", func(c *gin.Context) {
		id := c.Param("id")
		var e Expense
		if err := c.ShouldBindJSON(&e); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		_, err := db.Exec("UPDATE expenses SET title=?, amount=?, description=? WHERE id=?",
			e.Title, e.Amount, e.Description, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, e)
	})

	// Delete expense
	r.DELETE("/expenses/:id", func(c *gin.Context) {
		id := c.Param("id")
		_, err := db.Exec("DELETE FROM expenses WHERE id=?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	})

	// Export CSV
	r.GET("/expenses/export", func(c *gin.Context) {
		file, err := os.Create("expenses_export.csv")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		defer writer.Flush()

		writer.Write([]string{"ID", "Title", "Amount", "Date", "Description"})

		rows, err := db.Query("SELECT id, title, amount, date, description FROM expenses")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		for rows.Next() {
			var e Expense
			var dateStr string
			rows.Scan(&e.ID, &e.Title, &e.Amount, &dateStr, &e.Description)
			writer.Write([]string{
				strconv.Itoa(e.ID),
				e.Title,
				strconv.FormatFloat(e.Amount, 'f', 2, 64),
				dateStr,
				e.Description,
			})
		}

		c.File("expenses_export.csv")
	})

	// Stats
	r.GET("/stats", func(c *gin.Context) {
		var total float64
		db.QueryRow("SELECT IFNULL(SUM(amount),0) FROM expenses").Scan(&total)

		rows, err := db.Query(`
			SELECT strftime('%Y-%m', date) as month, SUM(amount)
			FROM expenses
			GROUP BY month
			ORDER BY month ASC`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		monthly := map[string]float64{}
		for rows.Next() {
			var month string
			var sum float64
			rows.Scan(&month, &sum)
			monthly[month] = sum
		}

		c.JSON(http.StatusOK, gin.H{
			"total_expenses":  total,
			"total_per_month": monthly,
		})
	})

	// Custom swagger JSON di path terpisah (biar ga konflik)
	r.GET("/api/swagger.json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", []byte(swaggerJSON))
	})

	// Swagger UI - pake custom JSON path
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.URL("http://localhost:8080/api/swagger.json")))

	// Dashboard HTML
	r.GET("/dashboard", func(c *gin.Context) {
		html := `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Expense Dashboard</title>
			<script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
		</head>
		<body style="font-family: Arial; text-align:center;">
			<h2>Expense Tracker - Monthly Chart</h2>
			<canvas id="myChart" width="600" height="300"></canvas>
			<script>
				fetch('/stats')
					.then(res => res.json())
					.then(data => {
						const months = Object.keys(data.total_per_month);
						const values = Object.values(data.total_per_month);
						new Chart(document.getElementById('myChart'), {
							type: 'bar',
							data: {
								labels: months,
								datasets: [{
									label: 'Expenses per Month',
									data: values,
									backgroundColor: 'rgba(54, 162, 235, 0.5)',
									borderColor: 'rgba(54, 162, 235, 1)',
									borderWidth: 1
								}]
							},
							options: {
								scales: { y: { beginAtZero: true } }
							}
						});
					});
			</script>
		</body>
		</html>`
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
	})

	r.Run(":8080")
}
