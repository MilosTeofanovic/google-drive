package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"drive-backend/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var profileUserCollection *mongo.Collection

func InitProfileCollection(col *mongo.Collection) {
	profileUserCollection = col
}

func extractAuthIdentity(r *http.Request) (userID string, email string) {
	keysID := []string{"user_id", "userID", "id"}
	for _, k := range keysID {
		if val, ok := r.Context().Value(k).(string); ok && strings.TrimSpace(val) != "" {
			userID = strings.TrimSpace(val)
			break
		}
	}

	keysEmail := []string{"email", "user_email", "userEmail"}
	for _, k := range keysEmail {
		if val, ok := r.Context().Value(k).(string); ok && strings.TrimSpace(val) != "" {
			email = strings.TrimSpace(val)
			break
		}
	}

	return userID, email
}

func buildCurrentUserFilter(userID string, email string) bson.M {
	if userID != "" {
		if oid, err := primitive.ObjectIDFromHex(userID); err == nil {
			return bson.M{"_id": oid}
		}
		return bson.M{"id": userID}
	}
	return bson.M{"email": email}
}

func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		http.Error(w, "Metoda nije dozvoljena.", http.StatusMethodNotAllowed)
		return
	}

	if profileUserCollection == nil {
		http.Error(w, "Kolekcija korisnika nije inicijalizovana.", http.StatusInternalServerError)
		return
	}

	userID, authEmail := extractAuthIdentity(r)
	if userID == "" && authEmail == "" {
		http.Error(w, "Neautorizovan pristup.", http.StatusUnauthorized)
		return
	}

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Neispravan JSON format.", http.StatusBadRequest)
		return
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.FirstName == "" || req.LastName == "" || req.Email == "" {
		http.Error(w, "Ime, prezime i email adresa su obavezni.", http.StatusBadRequest)
		return
	}

	if !strings.Contains(req.Email, "@") || !strings.Contains(req.Email, ".") {
		http.Error(w, "Unesite ispravnu email adresu.", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	currentFilter := buildCurrentUserFilter(userID, authEmail)

	var existingUser models.User
	err := profileUserCollection.FindOne(ctx, currentFilter).Decode(&existingUser)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			http.Error(w, "Korisnik nije pronađen.", http.StatusNotFound)
			return
		}
		http.Error(w, "Greška pri čitanju korisnika iz baze.", http.StatusInternalServerError)
		return
	}

	// Provera da li novi email već koristi neki drugi nalog
	duplicateFilter := bson.M{
		"email": req.Email,
		"_id":   bson.M{"$ne": existingUser.ID},
	}
	count, err := profileUserCollection.CountDocuments(ctx, duplicateFilter)
	if err != nil {
		http.Error(w, "Greška pri proveri jedinstvenosti email adrese.", http.StatusInternalServerError)
		return
	}
	if count > 0 {
		http.Error(w, "Nalog sa unetom email adresom već postoji.", http.StatusConflict)
		return
	}

	update := bson.M{
		"$set": bson.M{
			"first_name": req.FirstName,
			"last_name":  req.LastName,
			"email":      req.Email,
		},
	}

	_, err = profileUserCollection.UpdateOne(ctx, bson.M{"_id": existingUser.ID}, update)
	if err != nil {
		http.Error(w, "Greška pri ažuriranju podataka korisnika.", http.StatusInternalServerError)
		return
	}

	existingUser.FirstName = req.FirstName
	existingUser.LastName = req.LastName
	existingUser.Email = req.Email
	existingUser.Password = ""

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(existingUser)
}
