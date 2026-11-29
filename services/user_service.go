package services

import (
	"encoding/json"
	"example-api/models"
	"fmt"
	"net/http"
)

const BaseURL = "https://jsonplaceholder.typicode.com"

func GetUsers() ([]models.User, error) {
	resp, err := http.Get(BaseURL + "/users")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	var users []models.User

	err = json.NewDecoder(resp.Body).Decode(&users)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func GetUserByID(id string) (*models.User, error) {
	resp, err := http.Get(BaseURL + "/users/" + id)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	var user models.User

	err = json.NewDecoder(resp.Body).Decode(&user)
	if err != nil {
		return nil, err
	}

	if user.ID == 0 {
		return nil, fmt.Errorf("user not found")
	}

	return &user, nil
}
