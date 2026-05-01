package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	baseURL     = "http://localhost:8080"
	totalBuyers = 500
	stock       = 100
)

type orderRequest struct {
	ProductID string `json:"product_id"`
	UserID    string `json:"user_id"`
	Quantity  int    `json:"quantity"`
}

type baseResponse struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

type orderResponse struct {
	ID         string  `json:"id"`
	ProductID  string  `json:"product_id"`
	UserID     string  `json:"user_id"`
	Quantity   int     `json:"quantity"`
	TotalPrice float64 `json:"total_price"`
	Status     string  `json:"status"`
}

func TestConcurrentOrders(t *testing.T) {
	productID := getProductIDFromServer(t)
	if productID == "" {
		t.Skip("server tidak jalan atau productId kosong — jalankan migrator + server dulu")
	}

	t.Logf("Mengirim %d request concurrent ke POST /api/v1/orders (productId: %s)", totalBuyers, productID)

	var (
		wg            sync.WaitGroup
		mu            sync.Mutex
		successCount  int
		failCount     int
		outOfStock    int
		successOrders []string
	)

	// Gunakan WaitGroup + channel untuk benar-benar concurrent
	ready := make(chan struct{})

	for i := 0; i < totalBuyers; i++ {
		wg.Add(1)
		go func(userNum int) {
			defer wg.Done()
			// Semua goroutine tunggu di sini sampai semua siap
			<-ready

			body, _ := json.Marshal(orderRequest{
				ProductID: productID,
				UserID:    fmt.Sprintf("user-%d", userNum),
				Quantity:  1,
			})

			r, err := http.Post(
				baseURL+"/api/v1/orders",
				"application/json",
				bytes.NewBuffer(body),
			)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				failCount++
				return
			}
			defer r.Body.Close()

			var result baseResponse
			json.NewDecoder(r.Body).Decode(&result)

			if r.StatusCode == http.StatusCreated {
				successCount++
				var order orderResponse
				if err := json.Unmarshal(result.Data, &order); err == nil && order.ID != "" {
					successOrders = append(successOrders, order.ID)
				}
			} else {
				failCount++
				if result.Code == "OUT_OF_STOCK" {
					outOfStock++
				}
			}
		}(i)
	}

	// Buka semua goroutine sekaligus
	close(ready)
	wg.Wait()

	t.Logf("Total request  : %d", totalBuyers)
	t.Logf("Berhasil (201) : %d", successCount)
	t.Logf("Gagal          : %d (OUT_OF_STOCK: %d)", failCount, outOfStock)

	assert.Equal(t, stock, successCount,
		"harus tepat %d order sukses sesuai stock, tidak boleh lebih (overselling) atau kurang", stock)
	assert.Equal(t, totalBuyers-stock, failCount,
		"sisa %d request harus gagal dengan OUT_OF_STOCK", totalBuyers-stock)

	// Verifikasi GET /orders/:id — pastikan order benar-benar tersimpan di DB
	t.Run("VerifyOrdersSavedInDB", func(t *testing.T) {
		if len(successOrders) == 0 {
			t.Skip("tidak ada order ID yang berhasil dikumpulkan")
		}
		// Cek 5 order pertama yang berhasil
		check := successOrders
		if len(check) > 5 {
			check = check[:5]
		}
		for _, orderID := range check {
			resp, err := http.Get(fmt.Sprintf("%s/api/v1/orders/%s", baseURL, orderID))
			assert.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode, "order %s harus bisa diambil via GET", orderID)

			var res baseResponse
			json.NewDecoder(resp.Body).Decode(&res)
			resp.Body.Close()

			var order orderResponse
			err = json.Unmarshal(res.Data, &order)
			assert.NoError(t, err)
			assert.Equal(t, orderID, order.ID)
			assert.Equal(t, "confirmed", order.Status)
			assert.Equal(t, 1, order.Quantity)
			t.Logf("  order %s → status=%s total_price=%.0f", order.ID, order.Status, order.TotalPrice)
		}
	})
}

// getProductIDFromServer ambil product ID langsung dari DB via endpoint
// fallback: baca dari env atau hardcode untuk keperluan test
func getProductIDFromServer(t *testing.T) string {
	t.Helper()
	// Hit endpoint list products
	resp, err := http.Get(baseURL + "/api/v1/products")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || len(result.Data) == 0 {
		return ""
	}
	return result.Data[0].ID
}
