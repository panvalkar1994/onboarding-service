// Example app that uses onboarding-service as its login UI.
//
// Run onboarding-service on :8080, then:
//
//	go run ./examples/gin-service
//	open http://localhost:3000/dashboard
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"onboarding-service/pkg/onboardingauth"
)

func main() {
	r := gin.Default()

	authCfg := onboardingauth.Config{
		LoginURL:  "http://localhost:8080/login",
		JWTSecret: "change-me-in-production", // must match onboarding-service jwt.secret
	}

	r.GET("/dashboard", onboardingauth.RequireAuth(authCfg), func(c *gin.Context) {
		claims, _ := onboardingauth.ClaimsFromContext(c)
		c.JSON(http.StatusOK, gin.H{
			"message":  "protected dashboard",
			"user_id":  claims.UserID,
			"email":    claims.Email,
			"username": claims.Username,
		})
	})

	log.Println("example app on http://localhost:3000")
	log.Fatal(r.Run(":3000"))
}
