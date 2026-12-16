package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

type ariChannel struct {
	ID string `json:"id"`
}

type ariEvent struct {
	Type    string `json:"Type"`
	Channel struct {
		ID    string `json:"id"`
		State string `json:"state"`
	} `json:"channel"`
}

var activeCalls = struct {
	sync.Mutex
	channels  map[string][]string
	endpoints map[string]string
}{
	channels:  make(map[string][]string),
	endpoints: make(map[string]string),
}

var shortLocation = map[string]string{
	"n_stairs":     "N Stairs",
	"s_stairs":     "S Stairs",
	"level_a":      "Level A",
	"level_1":      "Level 1",
	"l_well":       "L Well",
	"outside_coho": "Coho",
}

var locationLabel = map[string]string{
	"n_stairs":     "northsidestairwell",
	"s_stairs":     "southsidestairwell",
	"level_a":      "levela",
	"level_1":      "level1",
	"l_well":       "lwell",
	"outside_coho": "outsidecoho",
}

var phoneNames = map[string]string{
	"3012":  "L-User Center (3012)",
	"3017":  "Research Room (3017)",
	"3021":  "Project Room (3021)",
	"3038":  "Server Room (3038)",
	"3058":  "Lounge (3058)",
	"30981": "User Center (30981)",
	"3124":  "Software Room (3124)",
}

func (b *bridge) ring(location, name string) {
	caller := fmt.Sprintf(`"%s @ %s" <letmein>`, name, shortLocation[location])
	caller = strings.ReplaceAll(url.QueryEscape(caller), "+", "%20")

	for _, endpoint := range b.endpoints {
		u := fmt.Sprintf("%s/ari/channels?endpoint=%s&app=letmein&appArgs=%s&callerId=%s&timeout=40",
			b.ariURL, url.QueryEscape(endpoint), url.QueryEscape(location), caller)

		body, _ := json.Marshal(map[string]any{
			"variables": map[string]string{
				"PJSIP_HEADER(add,Alert-Info)": locationLabel[location],
			},
		})
		req, _ := http.NewRequest("POST", u, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth(b.ariUser, b.ariPass)

		resp, err := httpClient.Do(req)
		if err != nil {
			fmt.Println("ring failed:", err)
			continue
		}

		var channel ariChannel
		if err := json.NewDecoder(resp.Body).Decode(&channel); err != nil {
			fmt.Println("decoding failed:", err)
			resp.Body.Close()
			continue
		}
		resp.Body.Close()

		activeCalls.Lock()
		activeCalls.channels[location] =
			append(activeCalls.channels[location], channel.ID)
		activeCalls.endpoints[channel.ID] = endpoint
		activeCalls.Unlock()

		fmt.Println("ringing", endpoint, channel.ID)
	}
}

func (b *bridge) hangup(location, except string) {
	activeCalls.Lock()
	channels := activeCalls.channels[location]
	delete(activeCalls.channels, location)
	activeCalls.Unlock()

	for _, id := range channels {
		if id == except {
			continue
		}

		u := fmt.Sprintf("%s/ari/channels/%s", b.ariURL, url.PathEscape(id))

		req, _ := http.NewRequest("DELETE", u, nil)
		req.SetBasicAuth(b.ariUser, b.ariPass)

		resp, err := httpClient.Do(req)
		if err != nil {
			fmt.Println("hang up", id, err)
			continue
		}
		resp.Body.Close()
	}
}

func (b *bridge) startARIEvents() {
	u := strings.Replace(b.ariURL, "http://", "ws://", 1)
	u += "/ari/events?app=letmein&subscribeAll=true&api_key=" + url.QueryEscape(b.ariUser+":"+b.ariPass)

	conn, _, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		log.Fatal("websocket:", err)
	}
	defer conn.Close()

	fmt.Println("events connected")

	for {
		var event ariEvent
		if err := conn.ReadJSON(&event); err != nil {
			log.Println("event error:", err)
			return
		}

		fmt.Println("ARI event:", event.Type, event.Channel.State, event.Channel.ID)

		if event.Type != "ChannelStateChange" || event.Channel.State != "Up" {
			continue
		}

		activeCalls.Lock()
		location := ""
		endpoint := ""

		for loc, channels := range activeCalls.channels {
			for _, id := range channels {
				if id == event.Channel.ID {
					location = loc
					endpoint = activeCalls.endpoints[id]
					break
				}
			}
		}
		activeCalls.Unlock()

		if location == "" {
			continue
		}

		phone := phoneNames[strings.TrimPrefix(endpoint, "PJSIP/")]

		fmt.Println("phone answered at", locations[location], "by", phone)
		client.Publish("letmein2/phone", 1, false, phone)
		b.hangup(location, "")
		client.Publish("letmein2/ack", 1, false, location)
	}
}
