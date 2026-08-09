package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type measurementRequest struct {
	ID     string  `json:"id"`
	Plate  string  `json:"plate"`
	Weight float64 `json:"weight"`
}

type responseMessage struct {
	Message string `json:"message"`
}

func main() {
	endpoint := "http://localhost:8080/measurements"
	scaleID := "1"
	plate := "ABC1234"

	weights := []float64{5, 5.1, 5.0, 5.0, 5.0, 5.0} //[]float64{12000.0, 12001.0, 12000.5, 12001.2, 12000.8}

	client := &http.Client{}

	for _, weight := range weights {
		reqData := measurementRequest{
			ID:     scaleID,
			Plate:  plate,
			Weight: weight,
		}

		body, err := json.Marshal(reqData)
		if err != nil {
			log.Printf("json error: %v", err)
			continue
		}

		req, err := http.NewRequest(
			http.MethodPost,
			endpoint,
			bytes.NewReader(body),
		)
		if err != nil {
			log.Printf("request creation error: %v", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Scale-Auth", "t0k3n01")

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("request error: %v", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}

		var response responseMessage

		err = json.NewDecoder(resp.Body).Decode(&response)
		resp.Body.Close()

		if err != nil {
			log.Printf("response decode error: %v", err)
			continue
		}

		fmt.Printf(
			"sent weight %.2f => status %s => message: %s\n",
			weight,
			resp.Status,
			response.Message,
		)

		time.Sleep(100 * time.Millisecond)
	}
}
