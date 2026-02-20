package main

import (
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primarykey"`
	Email     string    `gorm:"uniqueIndex;size:255"`
	Phone     string    `gorm:"uniqueIndex;size:20"`
	Password  string    `gorm:"size:255"`
	CreatedAt time.Time
}

type ValidationResponse struct {
	Success bool              `json:"success"`
	Errors  map[string]string `json:"errors,omitempty"`
	Message string            `json:"message,omitempty"`
}

var (
	db    *gorm.DB
	store *session.Store
)

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("neural_auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	db.AutoMigrate(&User{})
	seedDefaultUser()

	store = session.New(session.Config{
		Expiration:     24 * time.Hour,
		CookieSecure:   false,
		CookieHTTPOnly: true,
	})

	engine := html.New("./templates", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Use(logger.New())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login")
	})

	app.Get("/login", authRedirect, renderLogin)
	app.Post("/login", handleLogin)

	app.Get("/register", authRedirect, renderRegister)
	app.Post("/register", handleRegister)

	app.Post("/validate/email", validateEmail)
	app.Post("/validate/phone", validatePhone)
	app.Post("/validate/password", validatePassword)

	app.Get("/dashboard", requireAuth, renderDashboard)
	app.Post("/logout", handleLogout)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("🧠 Neural Auth running on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}

func seedDefaultUser() {
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("neural123"), bcrypt.DefaultCost)
		db.Create(&User{
			Phone:    "+1 (555) 987-6543",
			Email:    "neuron@synapse.io",
			Password: string(hashedPassword),
		})
		log.Println("🧬 Default user seeded: +1 (555) 987-6543 / neural123")
	}
}

func authRedirect(c *fiber.Ctx) error {
	sess, err := store.Get(c)
	if err == nil && sess.Get("user_id") != nil {
		return c.Redirect("/dashboard")
	}
	return c.Next()
}

func requireAuth(c *fiber.Ctx) error {
	sess, err := store.Get(c)
	if err != nil || sess.Get("user_id") == nil {
		return c.Redirect("/login")
	}
	return c.Next()
}

func renderLogin(c *fiber.Ctx) error {
	return c.Render("login", fiber.Map{})
}

func renderRegister(c *fiber.Ctx) error {
	return c.Render("register", fiber.Map{})
}

func renderDashboard(c *fiber.Ctx) error {
	sess, _ := store.Get(c)
	userID := sess.Get("user_id").(uint)
	
	var user User
	db.First(&user, userID)
	
	displayName := user.Email
	if displayName == "" {
		displayName = user.Phone
	}
	
	return c.Render("dashboard", fiber.Map{
		"User": displayName,
	})
}

func handleLogin(c *fiber.Ctx) error {
	identifier := strings.TrimSpace(c.FormValue("identifier"))
	password := c.FormValue("password")

	errors := make(map[string]string)

	if identifier == "" {
		errors["identifier"] = "Email or phone is required"
	}
	if password == "" {
		errors["password"] = "Password is required"
	}

	if len(errors) > 0 {
		return c.Status(400).JSON(ValidationResponse{
			Success: false,
			Errors:  errors,
		})
	}

	var user User
	result := db.Where("email = ? OR phone = ?", identifier, identifier).First(&user)
	
	if result.Error != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return c.Status(401).JSON(ValidationResponse{
			Success: false,
			Message: "Invalid credentials. Neural link failed.",
		})
	}

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Save()

	return c.JSON(ValidationResponse{
		Success: true,
		Message: "Neural link established!",
	})
}

func handleRegister(c *fiber.Ctx) error {
	email := strings.TrimSpace(strings.ToLower(c.FormValue("email")))
	password := c.FormValue("password")
	confirmPassword := c.FormValue("confirm_password")

	errors := make(map[string]string)

	if !isValidEmail(email) {
		errors["email"] = "Invalid neural address format"
	} else {
		var existing User
		if db.Where("email = ?", email).First(&existing).Error == nil {
			errors["email"] = "Neural address already linked"
		}
	}

	passwordStrength, passwordError := checkPasswordStrength(password)
	if passwordStrength < 3 {
		errors["password"] = passwordError
	}

	if password != confirmPassword {
		errors["confirm_password"] = "Synaptic patterns don't match"
	}

	if len(errors) > 0 {
		return c.Status(400).JSON(ValidationResponse{
			Success: false,
			Errors:  errors,
		})
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := User{
		Email:    email,
		Password: string(hashedPassword),
	}
	
	db.Create(&user)

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Save()

	return c.JSON(ValidationResponse{
		Success: true,
		Message: "Neural pathway created!",
	})
}

func handleLogout(c *fiber.Ctx) error {
	sess, _ := store.Get(c)
	sess.Destroy()
	return c.Redirect("/login")
}

func validateEmail(c *fiber.Ctx) error {
	email := strings.TrimSpace(strings.ToLower(c.FormValue("email")))
	
	if email == "" {
		return c.JSON(fiber.Map{"valid": false, "message": ""})
	}
	
	if !isValidEmail(email) {
		return c.JSON(fiber.Map{"valid": false, "message": "Invalid neural address format"})
	}
	
	var existing User
	if db.Where("email = ?", email).First(&existing).Error == nil {
		return c.JSON(fiber.Map{"valid": false, "message": "Neural address already linked"})
	}
	
	return c.JSON(fiber.Map{"valid": true, "message": "Neural address available"})
}

func validatePhone(c *fiber.Ctx) error {
	phone := strings.TrimSpace(c.FormValue("phone"))
	
	if phone == "" {
		return c.JSON(fiber.Map{"valid": false, "message": ""})
	}
	
	phoneRegex := regexp.MustCompile(`^\+1\s?\(\d{3}\)\s?\d{3}-\d{4}$`)
	if !phoneRegex.MatchString(phone) {
		return c.JSON(fiber.Map{"valid": false, "message": "Format: +1 (XXX) XXX-XXXX"})
	}
	
	var existing User
	if db.Where("phone = ?", phone).First(&existing).Error == nil {
		return c.JSON(fiber.Map{"valid": false, "message": "Neural relay already registered"})
	}
	
	return c.JSON(fiber.Map{"valid": true, "message": "Neural relay available"})
}

func validatePassword(c *fiber.Ctx) error {
	password := c.FormValue("password")
	
	if password == "" {
		return c.JSON(fiber.Map{"strength": 0, "message": ""})
	}
	
	strength, message := checkPasswordStrength(password)
	return c.JSON(fiber.Map{"strength": strength, "message": message})
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func checkPasswordStrength(password string) (int, string) {
	if len(password) < 6 {
		return 1, "Weak neural signal (min 6 chars)"
	}
	
	strength := 0
	
	if len(password) >= 6 {
		strength++
	}
	if len(password) >= 10 {
		strength++
	}
	if regexp.MustCompile(`[A-Z]`).MatchString(password) {
		strength++
	}
	if regexp.MustCompile(`[0-9]`).MatchString(password) {
		strength++
	}
	if regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password) {
		strength++
	}
	
	messages := map[int]string{
		1: "Weak neural signal",
		2: "Moderate neural signal",
		3: "Strong neural signal",
		4: "Powerful neural signal",
		5: "Maximum neural power!",
	}
	
	return strength, messages[strength]
}
