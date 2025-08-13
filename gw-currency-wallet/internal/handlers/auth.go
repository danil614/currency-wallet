package handlers

import (
	"gw-currency-wallet/internal/storages"
	"gw-currency-wallet/pkg"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Auth struct {
	Store     storages.Storage
	JWTSecret string
	TokenTTL  time.Duration
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"    binding:"required,email"`
}

// Register User registration
//
// @Summary User registration
// @Description Регистрация нового пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body RegisterRequest true "Register request"
// @Success 201 {object} map[string]string "message: User registered successfully"
// @Failure 400 {object} map[string]string "error: Username or email already exists"
// @Router /register [post]
func (a *Auth) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if u, _ := a.Store.GetUserByUsername(c, req.Username); u != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username or email already exists"})
		return
	}
	hash, _ := pkg.HashPassword(req.Password)
	if err := a.Store.CreateUser(c, &storages.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hash,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login User login
//
// @Summary User login
// @Description Авторизация пользователя и выдача JWT токена
// @Tags auth
// @Accept json
// @Produce json
// @Param payload body LoginRequest true "Login request"
// @Success 200 {object} map[string]string "token: JWT_TOKEN"
// @Failure 401 {object} map[string]string "error: Invalid username or password"
// @Router /login [post]
func (a *Auth) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, _ := a.Store.GetUserByUsername(c, req.Username)
	if u == nil || !pkg.CheckPassword(u.Password, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}
	tok, _ := pkg.NewToken(u.ID, a.JWTSecret, a.TokenTTL)
	c.JSON(http.StatusOK, gin.H{"token": tok})
}
