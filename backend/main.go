package main

import (
	"bufio"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type ProductCard struct {
	ID          int
	Name        string
	ImageURL    string
	Description string
	Price       string
	Currency    string
	Specs       []string
}

type Room struct {
	Name          string
	ImageURL      string
	Description   string
	PricePerNight int
	Specs         []string
}

type Attribute struct {
	ID       int    `json:"id" xml:"id"`
	Name     string `json:"name" xml:"name"`
	DataType string `json:"data_type" xml:"data_type"`
	Unit     string `json:"unit,omitempty" xml:"unit,omitempty"`
}

type CategoryAttribute struct {
	CategoryID  int  `json:"category_id"`
	AttributeID int  `json:"attribute_id"`
	IsRequired  bool `json:"is_required"`
	Filterable  bool `json:"filterable"`
}

type ProductAttributeValue struct {
	ProductID   int      `json:"product_id"`
	AttributeID int      `json:"attribute_id"`
	ValueString *string  `json:"value_string,omitempty"`
	ValueNumber *float64 `json:"value_number,omitempty"`
	ValueBool   *bool    `json:"value_bool,omitempty"`
}

type Department struct {
	ID          int    `json:"id" xml:"id"`
	Name        string `json:"name" xml:"name"`
	Description string `json:"description,omitempty" xml:"description,omitempty"`
}

type Category struct {
	ID           int        `json:"id" xml:"id"`
	DepartmentID int        `json:"department_id" xml:"department_id"`
	Name         string     `json:"name" xml:"name"`
	ParentID     *int       `json:"parent_id,omitempty" xml:"parent_id,omitempty"`
	Children     []Category `json:"children,omitempty" xml:"children>category,omitempty"`
}

type Product struct {
	ID          int    `json:"id" xml:"id"`
	CategoryID  int    `json:"category_id" xml:"category_id"`
	Name        string `json:"name" xml:"name"`
	Description string `json:"description,omitempty" xml:"description,omitempty"`
	BasePrice   string `json:"base_price" xml:"base_price"`
	Currency    string `json:"currency" xml:"currency"`
	Active      bool   `json:"active" xml:"active"`
	ImageURL    string `json:"image_url,omitempty" xml:"image_url,omitempty"`
	Specs       string `json:"specs,omitempty" xml:"specs,omitempty"`
}

type ProductAttributeDetail struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	DataType    string   `json:"data_type"`
	Unit        string   `json:"unit,omitempty"`
	ValueString *string  `json:"value_string,omitempty"`
	ValueNumber *float64 `json:"value_number,omitempty"`
	ValueBool   *bool    `json:"value_bool,omitempty"`
}

type Catalog struct {
	XMLName     xml.Name     `json:"-" xml:"catalog"`
	GeneratedAt string       `json:"generated_at" xml:"generated_at"`
	Departments []Department `json:"departments" xml:"departments>department"`
	Categories  []Category   `json:"categories" xml:"categories>category"`
	Products    []Product    `json:"products" xml:"products>product"`
}

type CartItem struct {
	ID        int64  `json:"id"`
	CartID    int64  `json:"cart_id"`
	ProductID int    `json:"product_id"`
	Name      string `json:"name"`
	UnitPrice string `json:"unit_price"`
	Currency  string `json:"currency"`
	Quantity  int    `json:"quantity"`
	LineTotal string `json:"line_total"`
	Note      string `json:"note,omitempty"`
}

type CartView struct {
	CartID      int64      `json:"cart_id"`
	Status      string     `json:"status"`
	Items       []CartItem `json:"items"`
	TotalAmount string     `json:"total_amount"`
	Currency    string     `json:"currency"`
}

func env(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
	Role  string `json:"role"`
}

type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func main() {
	_ = loadEnvFile(env("ENV_FILE", "env.txt"))
	_ = loadEnvFile(env("ENV_FILE_FALLBACK", filepath.Join("backend", "env.txt")))

	// DB connection
	dbURL := env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/hotel?sslmode=disable")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("db connect error: ", err)
	}
	defer pool.Close()

	// sanity ping
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("db ping error: ", err)
	}
	go startEmailWorker(pool)

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Admin-Key")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.Static("/templates", "./templates")

	r.Static("/static", "./static")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{})
	})

	r.GET("/catalogue", func(c *gin.Context) {
		rows, err := pool.Query(context.Background(),
			`SELECT id, name, description, base_price, currency, image_url, specs, active 
         FROM products WHERE active = true ORDER BY name`)
		if err != nil {
			c.HTML(500, "error.html", gin.H{"Error": err.Error()})
			return
		}
		defer rows.Close()

		var products []Product
		for rows.Next() {
			var p Product
			err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.BasePrice, &p.Currency,
				&p.ImageURL, &p.Specs, &p.Active)
			if err != nil {
				continue
			}
			products = append(products, p)
		}

		c.HTML(200, "catalogue.html", gin.H{"Products": products})
	})

	adminKey := env("ADMIN_KEY", "")

	adminOnly := func(c *gin.Context) {
		if adminKey == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "ADMIN_KEY not set"})
			return
		}
		if c.GetHeader("X-Admin-Key") != adminKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid admin key"})
			return
		}
		c.Next()
	}

	jwtSecret := env("JWT_SECRET", "dev_secret_change_me")

	// --- Cart (public) ---
	// Create new cart
	r.POST("/cart", func(c *gin.Context) {
		var id int64
		err := pool.QueryRow(c.Request.Context(),
			`INSERT INTO carts(status) VALUES ('ACTIVE') RETURNING id`).Scan(&id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{"cart_id": id})
	})

	// Add item to cart (if exists -> increase quantity)
	r.POST("/cart/:id/items", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid cart id"})
			return
		}

		var in struct {
			ProductID int    `json:"product_id"`
			Quantity  int    `json:"quantity"`
			Note      string `json:"note"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if in.ProductID <= 0 {
			c.JSON(400, gin.H{"error": "product_id required"})
			return
		}
		if in.Quantity <= 0 {
			in.Quantity = 1
		}

		// ensure cart exists and is ACTIVE
		var status string
		if err := pool.QueryRow(c.Request.Context(), `SELECT status FROM carts WHERE id=$1`, cartID).Scan(&status); err != nil {
			c.JSON(404, gin.H{"error": "cart not found"})
			return
		}
		if status != "ACTIVE" {
			c.JSON(409, gin.H{"error": "cart is not ACTIVE"})
			return
		}

		_, err = pool.Exec(c.Request.Context(),
			`INSERT INTO cart_items(cart_id, product_id, quantity, note)
		 VALUES ($1,$2,$3,NULLIF($4,''))
		 ON CONFLICT (cart_id, product_id)
		 DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity,
		              note = COALESCE(EXCLUDED.note, cart_items.note),
		              updated_at = now()`,
			cartID, in.ProductID, in.Quantity, in.Note)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"ok": true})
	})

	// View cart contents
	r.GET("/cart/:id", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid cart id"})
			return
		}

		view, err := loadCart(c.Request.Context(), pool, cartID)
		if err != nil {
			if err.Error() == "cart not found" {
				c.JSON(404, gin.H{"error": "cart not found"})
				return
			}
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, view)
	})

	// Update quantity of a cart item
	r.PUT("/cart/:id/items/:itemId", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid cart id"})
			return
		}
		itemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid item id"})
			return
		}

		var in struct {
			Quantity int `json:"quantity"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if in.Quantity <= 0 {
			c.JSON(400, gin.H{"error": "quantity must be > 0"})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`UPDATE cart_items
		 SET quantity=$1, updated_at=now()
		 WHERE id=$2 AND cart_id=$3`,
			in.Quantity, itemID, cartID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "item not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// Remove item from cart
	r.DELETE("/cart/:id/items/:itemId", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid cart id"})
			return
		}
		itemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid item id"})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`DELETE FROM cart_items WHERE id=$1 AND cart_id=$2`,
			itemID, cartID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "item not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// Clear cart
	r.DELETE("/cart/:id/clear", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid cart id"})
			return
		}
		_, err = pool.Exec(c.Request.Context(), `DELETE FROM cart_items WHERE cart_id=$1`, cartID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})
	// ===== HTML UI за количка (работа с форми) =====

	// HTML: добавяне в количка от форма (/catalogue, /product)
	r.POST("/cart/add", func(c *gin.Context) {
		productIDStr := c.PostForm("product_id")
		qtyStr := c.PostForm("quantity")

		productID, err := strconv.Atoi(productIDStr)
		if err != nil || productID <= 0 {
			c.String(http.StatusBadRequest, "invalid product_id")
			return
		}

		quantity, err := strconv.Atoi(qtyStr)
		if err != nil || quantity <= 0 {
			quantity = 1
		}

		// опитваме се да вземем cart_id от cookie
		var cartID int64
		if cartCookie, err := c.Cookie("cart_id"); err == nil {
			if id, err := strconv.ParseInt(cartCookie, 10, 64); err == nil {
				cartID = id
			}
		}

		ctx := c.Request.Context()

		// ако нямаме количка -> създаваме
		if cartID == 0 {
			if err := pool.QueryRow(ctx,
				`INSERT INTO carts(status) VALUES ('ACTIVE') RETURNING id`,
			).Scan(&cartID); err != nil {
				c.String(500, err.Error())
				return
			}
			// cookie за 7 дни
			c.SetCookie("cart_id", fmt.Sprintf("%d", cartID), 7*24*3600, "/", "", false, true)
		}

		// проверка, че количката е ACTIVE
		var status string
		if err := pool.QueryRow(ctx,
			`SELECT status FROM carts WHERE id=$1`, cartID,
		).Scan(&status); err != nil {
			c.String(404, "cart not found")
			return
		}
		if status != "ACTIVE" {
			c.String(409, "cart is not ACTIVE")
			return
		}

		// вкарваме/ъпдейтваме артикула
		_, err = pool.Exec(ctx, `
            INSERT INTO cart_items(cart_id, product_id, quantity, note)
            VALUES ($1,$2,$3,NULL)
            ON CONFLICT (cart_id, product_id)
            DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity,
                          updated_at = now()
        `, cartID, productID, quantity)
		if err != nil {
			c.String(500, err.Error())
			return
		}

		c.Redirect(http.StatusSeeOther, fmt.Sprintf("/cart/%d/view", cartID))
	})

	// HTML: показване на количка
	// HTML: показване на количка

	// HTML: бърз линк към текущата количка от cookie
	r.GET("/cart/current/view", func(c *gin.Context) {
		cartCookie, err := c.Cookie("cart_id")
		if err != nil || strings.TrimSpace(cartCookie) == "" {
			// няма количка -> пращаме към каталога
			c.Redirect(http.StatusSeeOther, "/catalogue")
			return
		}
		cartID, err := strconv.ParseInt(cartCookie, 10, 64)
		if err != nil || cartID <= 0 {
			c.Redirect(http.StatusSeeOther, "/catalogue")
			return
		}
		c.Redirect(http.StatusSeeOther, fmt.Sprintf("/cart/%d/view", cartID))
	})

	r.GET("/cart/:id/view", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.String(http.StatusBadRequest, "invalid cart id")
			return
		}

		// Временно редирект към статичен файл (без данни)
		c.Redirect(http.StatusSeeOther, fmt.Sprintf("/templates/cart.html?cart_id=%d", cartID))
	})

	// HTML: update quantity
	r.POST("/cart/:id/items/:itemId/update", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.String(http.StatusBadRequest, "invalid cart id")
			return
		}
		itemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
		if err != nil {
			c.String(http.StatusBadRequest, "invalid item id")
			return
		}

		qtyStr := c.PostForm("quantity")
		quantity, err := strconv.Atoi(qtyStr)
		if err != nil || quantity <= 0 {
			quantity = 1
		}

		_, err = pool.Exec(c.Request.Context(), `
            UPDATE cart_items
            SET quantity=$1, updated_at=now()
            WHERE id=$2 AND cart_id=$3
        `, quantity, itemID, cartID)
		if err != nil {
			c.String(500, err.Error())
			return
		}

		c.Redirect(http.StatusSeeOther, fmt.Sprintf("/cart/%d/view", cartID))
	})

	// HTML: remove item
	r.POST("/cart/:id/items/:itemId/delete", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.String(http.StatusBadRequest, "invalid cart id")
			return
		}
		itemID, err := strconv.ParseInt(c.Param("itemId"), 10, 64)
		if err != nil {
			c.String(http.StatusBadRequest, "invalid item id")
			return
		}

		_, err = pool.Exec(c.Request.Context(),
			`DELETE FROM cart_items WHERE id=$1 AND cart_id=$2`, itemID, cartID)
		if err != nil {
			c.String(500, err.Error())
			return
		}

		c.Redirect(http.StatusSeeOther, fmt.Sprintf("/cart/%d/view", cartID))
	})

	// ID Verification + Checkout Flow
	r.GET("/verify-id/:cartId", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("cartId"), 10, 64)
		if err != nil {
			c.String(400, "invalid cart ID")
			return
		}

		// Проверяваме дали има елементи в количката
		var count int
		err = pool.QueryRow(c.Request.Context(),
			`SELECT COUNT(*) FROM cart_items WHERE cart_id=$1`, cartID).Scan(&count)
		if err != nil || count == 0 {
			c.Redirect(http.StatusSeeOther, "/cart/"+fmt.Sprintf("%d", cartID)+"/view")
			return
		}

		c.HTML(http.StatusOK, "id-verification.html", gin.H{
			"CartID": cartID,
		})
	})

	r.POST("/verify-id", func(c *gin.Context) {
		cartIDStr := c.PostForm("cart_id")
		cartID, err := strconv.ParseInt(cartIDStr, 10, 64)
		if err != nil {
			c.String(400, "invalid cart_id")
			return
		}

		// Валидираме данните от формата
		fullName := strings.TrimSpace(c.PostForm("full_name"))
		egn := strings.TrimSpace(c.PostForm("egn"))
		idNumber := strings.TrimSpace(c.PostForm("id_number"))
		phone := strings.TrimSpace(c.PostForm("phone"))
		email := strings.TrimSpace(c.PostForm("email"))

		if fullName == "" || egn == "" || idNumber == "" || phone == "" || email == "" {
			c.String(400, "Всички полета са задължителни")
			return
		}

		if len(egn) != 10 || !strings.HasPrefix(egn, "9") && !strings.HasPrefix(egn, "8") && !strings.HasPrefix(egn, "0") {
			c.String(400, "Невалиден формат на ЕГН")
			return
		}

		// Запазваме данните в cookie (7 дни) и прехвърляме към checkout
		// NOTE: това НЕ е защитено/криптирано (за учебен проект е ок).
		c.SetCookie("id_verified_cart", fmt.Sprintf("%d", cartID), 7*24*3600, "/", "", false, true)
		c.SetCookie("id_full_name", url.QueryEscape(fullName), 7*24*3600, "/", "", false, true)
		c.SetCookie("id_egn", url.QueryEscape(egn), 7*24*3600, "/", "", false, true)
		c.SetCookie("id_number", url.QueryEscape(idNumber), 7*24*3600, "/", "", false, true)
		c.SetCookie("id_phone", url.QueryEscape(phone), 7*24*3600, "/", "", false, true)
		c.SetCookie("id_email", url.QueryEscape(email), 7*24*3600, "/", "", false, true)

		c.Redirect(http.StatusSeeOther, fmt.Sprintf("/checkout/%d", cartID))
	})

	// Checkout (достъпно само след ID verification)
	r.GET("/checkout/:cartId", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("cartId"), 10, 64)
		if err != nil || cartID <= 0 {
			c.String(400, "invalid cart id")
			return
		}

		// 1) enforce verification
		verifiedCart, _ := c.Cookie("id_verified_cart")
		if verifiedCart == "" || verifiedCart != fmt.Sprintf("%d", cartID) {
			c.Redirect(http.StatusSeeOther, fmt.Sprintf("/verify-id/%d", cartID))
			return
		}

		// 2) load cart
		cart, err := loadCart(c.Request.Context(), pool, cartID)
		if err != nil {
			c.String(500, err.Error())
			return
		}

		// 3) read customer cookies (escaped)
		getC := func(name string) string {
			v, _ := c.Cookie(name)
			if v == "" {
				return ""
			}
			vv, _ := url.QueryUnescape(v)
			return vv
		}

		c.HTML(http.StatusOK, "checkout.html", gin.H{
			"Cart": cart,
			"Customer": gin.H{
				"Name":     getC("id_full_name"),
				"EGN":      getC("id_egn"),
				"IDNumber": getC("id_number"),
				"Phone":    getC("id_phone"),
				"Email":    getC("id_email"),
			},
		})
	})

	// Завършване на checkout (създава поръчка и показва резултат)
	r.POST("/checkout/:cartId/complete", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("cartId"), 10, 64)
		if err != nil || cartID <= 0 {
			c.String(400, "invalid cart id")
			return
		}

		// enforce verification
		verifiedCart, _ := c.Cookie("id_verified_cart")
		if verifiedCart == "" || verifiedCart != fmt.Sprintf("%d", cartID) {
			c.Redirect(http.StatusSeeOther, fmt.Sprintf("/verify-id/%d", cartID))
			return
		}

		// Тук за учебния проект използваме user_id=0 (guest).
		// Ако в твоята DB колоната user_id е NOT NULL и няма user 0,
		// направи я nullable или създай guest user с id=0/1.
		uid := int64(0)

		// customer cookies
		getC := func(name string) string {
			v, _ := c.Cookie(name)
			vv, _ := url.QueryUnescape(v)
			return strings.TrimSpace(vv)
		}

		customerName := getC("id_full_name")
		customerEmail := getC("id_email")
		customerPhone := getC("id_phone")
		comment := strings.TrimSpace(c.PostForm("comment"))
		paymentToken := strings.TrimSpace(c.PostForm("payment_token"))
		if paymentToken == "" {
			paymentToken = "demo_token"
		}

		orderID, err := createOrderFromCart(c.Request.Context(), pool, cartID, uid, customerName, customerEmail, customerPhone, comment)
		if err != nil {
			c.HTML(500, "checkout_result.html", gin.H{"Error": err.Error(), "CartID": cartID})
			return
		}

		// 4) pipeline steps (demo)
		_ = addOrderEvent(c.Request.Context(), pool, orderID, "ORDER_CREATED", fmt.Sprintf(`{"cart_id":%d}`, cartID))
		okPay, err := stepAuthorizePayment(c.Request.Context(), pool, orderID, paymentToken)
		if err != nil || !okPay {
			c.HTML(200, "checkout_result.html", gin.H{"Error": "PAYMENT_FAILED", "CartID": cartID, "OrderID": orderID})
			return
		}
		okInv, err := stepValidateInventory(c.Request.Context(), pool, orderID)
		if err != nil || !okInv {
			c.HTML(200, "checkout_result.html", gin.H{"Error": "OUT_OF_STOCK", "CartID": cartID, "OrderID": orderID})
			return
		}

		_ = addOrderEvent(c.Request.Context(), pool, orderID, "COMPLETED", `{}`)
		_ = setOrderStatus(c.Request.Context(), pool, orderID, "COMPLETED")

		_, _ = pool.Exec(c.Request.Context(), `UPDATE carts SET status='CHECKED_OUT', updated_at=now() WHERE id=$1`, cartID)
		_, _ = pool.Exec(c.Request.Context(), `DELETE FROM cart_items WHERE cart_id=$1`, cartID)

		if customerEmail != "" {
			body, err := buildOrderEmailBody(c.Request.Context(), pool, orderID)
			if err == nil {
				_ = enqueueEmail(
					c.Request.Context(),
					pool,
					orderID,
					customerEmail,
					"Order confirmation #"+strconv.FormatInt(orderID, 10),
					body,
				)
			}
		}

		// успех
		c.HTML(200, "checkout_result.html", gin.H{"CartID": cartID, "OrderID": orderID})
	})

	requireAuth := func(c *gin.Context) {
		tokenStr, err := parseBearerToken(c.GetHeader("Authorization"))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (any, error) {
			return []byte(jwtSecret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		claims, ok := token.Claims.(*Claims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
			return
		}

		// сложи user_id и role в context за по-нататък
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}

	requireAdmin := func(c *gin.Context) {
		requireAuth(c)
		if c.IsAborted() {
			return
		}

		roleAny, _ := c.Get("role")
		if roleAny.(string) != "ADMIN" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin only"})
			return
		}

		c.Next()
	}

	admin2 := r.Group("/admin2", requireAdmin)

	r.POST("/cart/:id/checkout", requireAuth, func(c *gin.Context) {

		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid cart id"})
			return
		}

		var status string
		if err := pool.QueryRow(c.Request.Context(), `SELECT status FROM carts WHERE id=$1`, cartID).Scan(&status); err != nil {
			c.JSON(404, gin.H{"error": "cart not found"})
			return
		}
		if status != "ACTIVE" {
			c.JSON(409, gin.H{"error": "cart already checked out"})
			return
		}

		uid := c.MustGet("user_id").(int64)

		var in struct {
			CustomerName  string `json:"customer_name"`
			CustomerEmail string `json:"customer_email"`
			CustomerPhone string `json:"customer_phone"`
			Comment       string `json:"comment"`
			PaymentToken  string `json:"payment_token"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if in.PaymentToken == "" {
			in.PaymentToken = "fail"
		}

		orderID, err := createOrderFromCart(c.Request.Context(), pool, cartID, uid, in.CustomerName, in.CustomerEmail, in.CustomerPhone, in.Comment)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		// 4) event: created
		_ = addOrderEvent(c.Request.Context(), pool, orderID, "ORDER_CREATED", fmt.Sprintf(`{"cart_id":%d}`, cartID))

		// 5) pipeline
		okPay, err := stepAuthorizePayment(c.Request.Context(), pool, orderID, in.PaymentToken)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if !okPay {
			c.JSON(200, gin.H{"order_id": orderID, "status": "PAYMENT_FAILED"})
			return
		}

		okInv, err := stepValidateInventory(c.Request.Context(), pool, orderID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if !okInv {
			c.JSON(200, gin.H{"order_id": orderID, "status": "OUT_OF_STOCK"})
			return
		}

		if err := stepDispatchOrSchedule(c.Request.Context(), pool, orderID); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		_ = setOrderStatus(c.Request.Context(), pool, orderID, "COMPLETED")
		_ = addOrderEvent(c.Request.Context(), pool, orderID, "COMPLETED", `{}`)

		customerEmail := strings.TrimSpace(in.CustomerEmail)
		if customerEmail != "" {
			body, err := buildOrderEmailBody(c.Request.Context(), pool, orderID)
			if err == nil {
				_ = enqueueEmail(
					c.Request.Context(),
					pool,
					orderID,
					customerEmail,
					"Order confirmation #"+strconv.FormatInt(orderID, 10),
					body,
				)
			}
		}
		// махни stepSendEmail ако разчиташ на worker-а
		// _ = stepSendEmail(c.Request.Context(), pool, orderID)

		// 6) маркираме cart като CHECKED_OUT и чистим items (по желание)
		_, _ = pool.Exec(c.Request.Context(), `UPDATE carts SET status='CHECKED_OUT', updated_at=now() WHERE id=$1`, cartID)
		_, _ = pool.Exec(c.Request.Context(), `DELETE FROM cart_items WHERE cart_id=$1`, cartID)

		c.JSON(201, gin.H{"order_id": orderID, "status": "DISPATCHED"})
	})

	r.GET("/checkout-result", func(c *gin.Context) {
		status := c.Query("status")
		orderID := c.Query("order_id")

		var message string
		var kind string // success | error

		switch status {
		case "success":
			message = "✅ Резервацията е успешна! Благодарим ви."
			kind = "success"
		case "payment_failed":
			message = "❌ Плащането беше неуспешно. Моля, опитайте отново."
			kind = "error"
		case "out_of_stock":
			message = "⚠️ Избраната стая вече не е налична."
			kind = "error"
		default:
			message = "⚠️ Невалиден статус."
			kind = "error"
		}

		c.HTML(200, "checkout_result.html", gin.H{
			"Message": message,
			"Kind":    kind,
			"OrderID": orderID,
		})
	})

	admin := r.Group("/admin", adminOnly)

	// --- AUTH ---
	r.POST("/auth/register", func(c *gin.Context) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
			Name     string `json:"name"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		in.Email = strings.TrimSpace(strings.ToLower(in.Email))
		if in.Email == "" || in.Password == "" {
			c.JSON(400, gin.H{"error": "email and password required"})
			return
		}
		if len(in.Password) < 6 {
			c.JSON(400, gin.H{"error": "password must be at least 6 chars"})
			return
		}

		pwHash, err := hashPassword(in.Password)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		var id int64
		err = pool.QueryRow(c.Request.Context(),
			`INSERT INTO users(email, password_hash, name, role) VALUES ($1,$2,$3,'USER') RETURNING id`,
			in.Email, pwHash, in.Name).Scan(&id)
		if err != nil {
			// най-често: duplicate email
			c.JSON(409, gin.H{"error": err})
			return
		}

		token, err := signJWT(id, "USER", jwtSecret)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{"user_id": id, "token": token})
	})

	r.POST("/auth/login", func(c *gin.Context) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		in.Email = strings.TrimSpace(strings.ToLower(in.Email))
		if in.Email == "" || in.Password == "" {
			c.JSON(400, gin.H{"error": "email and password required"})
			return
		}

		var id int64
		var hash string
		var role string
		var name string
		err := pool.QueryRow(c.Request.Context(),
			`SELECT id, password_hash, role, COALESCE(name,'') FROM users WHERE email=$1`,
			in.Email).Scan(&id, &hash, &role, &name)
		if err != nil {
			c.JSON(401, gin.H{"error": "invalid credentials"})
			return
		}

		if err := checkPassword(hash, in.Password); err != nil {
			c.JSON(401, gin.H{"error": "invalid credentials"})
			return
		}

		token, err := signJWT(id, role, jwtSecret)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{
			"user":  User{ID: id, Email: in.Email, Name: name, Role: role},
			"token": token,
		})
	})

	r.GET("/order-ui/:id", func(c *gin.Context) {
		orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.String(400, "bad order id")
			return
		}

		// (Demo вариант) показваме поръчка без auth филтър:
		// ако искаш по-строго: вържи го с requireAuth и user_id
		var status, currency, total string
		err = pool.QueryRow(c.Request.Context(), `
        SELECT status, currency, total_amount::text
        FROM orders WHERE id=$1
    `, orderID).Scan(&status, &currency, &total)
		if err != nil {
			c.String(404, "order not found")
			return
		}

		rows, err := pool.Query(c.Request.Context(), `
        SELECT product_name, unit_price::text, quantity, line_total::text
        FROM order_items
        WHERE order_id=$1
        ORDER BY id
    `, orderID)
		if err != nil {
			c.String(500, err.Error())
			return
		}
		defer rows.Close()

		type Item struct {
			Name      string
			UnitPrice string
			Quantity  int
			LineTotal string
		}
		var items []Item
		for rows.Next() {
			var it Item
			if err := rows.Scan(&it.Name, &it.UnitPrice, &it.Quantity, &it.LineTotal); err != nil {
				c.String(500, err.Error())
				return
			}
			items = append(items, it)
		}

		c.HTML(200, "order.html", gin.H{
			"OrderID":  orderID,
			"Status":   status,
			"Currency": currency,
			"Total":    total,
			"Items":    items,
		})
	})

	r.GET("/orders/:id", requireAuth, func(c *gin.Context) {
		orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid order id"})
			return
		}

		userID := c.MustGet("user_id").(int64)

		// взимаме поръчката (само ако е на този user)
		var status, currency, total string
		err = pool.QueryRow(c.Request.Context(), `
		SELECT status, currency, total_amount::text
		FROM orders
		WHERE id=$1 AND user_id=$2
	`, orderID, userID).Scan(&status, &currency, &total)

		if err != nil {
			c.JSON(404, gin.H{"error": "order not found"})
			return
		}

		// items
		rows, err := pool.Query(c.Request.Context(), `
		SELECT product_id, product_name, unit_price::text, quantity, line_total::text
		FROM order_items
		WHERE order_id=$1
		ORDER BY id
	`, orderID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		type Item struct {
			ProductID int    `json:"product_id"`
			Name      string `json:"name"`
			UnitPrice string `json:"unit_price"`
			Quantity  int    `json:"quantity"`
			LineTotal string `json:"line_total"`
		}

		var items []Item
		for rows.Next() {
			var it Item
			if err := rows.Scan(&it.ProductID, &it.Name, &it.UnitPrice, &it.Quantity, &it.LineTotal); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			items = append(items, it)
		}

		// events (pipeline история)
		evRows, err := pool.Query(c.Request.Context(), `
		SELECT event_type, COALESCE(payload_json,''), created_at
		FROM order_events
		WHERE order_id=$1
		ORDER BY id
	`, orderID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer evRows.Close()

		type Event struct {
			Type      string    `json:"type"`
			Payload   string    `json:"payload"`
			CreatedAt time.Time `json:"created_at"`
		}

		var events []Event
		for evRows.Next() {
			var e Event
			if err := evRows.Scan(&e.Type, &e.Payload, &e.CreatedAt); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			events = append(events, e)
		}

		c.JSON(200, gin.H{
			"order_id": orderID,
			"status":   status,
			"total":    total,
			"currency": currency,
			"items":    items,
			"events":   events,
		})
	})

	r.GET("/orders", requireAuth, func(c *gin.Context) {
		userID := c.MustGet("user_id").(int64)

		rows, err := pool.Query(c.Request.Context(), `
			SELECT id, status, total_amount::text, currency, created_at
			FROM orders
			WHERE user_id=$1
			ORDER BY created_at DESC, id DESC
		`, userID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		type Row struct {
			ID        int64     `json:"id"`
			Status    string    `json:"status"`
			Total     string    `json:"total"`
			Currency  string    `json:"currency"`
			CreatedAt time.Time `json:"created_at"`
		}
		var out []Row
		for rows.Next() {
			var r Row
			if err := rows.Scan(&r.ID, &r.Status, &r.Total, &r.Currency, &r.CreatedAt); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			out = append(out, r)
		}
		c.JSON(200, out)
	})

	admin2.POST("/email/process", func(c *gin.Context) {
		var in struct {
			Limit int `json:"limit"`
		}
		_ = c.ShouldBindJSON(&in)

		n, err := processPendingEmails(c.Request.Context(), pool, in.Limit)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"processed": n})
	})

	admin2.GET("/emails", func(c *gin.Context) {
		rows, err := pool.Query(c.Request.Context(), `
		SELECT id, order_id, to_email, subject, status, attempts, created_at, sent_at
		FROM outbox_emails
		ORDER BY id DESC
		LIMIT 100
	`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		type Row struct {
			ID        int64      `json:"id"`
			OrderID   *int64     `json:"order_id,omitempty"`
			To        string     `json:"to_email"`
			Subject   string     `json:"subject"`
			Status    string     `json:"status"`
			Attempts  int        `json:"attempts"`
			CreatedAt time.Time  `json:"created_at"`
			SentAt    *time.Time `json:"sent_at,omitempty"`
		}
		var out []Row
		for rows.Next() {
			var r Row
			if err := rows.Scan(&r.ID, &r.OrderID, &r.To, &r.Subject, &r.Status, &r.Attempts, &r.CreatedAt, &r.SentAt); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			out = append(out, r)
		}
		c.JSON(200, out)
	})

	admin2.PUT("/orders/:id/status", func(c *gin.Context) {
		orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid order id"})
			return
		}

		var in struct {
			Status string `json:"status"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if in.Status == "" {
			c.JSON(400, gin.H{"error": "status required"})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`UPDATE orders SET status=$1, updated_at=now() WHERE id=$2`, in.Status, orderID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "order not found"})
			return
		}

		_ = addOrderEvent(c.Request.Context(), pool, orderID, "ADMIN_STATUS_CHANGE", `{"status":"`+in.Status+`"}`)
		c.JSON(200, gin.H{"ok": true})
	})

	// --- Departments CRUD ---
	admin.GET("/departments", func(c *gin.Context) {
		rows, err := pool.Query(c.Request.Context(), `SELECT id, name, COALESCE(description,'') FROM departments ORDER BY id`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var out []Department
		for rows.Next() {
			var d Department
			if err := rows.Scan(&d.ID, &d.Name, &d.Description); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			out = append(out, d)
		}
		c.JSON(200, out)
	})

	admin.POST("/departments", func(c *gin.Context) {
		var in struct{ Name, Description string }
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if in.Name == "" {
			c.JSON(400, gin.H{"error": "name required"})
			return
		}

		var id int
		err := pool.QueryRow(c.Request.Context(),
			`INSERT INTO departments(name, description) VALUES ($1,$2) RETURNING id`,
			in.Name, in.Description).Scan(&id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{"id": id})
	})

	admin.PUT("/departments/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}
		var in struct{ Name, Description string }
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`UPDATE departments SET name=COALESCE(NULLIF($1,''),name), description=$2 WHERE id=$3`,
			in.Name, in.Description, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	admin.DELETE("/departments/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}
		ct, err := pool.Exec(c.Request.Context(), `DELETE FROM departments WHERE id=$1`, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// --- Categories CRUD ---
	admin.GET("/categories", func(c *gin.Context) {
		rows, err := pool.Query(c.Request.Context(),
			`SELECT id, department_id, name, parent_id FROM categories ORDER BY department_id, parent_id NULLS FIRST, id`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var out []Category
		for rows.Next() {
			var cat Category
			if err := rows.Scan(&cat.ID, &cat.DepartmentID, &cat.Name, &cat.ParentID); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			out = append(out, cat)
		}
		c.JSON(200, out)
	})

	admin.POST("/categories", func(c *gin.Context) {
		var in struct {
			DepartmentID int    `json:"department_id"`
			Name         string `json:"name"`
			ParentID     *int   `json:"parent_id"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if in.DepartmentID == 0 || in.Name == "" {
			c.JSON(400, gin.H{"error": "department_id and name required"})
			return
		}

		var id int
		err := pool.QueryRow(c.Request.Context(),
			`INSERT INTO categories(department_id, name, parent_id) VALUES ($1,$2,$3) RETURNING id`,
			in.DepartmentID, in.Name, in.ParentID).Scan(&id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{"id": id})
	})

	admin.PUT("/categories/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}
		var in struct {
			DepartmentID *int    `json:"department_id"`
			Name         *string `json:"name"`
			ParentID     *int    `json:"parent_id"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`UPDATE categories
		 SET department_id=COALESCE($1, department_id),
		     name=COALESCE($2, name),
		     parent_id=$3
		 WHERE id=$4`,
			in.DepartmentID, in.Name, in.ParentID, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	admin.DELETE("/categories/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}
		ct, err := pool.Exec(c.Request.Context(), `DELETE FROM categories WHERE id=$1`, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// --- Attributes CRUD ---
	admin.GET("/attributes", func(c *gin.Context) {
		rows, err := pool.Query(c.Request.Context(), `SELECT id, name, data_type, COALESCE(unit,'') FROM attributes ORDER BY id`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var out []Attribute
		for rows.Next() {
			var a Attribute
			if err := rows.Scan(&a.ID, &a.Name, &a.DataType, &a.Unit); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			if a.Unit == "" {
				a.Unit = ""
			}
			out = append(out, a)
		}
		c.JSON(200, out)
	})

	admin.POST("/attributes", func(c *gin.Context) {
		var in struct{ Name, DataType, Unit string }
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if in.Name == "" || in.DataType == "" {
			c.JSON(400, gin.H{"error": "name and data_type required"})
			return
		}

		var id int
		err := pool.QueryRow(c.Request.Context(),
			`INSERT INTO attributes(name, data_type, unit) VALUES ($1,$2,NULLIF($3,'')) RETURNING id`,
			in.Name, in.DataType, in.Unit).Scan(&id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{"id": id})
	})

	admin.DELETE("/attributes/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}
		ct, err := pool.Exec(c.Request.Context(), `DELETE FROM attributes WHERE id=$1`, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// --- Link attribute to category (admin) ---
	admin.POST("/category-attributes", func(c *gin.Context) {
		var in CategoryAttribute
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		_, err := pool.Exec(c.Request.Context(),
			`INSERT INTO category_attributes(category_id, attribute_id, is_required, filterable)
		 VALUES ($1,$2,$3,$4)
		 ON CONFLICT (category_id, attribute_id) DO UPDATE SET is_required=EXCLUDED.is_required, filterable=EXCLUDED.filterable`,
			in.CategoryID, in.AttributeID, in.IsRequired, in.Filterable)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	admin.DELETE("/category-attributes", func(c *gin.Context) {
		// delete via query params: /admin/category-attributes?categoryId=1&attributeId=2
		cid, err1 := strconv.Atoi(c.Query("categoryId"))
		aid, err2 := strconv.Atoi(c.Query("attributeId"))
		if err1 != nil || err2 != nil {
			c.JSON(400, gin.H{"error": "categoryId and attributeId required"})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`DELETE FROM category_attributes WHERE category_id=$1 AND attribute_id=$2`, cid, aid)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// --- Products CRUD (catalog admin) ---
	admin.POST("/products", func(c *gin.Context) {
		var in struct {
			CategoryID  int     `json:"category_id"`
			Name        string  `json:"name"`
			Description string  `json:"description"`
			BasePrice   float64 `json:"base_price"`
			Currency    string  `json:"currency"`
			ImageURL    string  `json:"image_url"` // ✅ НОВО
			Active      *bool   `json:"active"`
		}

		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		if in.CategoryID == 0 || in.Name == "" {
			c.JSON(400, gin.H{"error": "category_id and name required"})
			return
		}

		if in.Currency == "" {
			in.Currency = "EUR"
		}

		active := true
		if in.Active != nil {
			active = *in.Active
		}

		var id int
		err := pool.QueryRow(
			c.Request.Context(),
			`INSERT INTO products
			(category_id, name, description, base_price, currency, image_url, active)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			RETURNING id`,
			in.CategoryID,
			in.Name,
			in.Description,
			in.BasePrice,
			in.Currency,
			in.ImageURL, // ✅ тук влиза URL-а
			active,
		).Scan(&id)

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(201, gin.H{"id": id})
	})

	admin.PUT("/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}

		var in struct {
			CategoryID  *int     `json:"category_id"`
			Name        *string  `json:"name"`
			Description *string  `json:"description"`
			BasePrice   *float64 `json:"base_price"`
			Currency    *string  `json:"currency"`
			Active      *bool    `json:"active"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`UPDATE products SET
		 category_id=COALESCE($1, category_id),
		 name=COALESCE($2, name),
		 description=COALESCE($3, description),
		 base_price=COALESCE($4, base_price),
		 currency=COALESCE($5, currency),
		 active=COALESCE($6, active)
		 WHERE id=$7`,
			in.CategoryID, in.Name, in.Description, in.BasePrice, in.Currency, in.Active, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	admin.DELETE("/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}
		ct, err := pool.Exec(c.Request.Context(), `DELETE FROM products WHERE id=$1`, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// --- Set product attribute value ---
	admin.POST("/product-attributes", func(c *gin.Context) {
		var in ProductAttributeValue
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		_, err := pool.Exec(c.Request.Context(),
			`INSERT INTO product_attribute_values(product_id, attribute_id, value_string, value_number, value_bool)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (product_id, attribute_id)
		 DO UPDATE SET value_string=EXCLUDED.value_string, value_number=EXCLUDED.value_number, value_bool=EXCLUDED.value_bool`,
			in.ProductID, in.AttributeID, in.ValueString, in.ValueNumber, in.ValueBool)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	admin.DELETE("/product-attributes", func(c *gin.Context) {
		pid, err1 := strconv.Atoi(c.Query("productId"))
		aid, err2 := strconv.Atoi(c.Query("attributeId"))
		if err1 != nil || err2 != nil {
			c.JSON(400, gin.H{"error": "productId and attributeId required"})
			return
		}

		ct, err := pool.Exec(c.Request.Context(),
			`DELETE FROM product_attribute_values WHERE product_id=$1 AND attribute_id=$2`, pid, aid)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		if ct.RowsAffected() == 0 {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}
		c.JSON(200, gin.H{"ok": true})
	})

	// 1) JSON view
	r.GET("/catalog", func(c *gin.Context) {
		catalog, err := loadCatalog(c.Request.Context(), pool)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, catalog)
	})

	// 2) XML view
	r.GET("/catalog.xml", func(c *gin.Context) {
		catalog, err := loadCatalog(c.Request.Context(), pool)
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}

		out, err := xml.MarshalIndent(catalog, "", "  ")
		if err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.Header("Content-Type", "application/xml; charset=utf-8")
		c.String(http.StatusOK, xml.Header+string(out))
	})

	// Product details (JSON)
	r.GET("/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			c.JSON(400, gin.H{"error": "invalid id"})
			return
		}

		var p struct {
			ID           int     `json:"id"`
			CategoryID   int     `json:"category_id"`
			CategoryName string  `json:"category_name"`
			Name         string  `json:"name"`
			Description  string  `json:"description"`
			BasePrice    string  `json:"base_price"`
			Currency     string  `json:"currency"`
			Active       bool    `json:"active"`
			ImageURL     string  `json:"image_url"`
			Specs        string  `json:"specs"`
			InventoryQty int     `json:"inventory_qty"`
			Attributes   []ProductAttributeDetail `json:"attributes"`
		}

		err = pool.QueryRow(c.Request.Context(), `
			SELECT
				p.id,
				p.category_id,
				COALESCE(c.name,''),
				p.name,
				COALESCE(p.description,''),
				p.base_price::text,
				p.currency,
				p.active,
				COALESCE(p.image_url,''),
				COALESCE(p.specs,''),
				COALESCE(i.qty_available, 0)
			FROM products p
			LEFT JOIN categories c ON c.id = p.category_id
			LEFT JOIN inventory i ON i.product_id = p.id
			WHERE p.id=$1
		`, id).Scan(
			&p.ID,
			&p.CategoryID,
			&p.CategoryName,
			&p.Name,
			&p.Description,
			&p.BasePrice,
			&p.Currency,
			&p.Active,
			&p.ImageURL,
			&p.Specs,
			&p.InventoryQty,
		)
		if err != nil {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}

		rows, err := pool.Query(c.Request.Context(), `
			SELECT a.id, a.name, a.data_type, COALESCE(a.unit,''),
			       pav.value_string, pav.value_number, pav.value_bool
			FROM product_attribute_values pav
			JOIN attributes a ON a.id = pav.attribute_id
			WHERE pav.product_id=$1
			ORDER BY a.id
		`, id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		for rows.Next() {
			var a ProductAttributeDetail
			if err := rows.Scan(&a.ID, &a.Name, &a.DataType, &a.Unit, &a.ValueString, &a.ValueNumber, &a.ValueBool); err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			p.Attributes = append(p.Attributes, a)
		}
		if err := rows.Err(); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, p)
	})

	// 3) Simple search (по име на продукт + по categoryId)
	// пример: /search?q=room&categoryId=1
	r.GET("/search", func(c *gin.Context) {
		q := c.Query("q")
		categoryIDStr := c.Query("categoryId")

		var categoryID *int
		if categoryIDStr != "" {
			v, err := strconv.Atoi(categoryIDStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "categoryId must be integer"})
				return
			}
			categoryID = &v
		}

		products, err := searchProducts(c.Request.Context(), pool, q, categoryID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"q": q, "categoryId": categoryID, "results": products})
	})

	r.GET("/product/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.String(400, "bad id")
			return
		}

		p, specs, err := loadProductWithSpecs(c.Request.Context(), pool, id)
		if err != nil {
			c.String(404, "not found")
			return
		}

		// вземи image_url отделно (за да не променяме твоя Product struct много)
		var img string
		_ = pool.QueryRow(c.Request.Context(), `SELECT COALESCE(image_url,'') FROM products WHERE id=$1`, id).Scan(&img)

		c.HTML(200, "product.html", gin.H{
			"product": p,
			"image":   img,
			"specs":   specs,
		})
	})

	r.GET("/success/:orderId", func(c *gin.Context) {
		orderID := c.Param("orderId")
		status := c.Query("status")
		if status == "" {
			status = "DISPATCHED"
		}
		c.HTML(200, "success.html", gin.H{
			"OrderID": orderID,
			"Status":  status,
		})
	})

	r.GET("/cart-ui/:id", func(c *gin.Context) {
		cartID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.String(400, "bad cart")
			return
		}

		view, err := loadCart(c.Request.Context(), pool, cartID)
		if err != nil {
			c.String(404, "cart not found")
			return
		}

		c.HTML(200, "cart.html", gin.H{"cart": view})
	})

	r.POST("/add-to-cart", func(c *gin.Context) {
		cartID, _ := strconv.ParseInt(c.PostForm("cart_id"), 10, 64)
		pid, _ := strconv.Atoi(c.PostForm("product_id"))
		qty, _ := strconv.Atoi(c.PostForm("qty"))
		if qty <= 0 {
			qty = 1
		}

		_, err := pool.Exec(c.Request.Context(),
			`INSERT INTO cart_items(cart_id, product_id, quantity)
		 VALUES ($1,$2,$3)
		 ON CONFLICT (cart_id, product_id) DO UPDATE SET quantity=cart_items.quantity+EXCLUDED.quantity, updated_at=now()`,
			cartID, pid, qty)
		if err != nil {
			c.String(500, err.Error())
			return
		}

		c.Redirect(302, "/cart/view/"+strconv.FormatInt(cartID, 10))
	})

	port := env("PORT", "8080")
	log.Println("Server running on http://localhost:" + port)
	log.Fatal(r.Run(":" + port))
}

func loadCatalogueCards(ctx context.Context, pool *pgxpool.Pool) ([]ProductCard, error) {
	// 1) взимаме основните данни за продуктите
	rows, err := pool.Query(ctx, `
		SELECT
			id,
			name,
			COALESCE(description,'') AS description,
			base_price::text,
			currency,
			COALESCE(NULLIF(image_url,''), '/static/images/placeholder.jpg') AS image_url
		FROM products
		WHERE active = true
		ORDER BY id DESC
		LIMIT 200
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []ProductCard
	productIDs := make([]int, 0, 200)

	for rows.Next() {
		var c ProductCard
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Price, &c.Currency, &c.ImageURL); err != nil {
			return nil, err
		}
		cards = append(cards, c)
		productIDs = append(productIDs, c.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(productIDs) == 0 {
		return cards, nil
	}

	// 2) взимаме specs (атрибути) наведнъж за всички продукти и ги връзваме
	// форматираме "Name: Value" и после ги слагаме като []string
	specRows, err := pool.Query(ctx, `
		SELECT
			pav.product_id,
			a.name,
			COALESCE(
				pav.value_string,
				CASE WHEN pav.value_bool IS NOT NULL THEN (CASE WHEN pav.value_bool THEN 'Yes' ELSE 'No' END) END,
				CASE WHEN pav.value_number IS NOT NULL THEN pav.value_number::text END,
				''
			) AS val
		FROM product_attribute_values pav
		JOIN attributes a ON a.id = pav.attribute_id
		WHERE pav.product_id = ANY($1)
		ORDER BY pav.product_id, a.id
	`, productIDs)
	if err != nil {
		return nil, err
	}
	defer specRows.Close()

	specMap := map[int][]string{}
	for specRows.Next() {
		var pid int
		var name, val string
		if err := specRows.Scan(&pid, &name, &val); err != nil {
			return nil, err
		}
		if strings.TrimSpace(val) == "" {
			continue
		}
		specMap[pid] = append(specMap[pid], fmt.Sprintf("%s: %s", name, val))
	}
	if err := specRows.Err(); err != nil {
		return nil, err
	}

	for i := range cards {
		cards[i].Specs = specMap[cards[i].ID]
	}

	return cards, nil
}

func loadCatalog(ctx context.Context, pool *pgxpool.Pool) (*Catalog, error) {
	cat := &Catalog{GeneratedAt: time.Now().Format(time.RFC3339)}

	// departments
	{
		rows, err := pool.Query(ctx, `SELECT id, name, COALESCE(description,'') FROM departments ORDER BY id`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var d Department
			if err := rows.Scan(&d.ID, &d.Name, &d.Description); err != nil {
				return nil, err
			}
			cat.Departments = append(cat.Departments, d)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	// categories
	categoriesByID := map[int]Category{}
	parentToChildren := map[int][]int{}
	var rootIDs []int

	{
		rows, err := pool.Query(ctx, `SELECT id, department_id, name, parent_id FROM categories ORDER BY department_id, parent_id NULLS FIRST, id`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var c Category
			if err := rows.Scan(&c.ID, &c.DepartmentID, &c.Name, &c.ParentID); err != nil {
				return nil, err
			}
			// store without children first
			categoriesByID[c.ID] = c

			if c.ParentID == nil {
				rootIDs = append(rootIDs, c.ID)
			} else {
				parentToChildren[*c.ParentID] = append(parentToChildren[*c.ParentID], c.ID)
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	// build tree
	var build func(id int) Category
	build = func(id int) Category {
		c := categoriesByID[id]
		for _, childID := range parentToChildren[id] {
			c.Children = append(c.Children, build(childID))
		}
		return c
	}
	for _, rid := range rootIDs {
		cat.Categories = append(cat.Categories, build(rid))
	}

	// products ✅ (NOW includes description + image_url)
	{
		rows, err := pool.Query(ctx, `
			SELECT
				id,
				category_id,
				name,
				COALESCE(description,'') AS description,
				base_price::text,
				currency,
				active,
				COALESCE(image_url,'') AS image_url
			FROM products
			ORDER BY category_id, id
		`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var p Product
			if err := rows.Scan(
				&p.ID,
				&p.CategoryID,
				&p.Name,
				&p.Description,
				&p.BasePrice,
				&p.Currency,
				&p.Active,
				&p.ImageURL,
			); err != nil {
				return nil, err
			}
			cat.Products = append(cat.Products, p)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	return cat, nil
}

func searchProducts(ctx context.Context, pool *pgxpool.Pool, q string, categoryID *int) ([]Product, error) {
	// simple & safe query building
	sql := `SELECT id, category_id, name, base_price::text, currency, active
	        FROM products
	        WHERE ($1 = '' OR name ILIKE '%' || $1 || '%')`
	args := []any{q}

	if categoryID != nil {
		sql += ` AND category_id = $2`
		args = append(args, *categoryID)
	}
	sql += ` ORDER BY category_id, id LIMIT 200`

	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.Name, &p.BasePrice, &p.Currency, &p.Active); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func loadCart(ctx context.Context, pool *pgxpool.Pool, cartID int64) (*CartView, error) {
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM carts WHERE id=$1`, cartID).Scan(&status); err != nil {
		return nil, fmt.Errorf("cart not found")
	}

	rows, err := pool.Query(ctx, `
		SELECT
			ci.id,
			ci.cart_id,
			ci.product_id,
			p.name,
			p.base_price::text AS unit_price,
			p.currency,
			ci.quantity,
			(ci.quantity * p.base_price)::text AS line_total,
			COALESCE(ci.note,'')
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY ci.id
	`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	view := &CartView{
		CartID:   cartID,
		Status:   status,
		Currency: "EUR",
	}

	var total float64
	for rows.Next() {
		var it CartItem
		if err := rows.Scan(
			&it.ID, &it.CartID, &it.ProductID, &it.Name,
			&it.UnitPrice, &it.Currency, &it.Quantity, &it.LineTotal, &it.Note,
		); err != nil {
			return nil, err
		}
		view.Items = append(view.Items, it)
		view.Currency = it.Currency

		// accumulate total safely using numeric->text conversion:
		// easiest: re-query totals in SQL (below). We'll do SQL total to avoid float issues.
	}

	// compute total in SQL as text (no float rounding issues)
	var totalText string
	var currency string
	if err := pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(ci.quantity * p.base_price),0)::text, COALESCE(MAX(p.currency),'EUR')
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id=$1
	`, cartID).Scan(&totalText, &currency); err != nil {
		return nil, err
	}
	_ = total
	view.TotalAmount = totalText
	view.Currency = currency

	return view, rows.Err()
}

func hashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

func checkPassword(hash, pw string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
}

func signJWT(userID int64, role string, secret string) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(secret))
}

func parseBearerToken(h string) (string, error) {
	h = strings.TrimSpace(h)
	if h == "" {
		return "", errors.New("missing Authorization header")
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", errors.New("Authorization must be: Bearer <token>")
	}
	return parts[1], nil
}

type execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

func createOrderFromCart(ctx context.Context, pool *pgxpool.Pool, cartID, userID int64, customerName, customerEmail, customerPhone, comment string) (int64, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var orderID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO orders(cart_id, user_id, status, customer_name, customer_email, customer_phone, comment, total_amount, currency)
		VALUES ($1,$2,'NEW',$3,$4,$5,$6,0,'EUR')
		RETURNING id
	`, cartID, userID, customerName, customerEmail, customerPhone, comment).Scan(&orderID)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO order_items(order_id, product_id, product_name, unit_price, quantity, line_total, currency)
		SELECT $1, p.id, p.name, p.base_price, ci.quantity, (ci.quantity * p.base_price), p.currency
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $2
	`, orderID, cartID)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE orders
		SET total_amount = COALESCE((SELECT SUM(line_total) FROM order_items WHERE order_id=$1),0),
		    updated_at = now()
		WHERE id=$1
	`, orderID)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return orderID, nil
}

func addOrderEvent(ctx context.Context, x execer, orderID int64, eventType string, payload string) error {
	_, err := x.Exec(ctx,
		`INSERT INTO order_events(order_id, event_type, payload_json)
		 VALUES ($1,$2,NULLIF($3,''))`,
		orderID, eventType, payload)
	return err
}

func addOrderEventTx(ctx context.Context, tx pgx.Tx, orderID int64, eventType string, payload string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO order_events(order_id, event_type, payload_json)
		 VALUES ($1,$2,NULLIF($3,''))`,
		orderID, eventType, payload)
	return err
}

func setOrderStatus(ctx context.Context, pool *pgxpool.Pool, orderID int64, status string) error {
	_, err := pool.Exec(ctx, `UPDATE orders SET status=$1, updated_at=now() WHERE id=$2`, status, orderID)
	return err
}

func queueEmail(ctx context.Context, pool *pgxpool.Pool, to, subject, body string) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO outbox_emails(to_email, subject, body) VALUES ($1,$2,$3)`,
		to, subject, body)
	return err
}

// mock payment: payment_token == "ok" => success, иначе fail
func authorizePayment(paymentToken string) (bool, string) {
	if paymentToken == "ok" {
		return true, "PAYREF-OK-123"
	}
	return false, "PAYREF-FAIL-000"
}

func stepAuthorizePayment(ctx context.Context, pool *pgxpool.Pool, orderID int64, paymentToken string) (bool, error) {
	ok, ref := authorizePayment(paymentToken)
	payload := fmt.Sprintf(`{"payment_token":"%s","payment_ref":"%s","ok":%v}`, paymentToken, ref, ok)

	if err := addOrderEvent(ctx, pool, orderID, "PAYMENT_AUTH_ATTEMPT", payload); err != nil {
		return false, err
	}
	if ok {
		if err := setOrderStatus(ctx, pool, orderID, "PAYMENT_AUTHORIZED"); err != nil {
			return false, err
		}
		if err := addOrderEvent(ctx, pool, orderID, "PAYMENT_AUTHORIZED", payload); err != nil {
			return false, err
		}
		return true, nil
	}

	_ = setOrderStatus(ctx, pool, orderID, "PAYMENT_FAILED")
	_ = addOrderEvent(ctx, pool, orderID, "PAYMENT_FAILED", payload)
	return false, nil
}

func stepValidateInventory(ctx context.Context, pool *pgxpool.Pool, orderID int64) (bool, error) {
	// проверяваме дали има наличност за всеки order_item
	rows, err := pool.Query(ctx,
		`SELECT oi.product_id, oi.quantity, COALESCE(i.qty_available,0)
		 FROM order_items oi
		 LEFT JOIN inventory i ON i.product_id = oi.product_id
		 WHERE oi.order_id=$1`, orderID)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	type line struct{ pid, qty, avail int }
	var lines []line
	ok := true
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.pid, &l.qty, &l.avail); err != nil {
			return false, err
		}
		lines = append(lines, l)
		if l.avail < l.qty {
			ok = false
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}

	if !ok {
		_ = setOrderStatus(ctx, pool, orderID, "OUT_OF_STOCK")
		_ = addOrderEvent(ctx, pool, orderID, "OUT_OF_STOCK", `{"reason":"insufficient inventory"}`)
		return false, nil
	}

	// reserve: намаляваме inventory (в транзакция е по-добре; за курсова е ок и така, но ако имаш tx – още по-добре)
	for _, l := range lines {
		_, err := pool.Exec(ctx,
			`UPDATE inventory SET qty_available = qty_available - $1, updated_at=now()
			 WHERE product_id=$2 AND qty_available >= $1`,
			l.qty, l.pid)
		if err != nil {
			return false, err
		}
	}

	_ = setOrderStatus(ctx, pool, orderID, "VALIDATED")
	_ = addOrderEvent(ctx, pool, orderID, "VALIDATED", `{"inventory_reserved":true}`)
	return true, nil
}

func stepDispatchOrSchedule(ctx context.Context, pool *pgxpool.Pool, orderID int64) error {
	// за услуги просто маркираме “изпратено/насрочено”
	if err := setOrderStatus(ctx, pool, orderID, "DISPATCHED"); err != nil {
		return err
	}
	return addOrderEvent(ctx, pool, orderID, "DISPATCHED", `{"method":"mock_dispatch"}`)
}

func stepSendEmail(ctx context.Context, pool *pgxpool.Pool, orderID int64) error {
	var email string
	err := pool.QueryRow(ctx, `SELECT COALESCE(customer_email,'') FROM orders WHERE id=$1`, orderID).Scan(&email)
	if err != nil {
		return err
	}
	if email == "" {
		return nil
	}

	subject := fmt.Sprintf("Order #%d status update", orderID)
	body := fmt.Sprintf("Your order #%d has been processed. Thank you!", orderID)

	if err := queueEmail(ctx, pool, email, subject, body); err != nil {
		return err
	}
	return addOrderEvent(ctx, pool, orderID, "EMAIL_QUEUED", fmt.Sprintf(`{"to":"%s"}`, email))
}

func enqueueEmail(ctx context.Context, pool *pgxpool.Pool, orderID int64, to, subject, body string) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO outbox_emails(order_id, to_email, subject, body, status)
		 VALUES ($1,$2,$3,$4,'PENDING')`,
		orderID, to, subject, body)
	return err
}

func buildOrderEmailBody(ctx context.Context, pool *pgxpool.Pool, orderID int64) (string, error) {
	var (
		status       string
		currency     string
		total        string
		customerName string
		customerEmail string
		customerPhone string
		comment      string
		createdAt    time.Time
	)

	err := pool.QueryRow(ctx, `
		SELECT status, currency, total_amount::text,
		       COALESCE(customer_name,''),
		       COALESCE(customer_email,''),
		       COALESCE(customer_phone,''),
		       COALESCE(comment,''),
		       created_at
		FROM orders
		WHERE id=$1
	`, orderID).Scan(&status, &currency, &total, &customerName, &customerEmail, &customerPhone, &comment, &createdAt)
	if err != nil {
		return "", err
	}

	type item struct {
		Name      string
		UnitPrice string
		Quantity  int
		LineTotal string
	}
	rows, err := pool.Query(ctx, `
		SELECT product_name, unit_price::text, quantity, line_total::text
		FROM order_items
		WHERE order_id=$1
		ORDER BY id
	`, orderID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.Name, &it.UnitPrice, &it.Quantity, &it.LineTotal); err != nil {
			return "", err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Order #%d\n", orderID))
	b.WriteString(fmt.Sprintf("Status: %s\n", status))
	b.WriteString(fmt.Sprintf("Created: %s\n", createdAt.Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("Total: %s %s\n", total, currency))

	if customerName != "" || customerEmail != "" || customerPhone != "" {
		b.WriteString("\nCustomer\n")
		if customerName != "" {
			b.WriteString("Name: " + customerName + "\n")
		}
		if customerEmail != "" {
			b.WriteString("Email: " + customerEmail + "\n")
		}
		if customerPhone != "" {
			b.WriteString("Phone: " + customerPhone + "\n")
		}
	}

	if comment != "" {
		b.WriteString("\nCheckout info\n")
		b.WriteString(comment + "\n")
	}

	if len(items) > 0 {
		b.WriteString("\nItems\n")
		for _, it := range items {
			b.WriteString(fmt.Sprintf("- %s x%d @ %s = %s %s\n", it.Name, it.Quantity, it.UnitPrice, it.LineTotal, currency))
		}
	}

	return b.String(), nil
}

func startEmailWorker(pool *pgxpool.Pool) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		_, err := processPendingEmails(context.Background(), pool, 50)
		if err != nil {
			log.Println("email worker error:", err)
		}
	}
}

func processPendingEmails(ctx context.Context, pool *pgxpool.Pool, limit int) (int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	rows, err := pool.Query(ctx, `
		SELECT id, to_email, subject, body
		FROM outbox_emails
		WHERE status='PENDING'
		ORDER BY id
		LIMIT $1
	`, limit)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type mail struct {
		ID      int64
		To      string
		Subject string
		Body    string
	}

	var mails []mail
	for rows.Next() {
		var m mail
		if err := rows.Scan(&m.ID, &m.To, &m.Subject, &m.Body); err != nil {
			return 0, err
		}
		mails = append(mails, m)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	processed := 0
	for _, m := range mails {
		err := sendEmailResend(ctx, m.To, m.Subject, m.Body)
		if err != nil {
			_, _ = pool.Exec(ctx, `
				UPDATE outbox_emails
				SET status='FAILED', attempts=attempts+1, last_error=$2
				WHERE id=$1
			`, m.ID, err.Error())
			continue
		}

		_, err = pool.Exec(ctx, `
			UPDATE outbox_emails
			SET status='SENT', attempts=attempts+1, sent_at=now(), last_error=NULL
			WHERE id=$1
		`, m.ID)
		if err != nil {
			_, _ = pool.Exec(ctx, `
				UPDATE outbox_emails
				SET status='FAILED', attempts=attempts+1, last_error=$2
				WHERE id=$1
			`, m.ID, err.Error())
			continue
		}
		processed++
	}

	return processed, nil
}

func sendEmailResend(ctx context.Context, to, subject, body string) error {
	apiKey := strings.TrimSpace(env("RESEND_API_KEY", ""))
	if apiKey == "" {
		return errors.New("RESEND_API_KEY not set")
	}
	from := strings.TrimSpace(env("RESEND_FROM", "onboarding@resend.dev"))

	payload := fmt.Sprintf(
		`{"from":%q,"to":[%q],"subject":%q,"text":%q}`,
		from,
		to,
		subject,
		body,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", strings.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	data, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("resend error: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(data)))
}

type Spec struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func loadProductWithSpecs(ctx context.Context, pool *pgxpool.Pool, productID int) (Product, []Spec, error) {
	var p Product

	// ✅ взимаме description + image_url (и всичко останало)
	err := pool.QueryRow(ctx, `
		SELECT
			id,
			category_id,
			name,
			COALESCE(description,'') AS description,
			base_price::text,
			currency,
			active,
			COALESCE(image_url,'') AS image_url
		FROM products
		WHERE id=$1
	`, productID).Scan(
		&p.ID,
		&p.CategoryID,
		&p.Name,
		&p.Description, // ✅
		&p.BasePrice,
		&p.Currency,
		&p.Active,
		&p.ImageURL, // ✅
	)
	if err != nil {
		return p, nil, err
	}

	rows, err := pool.Query(ctx, `
		SELECT a.name,
		       COALESCE(pav.value_string,
		                CASE WHEN pav.value_bool IS NOT NULL THEN (CASE WHEN pav.value_bool THEN 'true' ELSE 'false' END) END,
		                CASE WHEN pav.value_number IS NOT NULL THEN pav.value_number::text END,
		                ''
		       ) AS val
		FROM product_attribute_values pav
		JOIN attributes a ON a.id = pav.attribute_id
		WHERE pav.product_id=$1
		ORDER BY a.id
	`, productID)
	if err != nil {
		return p, nil, err
	}
	defer rows.Close()

	var specs []Spec
	for rows.Next() {
		var s Spec
		if err := rows.Scan(&s.Name, &s.Value); err != nil {
			return p, nil, err
		}
		specs = append(specs, s)
	}
	return p, specs, rows.Err()
}

func splitSpecs(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	// пробваме първо по нов ред
	parts := strings.Split(s, "\n")
	if len(parts) == 1 {
		// ако няма \n, цепим по ;
		parts = strings.Split(s, ";")
	}

	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
