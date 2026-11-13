package main

import (
	"log"

	"hi-finance/internal/database"
	"hi-finance/internal/models"
)

func main() {
	db := database.InitDB("hi_finance.db")

	log.Println("🌱 Inicializando dados básicos do usuário...")

	var perfil models.Profile
	if err := db.Where("email = ?", "hitalofb@protonmail.com").First(&perfil).Error; err != nil {
		perfil = models.Profile{
			NomeCompleto: "Hitalo",
			Email:        "hitalofb@protonmail.com",
			Telefone:     "",
			LinkedIn:     "",
			GitHub:       "",
			Cidade:       "Teresina - PI",
			FotoURL:      "",
		}
		db.Create(&perfil)
		log.Printf("Perfil criado com ID: %d", perfil.ID)
	} else {
		log.Printf("Perfil do Hitalo já existente com ID: %d", perfil.ID)
	}

	log.Println("✅ Inicialização concluída!")
}
