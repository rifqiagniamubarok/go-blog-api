package config

import (
	"go-blog/models"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedAdminUser() {
	var user models.User

	// Check if admin user already exists
	err := DB.Where("email = ?", "admin@admin.com").First(&user).Error
	if err == nil {
		log.Println("Admin user already exists")
		return
	}

	if err != gorm.ErrRecordNotFound {
		log.Fatal("Error checking admin user: ", err)
		return
	}

	// Create default admin user
	hash, err := bcrypt.GenerateFromPassword([]byte("Ch@ngeMe321!"), 10)
	if err != nil {
		log.Fatal("Error hashing password: ", err)
		return
	}

	adminUser := models.User{
		Name:     "Admin",
		Email:    "admin@admin.com",
		Password: string(hash),
	}

	if err := DB.Create(&adminUser).Error; err != nil {
		log.Fatal("Error creating admin user: ", err)
		return
	}

	log.Println("Admin user created successfully")
	log.Println("Email: admin@admin.com")
	log.Println("Password: admin123")
}
