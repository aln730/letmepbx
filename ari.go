package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

type ariChannel struct {
	ID string `json:"id"`
}

var activeCalls = struct {
	sync.Mutex
	channels map[string][]string
}{
	channels: make(map[string][]string),
}

var shortLocation = map[string]string{
	"n_stairs":     "N Stairs",
	"s_stairs":     "S Stairs",
	"level_a":      "Level A",
	"level_1":      "Level 1",
	"l_well":       "L Well",
	"outside_coho": "Coho",
}

func (b *bridge) ring(location, name string) {
	caller := fmt.Sprintf(`"%s @ %s" <letmein>`, name, shortLocation[location])
	caller = strings.ReplaceAll(url.QueryEscape(caller), "+", "%20")

	for _, endpoint := range b.endpoints {
		u := fmt.Sprintf("%s/ari/channels?endpoint=%s&app=letmein&appArgs=%s&callerId=%s&timeout=40",
			b.ariURL, url.QueryEscape(endpoint), url.QueryEscape(location), caller)

		req, _ := http.NewRequest("POST", u, nil)
		req.SetBasicAuth(b.ariUser, b.ariPass)

		resp, err := httpClient.Do(req)
		if err != nil {
			fmt.Println("ring failed:", err)
			continue
		}
		resp.Body.Close()

		var channel ariChannel
		json.NewDecoder(resp.Body).Decode(&channel)
		resp.Body.Close()

		activeCalls.Lock()
		activeCalls.channels[location] =
			append(activeCalls.channels[location], channel.ID)
		activeCalls.Unlock()

		fmt.Println("ringing", endpoint, channel.ID)

	}
}
