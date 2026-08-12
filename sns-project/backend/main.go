package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type MenuItem struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	ImageURL    string `json:"image_url"`
}

type OrderItem struct {
	ID         int    `json:"id"`
	OrderID    int    `json:"order_id"`
	MenuID     int    `json:"menu_id"`
	MenuName   string `json:"menu_name"`
	Price      int    `json:"price"`
	Quantity   int    `json:"quantity"`
}

type Order struct {
	ID          int         `json:"id"`
	TableNo     int         `json:"table_no"`
	Status      string      `json:"status"` // "pending", "paid"
	TotalAmount int         `json:"total_amount"`
	CreatedAt   time.Time   `json:"created_at"`
	Items       []OrderItem `json:"items"`
}

type CreateOrderRequest struct {
	TableNo int `json:"table_no"`
	Items   []struct {
		MenuID   int `json:"menu_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./curry_order.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/menu", handleMenu)
	mux.HandleFunc("/api/orders", handleOrders)
	mux.HandleFunc("/api/orders/checkout", handleCheckout)

	corsMux := corsMiddleware(mux)

	log.Println("スリランカカレーオーダーシステム サーバー起動中（ポート8080）...")
	if err := http.ListenAndServe(":8080", corsMux); err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Table-No, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func initDB() {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS menu (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			description TEXT,
			price INTEGER,
			image_url TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			table_no INTEGER,
			status TEXT,
			total_amount INTEGER,
			created_at DATETIME
		);`,
		`CREATE TABLE IF NOT EXISTS order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER,
			menu_id INTEGER,
			quantity INTEGER,
			price INTEGER
		);`,
	}

	for _, stmt := range statements {
		_, err := db.Exec(stmt)
		if err != nil {
			log.Fatal(err)
		}
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM menu").Scan(&count)
	if count == 0 {
		db.Exec(`INSERT INTO menu (name, description, price, image_url) VALUES 
			('チキンカレー plate', 'スパイス香る定番の本格スリランカチキンカレー。数種の副菜付き。', 1200, 'https://images.unsplash.com/photo-1588166524941-3bf61a9c41db?w=500'),
			('ポークブラックカレー', '焙煎スパイスを使用したコクとうま味の黒いポークカレー。', 1300, 'https://images.unsplash.com/photo-1603894584373-5ac82b2ae398?w=500'),
			('レンズ豆（パリップ）カレー', 'やさしい甘みとスパイスが調和したココナッツベースの豆カレー。', 1000, 'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=500'),
			('パラタ（2枚）', 'サクサクとした食感が癖になるスリランカ風デニッシュパン。', 400, 'https://images.unsplash.com/photo-1626777552726-4a6b54c97e46?w=500'),
			('ライオンビール', 'スリランカ代表するすっきりした味わいのプレミアムビール。', 650, 'https://images.unsplash.com/photo-1608270586620-248524c67de9?w=500'),
			('キリティー（ミルクティー）', 'スパイスと濃厚なミルクが香るスリランカ風煮込み紅茶。', 450, 'https://images.unsplash.com/photo-1576092768241-dec231879fc3?w=500')`)
	}
}

func handleMenu(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Query("SELECT id, name, description, price, image_url FROM menu")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []MenuItem
	for rows.Next() {
		var item MenuItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.ImageURL); err == nil {
			items = append(items, item)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func handleOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tableNoStr := r.URL.Query().Get("table_no")
		var rows *sql.Rows
		var err error

		if tableNoStr != "" {
			tableNo, _ := strconv.Atoi(tableNoStr)
			rows, err = db.Query("SELECT id, table_no, status, total_amount, created_at FROM orders WHERE table_no = ? ORDER BY created_at DESC", tableNo)
		} else {
			rows, err = db.Query("SELECT id, table_no, status, total_amount, created_at FROM orders ORDER BY created_at DESC")
		}

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var orders []Order
		for rows.Next() {
			var o Order
			if err := rows.Scan(&o.ID, &o.TableNo, &o.Status, &o.TotalAmount, &o.CreatedAt); err != nil {
				continue
			}

			itemRows, _ := db.Query(`SELECT oi.id, oi.order_id, oi.menu_id, m.name, oi.price, oi.quantity 
				FROM order_items oi JOIN menu m ON oi.menu_id = m.id WHERE oi.order_id = ?`, o.ID)
			o.Items = []OrderItem{}
			for itemRows.Next() {
				var item OrderItem
				itemRows.Scan(&item.ID, &item.OrderID, &item.MenuID, &item.MenuName, &item.Price, &item.Quantity)
				o.Items = append(o.Items, item)
			}
			itemRows.Close()

			orders = append(orders, o)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(orders)

	} else if r.Method == "POST" {
		var req CreateOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if len(req.Items) == 0 {
			http.Error(w, "No items in order", http.StatusBadRequest)
			return
		}

		totalAmount := 0
		type calcItem struct {
			menuID   int
			price    int
			quantity int
		}
		var calcItems []calcItem

		for _, item := range req.Items {
			var price int
			err := db.QueryRow("SELECT price FROM menu WHERE id = ?", item.MenuID).Scan(&price)
			if err != nil {
				http.Error(w, fmt.Sprintf("Menu ID %d not found", item.MenuID), http.StatusBadRequest)
				return
			}
			totalAmount += price * item.Quantity
			calcItems = append(calcItems, calcItem{menuID: item.MenuID, price: price, quantity: item.Quantity})
		}

		res, err := db.Exec("INSERT INTO orders (table_no, status, total_amount, created_at) VALUES (?, 'pending', ?, ?)",
			req.TableNo, totalAmount, time.Now())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		orderID, _ := res.LastInsertId()

		for _, item := range calcItems {
			_, err = db.Exec("INSERT INTO order_items (order_id, menu_id, quantity, price) VALUES (?, ?, ?, ?)",
				orderID, item.menuID, item.quantity, item.price)
			if err != nil {
				log.Println("Error inserting order item:", err)
			}
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{"order_id": orderID, "total_amount": totalAmount})
	}
}

func handleCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tableNoStr := r.URL.Query().Get("table_no")
	tableNo, err := strconv.Atoi(tableNoStr)
	if err != nil || tableNo <= 0 {
		http.Error(w, "Invalid table_no", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE orders SET status = 'paid' WHERE table_no = ? AND status = 'pending'", tableNo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Checkout completed"})
}