package test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const baseURL = "http://localhost:8080"

// 登录获取 token
func getToken(t *testing.T) string {
	t.Helper()
	body := `{"email":"1234@gmail.com","password":"123189"}`
	resp, err := http.Post(baseURL+"/api/login", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		t.Fatalf("login failed, status=%d body=%s", resp.StatusCode, data)
	}

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	token := result["token"]
	if token == "" {
		t.Fatal("token is empty")
	}
	t.Logf("login success, token: %s...", token[:20])
	return token
}

func TestCreateProductAPI(t *testing.T) {
	token := getToken(t)

	product := map[string]any{
		"name":  "Test Product",
		"sku":   "TEST-SKU-001",
		"price": 9900,
		"stock": 50,
	}
	bodyBytes, _ := json.Marshal(product)

	req, _ := http.NewRequest(http.MethodPost, baseURL+"/api/products", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	t.Logf("status: %d", resp.StatusCode)
	t.Logf("response: %s", data)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var created map[string]any
	json.Unmarshal(data, &created)
	t.Logf("created product id: %v, name: %v", created["id"], created["name"])
}
