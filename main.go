package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"drive-backend/config"
	"drive-backend/handlers"
	"drive-backend/middleware"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg := config.Load()

	// 1. Povezivanje sa MongoDB bazom
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(cfg.MongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("Greška pri povezivanju sa MongoDB: %v", err)
	}

	// Provera konekcije
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("MongoDB nije dostupan: %v", err)
	}
	fmt.Println("Uspešno povezani sa MongoDB bazom!")

	// Inicijalizacija kolekcija i konfiguracije handlera
	db := client.Database(cfg.MongoDBName)
	handlers.InitFolderCollection(db.Collection(cfg.FoldersColName))
	handlers.InitFileCollection(db.Collection(cfg.FilesColName))
	handlers.InitUserCollection(db.Collection(cfg.UsersColName))
	handlers.InitProfileCollection(db.Collection(cfg.UsersColName))
	handlers.InitNotificationCollection(db.Collection("notifications"))
	handlers.InitUploadConfig(cfg.UploadDir, cfg.MaxUploadBytes)
	handlers.InitDefaultQuota(cfg.DefaultUserQuota)

	// 2. Registracija ruta
	http.HandleFunc("/api/folders", middleware.AuthMiddleware(handlers.CreateFolderHandler))
	http.HandleFunc("/api/files/upload", middleware.AuthMiddleware(handlers.UploadFileHandler))
	http.HandleFunc("/api/files/open", handlers.OpenFileHandler)
	http.HandleFunc("/api/folders/content", middleware.AuthMiddleware(handlers.GetFolderContentHandler))
	http.HandleFunc("/api/items/rename", middleware.AuthMiddleware(handlers.RenameItemHandler))
	http.HandleFunc("/api/notifications", middleware.AuthMiddleware(handlers.GetNotificationsHandler))
	http.HandleFunc("/api/share", middleware.AuthMiddleware(handlers.ShareItemHandler))
	http.HandleFunc("/api/profile", middleware.AuthMiddleware(handlers.UpdateProfileHandler))
	http.HandleFunc("/api/register", handlers.RegisterHandler)
	http.HandleFunc("/api/login", handlers.LoginHandler)

	// Serviranje statičkih fajlova (CSS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	// Ruta koja učitava HTML šablon
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	fmt.Printf("Server je pokrenut na portu %s...\n", cfg.ServerPort)
	err = http.ListenAndServe(cfg.ServerPort, nil)
	if err != nil {
		fmt.Printf("Greška pri pokretanju servera: %v\n", err)
	}
}
