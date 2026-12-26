package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func loadToken() (string, error) {

	data, err := os.ReadFile("token.json")
	if err != nil {
		return "", err
	}
	var t struct {
		AccessToken string `json:"access_token"`
	}

	if err := json.Unmarshal(data, &t); err != nil {
		return "", err
	}

	return t.AccessToken, nil

}

func fetchDisplayname(token string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, "https://q.trap.jp/api/v3/users/me", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("traQが %s を返しました", res.Status)
	}

	var me struct {
		DisplayName string `json:"displayName"`
	}
	if err := json.NewDecoder(res.Body).Decode(&me); err != nil {
		return "", err
	}
	return me.DisplayName, nil
}
